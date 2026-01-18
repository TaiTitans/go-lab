package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

var redisClient *redis.Client

type NoCacheHandler struct {
	handler http.Handler
}

func (h *NoCacheHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	// Handle preflight requests
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Prevent caching
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	h.handler.ServeHTTP(w, r)
}

// Config reflects centrifugo/config.json we use in this repo
type ServerConfig struct {
	Client struct {
		Token struct {
			HMACSecretKey string `json:"hmac_secret_key"`
		} `json:"token"`
	} `json:"client"`
	HTTPAPI struct {
		Key string `json:"key"`
	} `json:"http_api"`
}

func loadConfig() (*ServerConfig, error) {
	data, err := os.ReadFile("config.json")
	if err != nil {
		return nil, err
	}
	var cfg ServerConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func makeConnectToken(secret, user string, ttl time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"sub": user,
		"exp": time.Now().Add(ttl).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(secret))
}

func makeSubscribeToken(secret, user, channel string, ttl time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"sub":     user,
		"channel": channel,
		"exp":     time.Now().Add(ttl).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(secret))
}

func authConnectHandler(secret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.URL.Query().Get("user")
		if user == "" {
			user = "user123"
		}
		tok, err := makeConnectToken(secret, user, time.Hour)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"token": tok})
	}
}

func authSubscribeHandler(secret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.URL.Query().Get("user")
		if user == "" {
			user = "user123"
		}
		channel := r.URL.Query().Get("channel")
		if channel == "" {
			channel = "channel"
		}
		tok, err := makeSubscribeToken(secret, user, channel, time.Hour)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"token": tok})
	}
}

type publishRequest struct {
	Channel string          `json:"channel"`
	Data    json.RawMessage `json:"data"`
}

func publishHandler(apiKey string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var req publishRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if req.Channel == "" || len(req.Data) == 0 {
			http.Error(w, "channel and data required", http.StatusBadRequest)
			return
		}

		// Parse the message data to extract user and message
		var messageData map[string]interface{}
		if err := json.Unmarshal(req.Data, &messageData); err != nil {
			http.Error(w, "invalid message data", http.StatusBadRequest)
			return
		}

		user, _ := messageData["user"].(string)
		text, _ := messageData["text"].(string)

		// Store message in Redis stream for consumer groups
		if user != "" && text != "" {
			if err := publishMessageToStream(user, text); err != nil {
				log.Printf("Warning: Failed to store message in Redis stream: %v", err)
				// Continue with Centrifugo publish even if Redis fails
			}
		}

		// Centrifugo HTTP API request
		payload := map[string]any{
			"method": "publish",
			"params": map[string]any{
				"channel": req.Channel,
				"data":    json.RawMessage(req.Data),
			},
		}
		body, _ := json.Marshal(payload)
		httpReq, _ := http.NewRequest(http.MethodPost, "http://localhost:8000/api", bytes.NewReader(body))
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Authorization", "apikey "+apiKey)

		resp, err := http.DefaultClient.Do(httpReq)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	}
}

type chatMessageRequest struct {
	User    string `json:"user"`
	Message string `json:"message"`
}

func sendMessageHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		var req chatMessageRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		if req.User == "" || req.Message == "" {
			http.Error(w, "user and message required", http.StatusBadRequest)
			return
		}

		if err := publishMessageToStream(req.User, req.Message); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "message sent"})
	}
}

func getMessagesHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		consumerName := r.URL.Query().Get("consumer")
		if consumerName == "" {
			consumerName = "default-consumer"
		}

		countStr := r.URL.Query().Get("count")
		count := int64(10) // default
		if countStr != "" {
			if c, err := strconv.ParseInt(countStr, 10, 64); err == nil && c > 0 {
				count = c
			}
		}

		messages, err := getMessagesFromStream(consumerName, count)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"messages": messages,
		})
	}
}

const chatStream = "chat:messages"
const consumerGroup = "chat-consumers"

// publishMessageToStream publishes a message to the Redis stream
func publishMessageToStream(user, message string) error {
	ctx := context.Background()

	// Add message to stream
	err := redisClient.XAdd(ctx, &redis.XAddArgs{
		Stream: chatStream,
		Values: map[string]interface{}{
			"user":    user,
			"message": message,
			"time":    time.Now().Unix(),
		},
	}).Err()

	return err
}

// createConsumerGroup creates the consumer group if it doesn't exist
func createConsumerGroup() error {
	ctx := context.Background()

	// First ensure the stream exists by adding a dummy message if needed
	exists, err := redisClient.Exists(ctx, chatStream).Result()
	if err != nil {
		return err
	}

	if exists == 0 {
		// Create stream with a dummy message
		err = redisClient.XAdd(ctx, &redis.XAddArgs{
			Stream: chatStream,
			Values: map[string]interface{}{"init": "true"},
		}).Err()
		if err != nil {
			return err
		}
	}

	// Now create the consumer group
	err = redisClient.XGroupCreate(ctx, chatStream, consumerGroup, "0").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		return err
	}

	return nil
}

// getMessagesFromStream reads messages from the stream for a consumer
func getMessagesFromStream(consumerName string, count int64) ([]map[string]interface{}, error) {
	ctx := context.Background()

	// Read pending messages first
	pendingMessages, err := redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    consumerGroup,
		Consumer: consumerName,
		Streams:  []string{chatStream, ">"},
		Count:    count,
		Block:    0,
	}).Result()

	if err != nil {
		// If the consumer group doesn't exist, try to create it
		if strings.Contains(err.Error(), "NOGROUP") {
			// Try to create the consumer group
			if createErr := redisClient.XGroupCreate(ctx, chatStream, consumerGroup, "0").Err(); createErr != nil {
				// If stream doesn't exist yet, create it with a dummy message first
				if strings.Contains(createErr.Error(), "BUSYGROUP") {
					// Group already exists, this shouldn't happen but just continue
				} else {
					// Try to create stream with a dummy message
					redisClient.XAdd(ctx, &redis.XAddArgs{
						Stream: chatStream,
						Values: map[string]interface{}{"init": "true"},
					})
					// Now try to create the group again
					redisClient.XGroupCreate(ctx, chatStream, consumerGroup, "0").Err()
				}
			}
			// Retry reading after creating the group
			pendingMessages, err = redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group:    consumerGroup,
				Consumer: consumerName,
				Streams:  []string{chatStream, ">"},
				Count:    count,
				Block:    0,
			}).Result()
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	var messages []map[string]interface{}
	for _, stream := range pendingMessages {
		for _, message := range stream.Messages {
			// Skip the dummy initialization message
			if initVal, exists := message.Values["init"]; exists && initVal == "true" {
				redisClient.XAck(ctx, chatStream, consumerGroup, message.ID)
				continue
			}

			msg := map[string]interface{}{
				"id": message.ID,
			}
			for k, v := range message.Values {
				msg[k] = v
			}
			messages = append(messages, msg)

			// Acknowledge the message
			redisClient.XAck(ctx, chatStream, consumerGroup, message.ID)
		}
	}

	return messages, nil
}

// startRedisToCentrifugoBridge starts a background goroutine that reads from Redis streams
// and publishes messages to Centrifugo channels
func startRedisToCentrifugoBridge(apiKey string) {
	go func() {
		consumerName := "centrifugo-bridge"
		channel := "channel" // Default channel, could be made configurable

		for {
			// Read messages from Redis stream
			messages, err := getMessagesFromStream(consumerName, 10)
			if err != nil {
				log.Printf("Error reading from Redis stream: %v", err)
				time.Sleep(1 * time.Second)
				continue
			}

			// Publish each message to Centrifugo
			for _, msg := range messages {
				user, _ := msg["user"].(string)
				message, _ := msg["message"].(string)
				timeVal, _ := msg["time"].(string)

				if user != "" && message != "" {
					// Convert time to timestamp
					var ts int64
					if timeVal != "" {
						if t, err := strconv.ParseInt(timeVal, 10, 64); err == nil {
							ts = t
						}
					}

					// Publish to Centrifugo
					payload := map[string]any{
						"method": "publish",
						"params": map[string]any{
							"channel": channel,
							"data": map[string]any{
								"user": user,
								"text": message,
								"ts":   ts,
							},
						},
					}

					body, _ := json.Marshal(payload)
					httpReq, _ := http.NewRequest(http.MethodPost, "http://localhost:8000/api", bytes.NewReader(body))
					httpReq.Header.Set("Content-Type", "application/json")
					httpReq.Header.Set("Authorization", "apikey "+apiKey)

					resp, err := http.DefaultClient.Do(httpReq)
					if err != nil {
						log.Printf("Error publishing to Centrifugo: %v", err)
						continue
					}
					resp.Body.Close()

					if resp.StatusCode != http.StatusOK {
						log.Printf("Centrifugo publish failed with status: %d", resp.StatusCode)
					}
				}
			}

			// Small delay to prevent busy looping
			time.Sleep(500 * time.Millisecond)
		}
	}()
}

func main() {
	// Initialize Redis client
	redisClient = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	// Test Redis connection
	_, err := redisClient.Ping(context.Background()).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Println("Connected to Redis at localhost:6739")

	// Create consumer group
	if err := createConsumerGroup(); err != nil {
		log.Printf("Warning: Could not create consumer group: %v", err)
	}

	port := "3000"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	// Start the Redis-to-Centrifugo bridge
	startRedisToCentrifugoBridge(cfg.HTTPAPI.Key)

	mux := http.NewServeMux()
	// API endpoints
	mux.HandleFunc("/auth/connect", authConnectHandler(cfg.Client.Token.HMACSecretKey))
	mux.HandleFunc("/auth/subscribe", authSubscribeHandler(cfg.Client.Token.HMACSecretKey))
	mux.HandleFunc("/api/publish", publishHandler(cfg.HTTPAPI.Key))

	// Chat endpoints
	mux.HandleFunc("/chat/send", sendMessageHandler())
	mux.HandleFunc("/chat/messages", getMessagesHandler())

	// Static files from current dir
	mux.Handle("/", http.FileServer(http.Dir(".")))

	// Wrap with no-cache headers
	handler := &NoCacheHandler{handler: mux}

	fmt.Printf("Server running on http://localhost:%s\n", port)
	fmt.Println("Press Ctrl+C to stop")

	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal(err)
	}
}

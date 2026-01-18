package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Config struct {
	Client struct {
		Token struct {
			HMACSecretKey string `json:"hmac_secret_key"`
		} `json:"token"`
	} `json:"client"`
}

func main() {
	var user string
	var channel string
	var ttl int
	flag.StringVar(&user, "user", "user123", "User ID (sub)")
	flag.StringVar(&channel, "channel", "channel", "Channel to subscribe")
	flag.IntVar(&ttl, "ttl", 3600, "Token TTL seconds")
	flag.Parse()

	data, err := os.ReadFile("config.json")
	if err != nil {
		fmt.Println("Error reading config.json:", err)
		return
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		fmt.Println("Error parsing config.json:", err)
		return
	}
	secret := cfg.Client.Token.HMACSecretKey

	claims := jwt.MapClaims{
		"sub":     user,
		"channel": channel,
		"exp":     time.Now().Add(time.Duration(ttl) * time.Second).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := t.SignedString([]byte(secret))
	if err != nil {
		fmt.Println("Error generating subscribe token:", err)
		return
	}
	fmt.Println(s)
}

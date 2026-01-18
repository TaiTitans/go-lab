package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Give the ball to a random player every second for 10 seconds
type Player struct {
	ID      int
	HasBall bool
}

func main() {
	rand.Seed(time.Now().Unix())

	numPlayers := 20
	duration := 10 * time.Second

	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	players := make([]*Player, numPlayers)
	// Initialize players
	for i := 0; i < numPlayers; i++ {
		players[i] = &Player{ID: i + 1}
	}

	// Choose a random player to start with the ball
	currentPlayer := rand.Intn(numPlayers)
	players[currentPlayer].HasBall = true
	fmt.Printf("Player %d starts with the ball\n", players[currentPlayer].ID)
	// Start passing the ball
	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				fmt.Println("Time's up!!")
				return
			case <-ticker.C:
				// Find the player with the ball
				nextHolder := rand.Intn(numPlayers)
				for nextHolder == currentPlayer {
					nextHolder = rand.Intn(numPlayers)
				}
				// Pass the ball
				players[currentPlayer].HasBall = false
				players[nextHolder].HasBall = true

				fmt.Printf("Player %d passed the ball to Player %d\n", players[currentPlayer].ID, players[nextHolder].ID)
				currentPlayer = nextHolder
			}
		}
	}()
	wg.Wait()
	// Print final state
	for _, player := range players {
		if player.HasBall {
			println("Player", player.ID, "has the ball.")
		}
	}

}

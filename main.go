// main.go
package main

import (
	"practice/api_server"
	"practice/game_engine"
	"practice/mock_user_engine"
	"time"
)

func main() {
	// Initialize Game Engine
	game := game_engine.NewGameEngine("yes", 10000)
	game.Start()

	// Initialize API Server
	api := api_server.NewAPI(game)
	go api.Start(":8080")

	// Give server a moment to start
	time.Sleep(2 * time.Second)

	// Start Mock Users
	mock_user_engine.SendResponses("http://localhost:8080", 10000, "yes")

	// Wait for all users to finish (roughly)
	time.Sleep(10 * time.Second)

	// Print metrics
	correct, incorrect := game.Metrics()
	println("Correct answers:", correct)
	println("Incorrect answers:", incorrect)
}

// api_server/server.go
package api_server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"practice/game_engine"
)

type API struct {
	GameEngine *game_engine.GameEngine
}

func NewAPI(game *game_engine.GameEngine) *API {
	return &API{GameEngine: game}
}

func (api *API) Start(address string) {
	http.HandleFunc("/submit", api.submitHandler)
	fmt.Printf("API server running on %s\n", address)
	log.Fatal(http.ListenAndServe(address, nil))
}

func (api *API) submitHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var resp game_engine.Response
	if err := json.NewDecoder(r.Body).Decode(&resp); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Forward response to Game Engine
	select {
	case api.GameEngine.Responses <- resp:
	default:
		// Prevent blocking in case channel is full
		fmt.Println("Dropping response for", resp.UserID)
	}

	w.WriteHeader(http.StatusOK)
}

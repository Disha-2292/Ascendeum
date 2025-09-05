// mock_user_engine/mocker.go
package mock_user_engine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"practice/game_engine"
	"time"
)

type Response struct {
	UserID string `json:"user_id"`
	Answer string `json:"answer"`
}

func SendResponses(apiURL string, numUsers int, correctAnswer string) {
	rand.Seed(time.Now().UnixNano())
	for i := 0; i < numUsers; i++ {
		go func(userID int) {
			startTime := time.Now()
			resp := game_engine.Response{
				UserID: fmt.Sprintf("USERID-%d", userID),

				Answer: []string{"yes", "no"}[rand.Intn(2)],
			}

			// Random delay between 10ms and 1000ms
			time.Sleep(time.Duration(rand.Intn(991)+10) * time.Millisecond)
			resp.Elapsed = time.Since(startTime) //
			payload, _ := json.Marshal(resp)
			_, err := http.Post(apiURL+"/submit", "application/json", bytes.NewBuffer(payload))
			if err != nil {
				fmt.Println("Failed to send response for", resp.UserID, err)
			}
		}(i)
	}
}

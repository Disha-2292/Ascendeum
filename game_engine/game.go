// game_engine/game_engine.go
package game_engine

import (
	"fmt"
	"sync/atomic"
	"time"
)

type Response struct {
	UserID  string        `json:"user_id"`
	Answer  string        `json:"answer"`
	Elapsed time.Duration `json:"-"`
}

type GameEngine struct {
	correctAnswer  string
	winnerFound    atomic.Bool
	correctCount   atomic.Int64
	incorrectCount atomic.Int64
	Responses      chan Response
}

func NewGameEngine(correctAnswer string, buffer int) *GameEngine {
	return &GameEngine{
		correctAnswer: correctAnswer,
		Responses:     make(chan Response, buffer),
	}
}

func (g *GameEngine) Start() {
	go func() {
		for resp := range g.Responses {
			if resp.Answer == g.correctAnswer {
				g.correctCount.Add(1)
				if !g.winnerFound.Load() {
					g.winnerFound.Store(true)
					fmt.Printf("Winner is: %s (time taken: %v)\n", resp.UserID, resp.Elapsed)
				}
			} else {
				g.incorrectCount.Add(1)
			}
		}
	}()
}

func (g *GameEngine) Metrics() (correct, incorrect int64) {
	return g.correctCount.Load(), g.incorrectCount.Load()
}

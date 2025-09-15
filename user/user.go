package user

import (
	"math/rand"
	"time"
)

type User struct {
	ID      int           `json:"id"`
	Latency time.Duration `json:"-"`
}

type UserAction struct {
	UserID    int       `json:"user_id"`
	Answer    bool      `json:"answer"`
	Timestamp time.Time `json:"timestamp"`
	LatencyMS int       `json:"latency_ms"`
}

func NewUser(id int, minLatency, maxLatency time.Duration) *User {
	latencyRange := int(maxLatency - minLatency)
	latency := minLatency + time.Duration(rand.Intn(latencyRange))

	return &User{
		ID:      id,
		Latency: latency,
	}
}

func (u *User) GenerateAction() *UserAction {
	answer := rand.Float32() < 0.25 // 25% chance of correct answer

	return &UserAction{
		UserID:    u.ID,
		Answer:    answer,
		Timestamp: time.Now(),
		LatencyMS: int(u.Latency / time.Millisecond),
	}
}

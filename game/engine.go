package game

import (
	"GameSimulator/user"
	"context"
	"sync"
	"time"
)

type GameEngine struct {
	users          []*user.User
	winner         *user.UserAction
	winnerMutex    sync.RWMutex
	ctx            context.Context
	cancel         context.CancelFunc
	wg             sync.WaitGroup
	totalUsers     int
	minLatency     time.Duration
	maxLatency     time.Duration
	actionInterval time.Duration
}

func NewGameEngine(totalUsers int, minLatency, maxLatency, actionInterval time.Duration) *GameEngine {
	ctx, cancel := context.WithCancel(context.Background())
	return &GameEngine{
		users:          make([]*user.User, 0, totalUsers),
		ctx:            ctx,
		cancel:         cancel,
		totalUsers:     totalUsers,
		minLatency:     minLatency,
		maxLatency:     maxLatency,
		actionInterval: actionInterval,
	}
}

func (g *GameEngine) InitializeUsers() {
	for i := 0; i < g.totalUsers; i++ {
		user := user.NewUser(i+1, g.minLatency, g.maxLatency)
		g.users = append(g.users, user)
	}
}

func (g *GameEngine) Start() {
	g.wg.Add(len(g.users))

	for _, user := range g.users {
		go g.simulateUser(user)
	}
}

func (g *GameEngine) simulateUser(u *user.User) {
	defer g.wg.Done()

	ticker := time.NewTicker(g.actionInterval)
	defer ticker.Stop()

	for {
		select {
		case <-g.ctx.Done():
			return
		case <-ticker.C:
			action := u.GenerateAction()
			g.processAction(action)
		}
	}
}

func (g *GameEngine) processAction(action *user.UserAction) {
	// Simulate network latency
	time.Sleep(time.Duration(action.LatencyMS) * time.Millisecond)

	g.winnerMutex.Lock()
	defer g.winnerMutex.Unlock()

	// If we already have a winner with correct answer, ignore subsequent actions
	if g.winner != nil && g.winner.Answer {
		return
	}

	// Check if this is a winning answer
	if action.Answer {
		if g.winner == nil || action.Timestamp.Before(g.winner.Timestamp) {
			g.winner = action
		}
	}
}

func (g *GameEngine) GetWinner() *user.UserAction {
	g.winnerMutex.RLock()
	defer g.winnerMutex.RUnlock()
	return g.winner
}

func (g *GameEngine) Stop() {
	g.cancel()
	g.wg.Wait()
}

func (g *GameEngine) GetUserCount() int {
	return len(g.users)
}

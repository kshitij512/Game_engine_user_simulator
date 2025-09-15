package network

import (
	"GameSimulator/user"
	"math/rand"
	"time"
)

type NetworkSimulator struct {
	inputChan  chan *user.UserAction
	outputChan chan *user.UserAction
}

func NewNetworkSimulator(bufferSize int) *NetworkSimulator {
	return &NetworkSimulator{
		inputChan:  make(chan *user.UserAction, bufferSize),
		outputChan: make(chan *user.UserAction, bufferSize),
	}
}

func (n *NetworkSimulator) Start(workerCount int) {
	for i := 0; i < workerCount; i++ {
		go n.processActions()
	}
}

func (n *NetworkSimulator) processActions() {
	for action := range n.inputChan {
		latency := time.Duration(rand.Intn(990)+10) * time.Millisecond
		time.AfterFunc(latency, func() {
			select {
			case n.outputChan <- action:
				// Action delivered
			default:
				// Output channel full
			}
		})
	}
}

func (n *NetworkSimulator) SubmitAction(action *user.UserAction) {
	select {
	case n.inputChan <- action:
		// Action submitted
	default:
		// Input channel full
	}
}

func (n *NetworkSimulator) GetDelayedActions() <-chan *user.UserAction {
	return n.outputChan
}

func (n *NetworkSimulator) Stop() {
	close(n.inputChan)
	close(n.outputChan)
}

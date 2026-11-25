package main

import (
	"fmt"
)

type ServerState int

const (
	StateIdle ServerState = iota
	StateRunning
	StateStopped
	StateError
)

var stateNames = map[ServerState]string{
	StateIdle:    "Idle",
	StateRunning: "Running",
	StateStopped: "Stopped",
	StateError:   "Error",
}

func (ss ServerState) String() string {
	return stateNames[ss]
}

func main() {
	ns := transition(StateIdle)
	fmt.Println(ns)

	ns2 := transition(ns)
	fmt.Println(ns2)
}

func transition(state ServerState) ServerState {
	switch state {
	case StateIdle:
		return StateRunning

	case StateRunning, StateStopped:
		return StateIdle
	case StateError:
		return StateError
	default:
		panic(fmt.Sprintf("Unknown state: %v", state))
	}
}

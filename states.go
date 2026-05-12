package main

import "math/rand"

type PetState int

const (
    StateWalking PetState = iota
    StateIdle
    StateSleeping
    StateChasing  // new!
)

type StateMachine struct {
    Current   PetState
    ticksLeft int
}

func NewStateMachine() *StateMachine {
    return &StateMachine{
        Current:   StateWalking,
        ticksLeft: randomDuration(StateWalking),
    }
}

func randomDuration(s PetState) int {
    switch s {
    case StateWalking:
        return 60 * (3 + rand.Intn(5))
    case StateIdle:
        return 60 * (2 + rand.Intn(4))
    case StateSleeping:
        return 60 * (4 + rand.Intn(6))
    case StateChasing:
        return 60 * 2 // chase for 2 seconds max
    default:
        return 60 * 3
    }
}

func nextState(current PetState) PetState {
    options := []PetState{StateWalking, StateIdle, StateSleeping}
    var choices []PetState
    for _, o := range options {
        if o != current {
            choices = append(choices, o)
        }
    }
    return choices[rand.Intn(len(choices))]
}

func (sm *StateMachine) Update() {
    sm.ticksLeft--
    if sm.ticksLeft <= 0 {
        sm.Current = nextState(sm.Current)
        sm.ticksLeft = randomDuration(sm.Current)
    }
}

// Force a state change from outside (e.g. mouse proximity)
func (sm *StateMachine) ForceState(s PetState) {
    sm.Current = s
    sm.ticksLeft = randomDuration(s)
}
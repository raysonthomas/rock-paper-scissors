package rps

import (
	"math/rand"
	"time"
)

const (
	ROCK     = 0 // beats scissors. (scissors + 1) % 3 = 0
	PAPER    = 1 // beats rock. (rock + 1) % 3 = 1
	SCISSORS = 2 // beats paper. (paper + 1) % 3 = 2
)

type Round struct {
	Message        string `json:"message"`
	ComputerChoice string `json:"computer_choice"`
	RoundResult    string `json:"round_result"`
}

// Create slices of string for choices and results

var winMessages = []string{
	"Great Job!",
	"Nice Work!",
	"You are a winner!",
}

var loseMessages = []string{
	"Oh no!",
	"Better luck next time!",
	"This is just not your day!",
}

var drawMessages = []string{
	"Great minds think alike!",
	"No one won, you can try again!",
	"It is a draw, uh oh!",
}

func PlayRound(playerValue int) Round {
	rand.Seed(time.Now().UnixNano())
	computerValue := rand.Intn(3)
	computerChoice := ""
	roundResult := ""

	switch computerValue {
	case ROCK:
		computerChoice = "Computer chose ROCK"
		break
	case PAPER:
		computerChoice = "Computer chose PAPER"
		break
	case SCISSORS:
		computerChoice = "Computer chose SCISSORS"
		break
	default:
	}
	// Generate a random number from 0 - 2 to select a message
	messageInt := rand.Intn(3)

	message := ""

	if playerValue == computerValue {
		roundResult = "It's a draw!"
		message = drawMessages[messageInt]

	} else if playerValue == (computerValue+1)%3 {
		roundResult = "Player wins!"
		message = winMessages[messageInt]

	} else {
		roundResult = "Computer wins!"
		message = loseMessages[messageInt]
	}

	var result Round
	result.Message = message
	result.ComputerChoice = computerChoice
	result.RoundResult = roundResult
	return result
}

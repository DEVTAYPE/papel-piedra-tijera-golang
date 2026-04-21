package rps

import (
	"math/rand"
	"strconv"
)

const (
	ROCK     = 0 // Piedra
	PAPER    = 1 // Papel
	SCISSORS = 2 // Tijera
)

type Round struct {
	Message           string `json:"message"`
	ComputerChoice    string `json:"computer_choice"`
	RoundResult       string `json:"round_result"`
	ComputerChoiceInt int    `json:"computer_choice_int"`
	ComputerScore     string `json:"computer_score"`
	PlayerScore       string `json:"player_score"`
}

var winMessage = []string{
	"Bien echo!",
	"Buen trabajo!",
	"Deberia comprar un boleto de loteria",
}

var loseMessage = []string{
	"Mejor suerte la proxima vez",
	"No te desanimes",
	"Sigue intentandolo",
}

var drawMessage = []string{
	"Empate!",
	"Intentalo de nuevo",
	"Casi!",
}

var ComputerScore, PlayerSore int

// playRound es la lógica pura del juego; permite inyectar valores para pruebas.
func playRound(playerValue, computerValue, messageInt int) Round {
	var computerChoice, roundResult string
	var computerChoiceInt int

	switch computerValue {
	case ROCK:
		computerChoiceInt = ROCK
		computerChoice = "Piedra"
	case PAPER:
		computerChoiceInt = PAPER
		computerChoice = "Papel"
	case SCISSORS:
		computerChoiceInt = SCISSORS
		computerChoice = "Tijera"
	}

	var message string

	if playerValue == computerValue {
		roundResult = "Empate"
		message = drawMessage[messageInt]
	} else if (playerValue == ROCK && computerValue == SCISSORS) ||
		(playerValue == PAPER && computerValue == ROCK) ||
		(playerValue == SCISSORS && computerValue == PAPER) {
		roundResult = "Gana el jugador"
		message = winMessage[messageInt]
		PlayerSore++
	} else {
		roundResult = "Gana la computadora"
		message = loseMessage[messageInt]
		ComputerScore++
	}

	return Round{
		Message:           message,
		ComputerChoice:    computerChoice,
		RoundResult:       roundResult,
		ComputerChoiceInt: computerChoiceInt,
		ComputerScore:     strconv.Itoa(ComputerScore),
		PlayerScore:       strconv.Itoa(PlayerSore),
	}
}

// PlayRound genera aleatoriamente la elección de la computadora y llama a playRound.
func PlayRound(playerValue int) Round {
	return playRound(playerValue, rand.Intn(3), rand.Intn(3))
}

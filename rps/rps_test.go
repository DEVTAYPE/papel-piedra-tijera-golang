package rps

import "testing"

func TestPlayRound(t *testing.T) {
	// Reseteamos los scores globales antes de cada corrida de tests.
	ComputerScore = 0
	PlayerSore = 0

	tests := []struct {
		name          string
		playerValue   int
		computerValue int
		messageInt    int // índice fijo para el mensaje (evita aleatoriedad)
		expectedRound Round
	}{
		{
			name:          "Empate - Piedra vs Piedra",
			playerValue:   ROCK,
			computerValue: ROCK,
			messageInt:    0, // drawMessage[0] = "Empate!"
			expectedRound: Round{
				Message:           "Empate!",
				ComputerChoice:    "Piedra",
				RoundResult:       "Empate",
				ComputerChoiceInt: ROCK,
				ComputerScore:     "0",
				PlayerScore:       "0",
			},
		},
		{
			name:          "Jugador gana - Piedra vs Tijera",
			playerValue:   ROCK,
			computerValue: SCISSORS,
			messageInt:    0, // winMessage[0] = "Bien echo!"
			expectedRound: Round{
				Message:           "Bien echo!",
				ComputerChoice:    "Tijera",
				RoundResult:       "Gana el jugador",
				ComputerChoiceInt: SCISSORS,
				ComputerScore:     "0",
				PlayerScore:       "1",
			},
		},
		{
			name:          "Computadora gana - Piedra vs Papel",
			playerValue:   ROCK,
			computerValue: PAPER,
			messageInt:    0, // loseMessage[0] = "Mejor suerte la proxima vez"
			expectedRound: Round{
				Message:           "Mejor suerte la proxima vez",
				ComputerChoice:    "Papel",
				RoundResult:       "Gana la computadora",
				ComputerChoiceInt: PAPER,
				ComputerScore:     "1",
				PlayerScore:       "1",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			round := playRound(tt.playerValue, tt.computerValue, tt.messageInt)
			if round != tt.expectedRound {
				t.Errorf("playRound() =\n  %+v\nwant\n  %+v", round, tt.expectedRound)
			}
		})
	}
}

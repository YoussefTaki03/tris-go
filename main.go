package main

import (
	"fmt"
	"math/rand"
	"time"
)

var board = [3][3]string{
	{" ", " ", " "},
	{" ", " ", " "},
	{" ", " ", " "},
}

// Griglia da disegnare nel terminale.
func printBoard() {
	fmt.Println("  0 1 2")
	for i := 0; i < 3; i++ {
		fmt.Printf("%d %s\n", i, board[i])
	}
}

// Controlla se il giocatore indicato ha fatto tris.
func checkWin(player string) bool {
	for i := 0; i < 3; i++ {
		if (board[i][0] == player && board[i][1] == player && board[i][2] == player) ||
			(board[0][i] == player && board[1][i] == player && board[2][i] == player) {
			return true
		}
	}

	if (board[0][0] == player && board[1][1] == player && board[2][2] == player) ||
		(board[0][2] == player && board[1][1] == player && board[2][0] == player) {
		return true
	}

	return false
}

func isBoardFull() bool {
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[i][j] == " " {
				return false
			}
		}
	}
	return true
}

// linee vincenti: le 8 possibili combinazioni di righe, colonne e diagonali.
var linee = [][3][2]int{
	{{0, 0}, {0, 1}, {0, 2}},
	{{1, 0}, {1, 1}, {1, 2}},
	{{2, 0}, {2, 1}, {2, 2}},
	{{0, 0}, {1, 0}, {2, 0}},
	{{0, 1}, {1, 1}, {2, 1}},
	{{0, 2}, {1, 2}, {2, 2}},
	{{0, 0}, {1, 1}, {2, 2}},
	{{0, 2}, {1, 1}, {2, 0}},
}

// Cerca una linea dove il giocatore ha gia' due caselle: mette il segno nella terza.
// La partita e' sempre computer contro umano, quindi il segno da mettere e' "O".
func tryWinOrBlock(player string) bool {
	for _, linea := range linee {
		conteggio := 0
		var casellaVuota [2]int
		vuote := 0

		for _, cella := range linea {
			valore := board[cella[0]][cella[1]]
			if valore == player {
				conteggio++
			} else if valore == " " {
				vuote++
				casellaVuota = cella
			}
		}

		// Due segni del giocatore e una casella libera: e' la linea da chiudere.
		if conteggio == 2 && vuote == 1 {
			board[casellaVuota[0]][casellaVuota[1]] = "O"
			return true
		}
	}
	return false
}

func computerMove() {
	// 1. Prova a vincere.
	if tryWinOrBlock("O") {
		return
	}
	// 2. Prova a bloccare il tris dell'avversario.
	if tryWinOrBlock("X") {
		return
	}
	// 3. Altrimenti sceglie una casella libera a caso.
	for {
		row := rand.Intn(3)
		col := rand.Intn(3)
		if board[row][col] == " " {
			board[row][col] = "O"
			return
		}
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	var currentPlayer string = "X"

	for {
		printBoard()

		if currentPlayer == "X" {
			var row, col int
			fmt.Printf("Turno del giocatore %s. Inserisci riga (0-2): ", currentPlayer)
			_, errRiga := fmt.Scan(&row)
			fmt.Printf("Inserisci colonna (0-2): ")
			_, errColonna := fmt.Scan(&col)

			// Input non numerico: si richiede la mossa.
			// Se l'input e' finito (EOF), il gioco si chiude invece di ripetere l'errore.
			if errRiga != nil || errColonna != nil {
				fmt.Println("Devi scrivere due numeri da 0 a 2. Il gioco termina.")
				return
			}

			if row < 0 || row >= 3 || col < 0 || col >= 3 || board[row][col] != " " {
				fmt.Println("Mossa non valida. Riprova.")
				continue
			}

			board[row][col] = currentPlayer

			if checkWin(currentPlayer) {
				printBoard()
				fmt.Printf("Il giocatore %s ha vinto!\n", currentPlayer)
				break
			}
		} else {
			computerMove()
			if checkWin("O") {
				printBoard()
				fmt.Println("Il computer ha vinto!")
				break
			}
		}

		if isBoardFull() {
			printBoard()
			fmt.Println("La partita è finita in pareggio.")
			break
		}

		// Cambia il giocatore
		if currentPlayer == "X" {
			currentPlayer = "O"
		} else {
			currentPlayer = "X"
		}
	}
}

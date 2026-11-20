// Package game enthält eine Partie Schere, Stein, Papier zwischen zwei Spielern.
package game

// Diese Aufgaben schreiben den Ablauf einer Runde und die Ausgabe des
// Punktestands. `Game` kennt die Spieler nur über das Interface `player.Player`.

import (
	"fmt"

	"rock-paper-scissors/player"
)

// Game ist eine Partie zwischen zwei Spielern.
type Game struct {
	Player1 player.Player
	Player2 player.Player
}

// NewHumanGame liefert eine neue Partie zwischen zwei Menschen
// mit den Namen `name1` und `name2`.
func NewHumanGame(name1, name2 string) *Game {
	return &Game{
		Player1: player.NewHuman(name1),
		Player2: player.NewHuman(name2),
	}
}

// NewBotGame liefert eine neue Partie zwischen einem Menschen mit dem Namen
// `name1` und einem Bot mit dem Namen `name2`.
func NewBotGame(name1, name2 string) *Game {
	return &Game{
		Player1: player.NewHuman(name1),
		Player2: player.NewBot(name2),
	}
}

// Felder vom Typ eines Interfaces:
// - Die Felder `Player1` und `Player2` haben den Typ `player.Player`.
//   Ob dahinter ein Mensch oder ein Bot steht, entscheidet allein die Funktion,
//   die die Partie erzeugt.
// - Die Methoden von `Game` rufen nur die Methoden des Interfaces auf.
//   Sie funktionieren deshalb für beide Arten von Partien, und für jeden
//   weiteren Typ, der das Interface erfüllt.

// Play spielt eine Runde: Die Methode fragt beide Spieler nach ihrem Zug und
// gibt die Züge aus, z. B. "Anna hat Stein gewählt.".
// Schlägt ein Zug den anderen, gibt sie den Gewinner aus, z. B. "Anna gewinnt.",
// erhöht seinen Punktestand und gibt den Punktestand mit `PrintScores` aus.
// Bei einem Unentschieden gibt sie "Unentschieden, noch einmal." aus
// und spielt die Runde noch einmal.
func (g *Game) Play() {
	move1 := g.Player1.GetMove()
	move2 := g.Player2.GetMove()

	fmt.Printf("%s hat %v gewählt.\n", g.Player1.GetName(), move1)
	fmt.Printf("%s hat %v gewählt.\n", g.Player2.GetName(), move2)

	// Hinweis:
	// Prüfen Sie mit der Methode `Beats`, welcher Zug gewinnt, z. B. mit
	// `move1.Beats(move2)`. Schlägt keiner der Züge den anderen,
	// ist es ein Unentschieden.
	// - Für die Wiederholung kann die Methode sich selbst aufrufen: `g.Play()`.

	if move1.Beats(move2) {
		fmt.Printf("%s gewinnt.\n", g.Player1.GetName())
		g.Player1.IncrementScore()
		g.PrintScores()
	} else if move2.Beats(move1) {
		fmt.Printf("%s gewinnt.\n", g.Player2.GetName())
		g.Player2.IncrementScore()
		g.PrintScores()
	} else {
		fmt.Println("Unentschieden, noch einmal.")
		g.Play()
	}
}

// PrintScores gibt den Punktestand beider Spieler aus: die Zeile "Punktestand:",
// für jeden Spieler eine um zwei Leerzeichen eingerückte Zeile mit Name und
// Punkten, z. B. "  Anna: 2", und eine Leerzeile.
func (g Game) PrintScores() {
	// Hinweis:
	// Verwenden Sie `fmt.Println` und `fmt.Printf`. Name und Punktestand
	// liefern die Methoden `GetName` und `GetScore` der Spieler.

	fmt.Println("Punktestand:")
	fmt.Printf("  %s: %d\n", g.Player1.GetName(), g.Player1.GetScore())
	fmt.Printf("  %s: %d\n", g.Player2.GetName(), g.Player2.GetScore())
	fmt.Println()
}

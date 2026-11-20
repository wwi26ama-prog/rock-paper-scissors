// Package player enthält die Spieler bei Schere, Stein, Papier:
// Menschen und Bots.
package player

// Diese Datei enthält keine Aufgaben. Sie definiert das Interface `Player`,
// das die Typen `Human` und `Bot` erfüllen.

import "rock-paper-scissors/values"

// Player ist ein Spieler bei Schere, Stein, Papier.
type Player interface {
	// GetName liefert den Namen des Spielers.
	GetName() string
	// GetScore liefert den Punktestand des Spielers.
	GetScore() int
	// IncrementScore erhöht den Punktestand des Spielers um eins.
	IncrementScore()
	// GetMove liefert einen Zug des Spielers.
	GetMove() values.Value
}

// Ein Interface:
// - Ein Interface zählt Methoden auf, die ein Typ haben muss, aber nicht,
//   wie sie arbeiten. `Human` fragt in `GetMove` nach einem Zug,
//   `Bot` wählt ihn zufällig.
// - Ein Typ erfüllt das Interface, sobald er alle diese Methoden hat.
//   Er muss das nirgends angeben.
// - Eine Variable vom Typ `Player` kann einen Wert jedes Typs aufnehmen,
//   der das Interface erfüllt. Das Paket `game` kennt nur `Player` und kommt
//   deshalb mit Menschen und Bots gleichermaßen zurecht.
// - `IncrementScore` hat bei `Human` und `Bot` einen Zeiger als Empfänger.
//   Deshalb erfüllen nur die Zeigertypen `*Human` und `*Bot` das Interface,
//   nicht `Human` und `Bot` selbst. `NewHuman` und `NewBot` liefern Zeiger.

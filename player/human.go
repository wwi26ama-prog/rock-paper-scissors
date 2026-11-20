package player

// Diese Aufgaben schreiben die Methoden des Typs `Human`, eines Spielers,
// der seine Züge über die Tastatur eingibt.

import (
	"rock-paper-scissors/values"
)

// Human ist ein Spieler, der seine Züge über die Tastatur eingibt.
type Human struct {
	Name  string
	Score int
}

// NewHuman liefert einen neuen menschlichen Spieler mit dem Namen `name`
// und dem Punktestand `0`.
func NewHuman(name string) *Human {
	return &Human{Name: name, Score: 0}
}

// GetName liefert den Namen des Spielers.
//
// TODO
func (p Human) GetName() string {
	return ""
}

// GetScore liefert den Punktestand des Spielers.
//
// TODO
func (p Human) GetScore() int {
	return 0
}

// IncrementScore erhöht den Punktestand des Spielers um eins.
//
// TODO
func (p *Human) IncrementScore() {
}

// GetMove fragt den Spieler nach seinem Zug und liefert ihn:
// Die Methode zeigt die drei Züge mit den Zahlen `1` bis `3` an
// und liest eine Zahl ein. Bei einer anderen Eingabe fragt sie erneut.
// Endet die Eingabe (Strg+D), beendet sie das Programm.
//
// TODO
func (p Human) GetMove() values.Value {
	return values.Rock
}

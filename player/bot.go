package player

// Diese Aufgaben schreiben die Methoden des Typs `Bot`, eines Spielers,
// den der Computer spielt. Er wählt seine Züge zufällig.

import (
	"math/rand"

	"rock-paper-scissors/values"
)

// Bot ist ein Spieler, den der Computer spielt.
type Bot struct {
	Name  string
	Score int
}

// Ein Struct:
// - Ein Struct fasst mehrere Werte zu einem zusammen, hier den Namen und den
//   Punktestand eines Spielers. Jeder dieser Werte ist ein Feld mit Name und Typ.
// - `Bot{Name: name, Score: 0}` erzeugt einen Wert des Structs,
//   `&Bot{Name: name, Score: 0}` einen Zeiger auf einen solchen Wert.
// - Auf die Felder greift man mit einem Punkt zu, z. B. `bot.Name`.
//   Das gilt auch für einen Zeiger: Go folgt ihm dann selbst.

// NewBot liefert einen neuen Bot mit dem Namen `name` und dem Punktestand `0`.
func NewBot(name string) *Bot {
	return &Bot{Name: name, Score: 0}
}

// GetName liefert den Namen des Spielers.
func (p Bot) GetName() string {
	// Hinweis:
	// Mit `p.Name` greifen Sie auf das Feld `Name` des Spielers zu.

	return p.Name
}

// GetScore liefert den Punktestand des Spielers.
func (p Bot) GetScore() int {
	// Hinweis:
	// Mit `p.Score` greifen Sie auf den Punktestand des Spielers zu.

	return p.Score
}

// IncrementScore erhöht den Punktestand des Spielers um eins.
func (p *Bot) IncrementScore() {
	// Hinweis:
	// Sie können `p.Score` wie eine gewöhnliche Variable verändern.

	p.Score++
}

// Wert oder Zeiger als Empfänger:
// - Mit `(p Bot)` erhält die Methode eine Kopie des Spielers. Sie kann seine
//   Felder lesen, aber eine Änderung beträfe nur die Kopie und ginge nach
//   dem Aufruf verloren.
// - Mit `(p *Bot)` erhält die Methode einen Zeiger auf den Spieler.
//   `p.Score++` ändert dann den Punktestand des Spielers selbst.
// - Aufgerufen werden beide gleich, z. B. `bot.GetScore()` und
//   `bot.IncrementScore()`: Go bildet den Zeiger oder folgt ihm bei Bedarf selbst.

// GetMove liefert einen zufälligen Zug.
func (p Bot) GetMove() values.Value {
	// Hinweis:
	// `rand.Intn(3)` liefert eine Zufallszahl von `0` bis `2`.
	// Mit `values.Value(...)` wandeln Sie die Zahl in einen Zug um.

	return values.Value(rand.Intn(3))
}

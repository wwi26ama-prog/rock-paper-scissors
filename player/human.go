package player

// Diese Aufgaben schreiben die Methoden des Typs `Human`, eines Spielers,
// der seine Züge über die Tastatur eingibt.

import (
	"fmt"
	"io"
	"os"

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
func (p Human) GetName() string {
	// Hinweis:
	// Mit `p.Name` greifen Sie auf das Feld `Name` des Spielers zu.

	return p.Name
}

// GetScore liefert den Punktestand des Spielers.
func (p Human) GetScore() int {
	// Hinweis:
	// Mit `p.Score` greifen Sie auf den Punktestand des Spielers zu.

	return p.Score
}

// IncrementScore erhöht den Punktestand des Spielers um eins.
func (p *Human) IncrementScore() {
	// Hinweis:
	// Sie können `p.Score` wie eine gewöhnliche Variable verändern.

	p.Score++
}

// GetMove fragt den Spieler nach seinem Zug und liefert ihn:
// Die Methode zeigt die drei Züge mit den Zahlen `1` bis `3` an
// und liest eine Zahl ein. Bei einer anderen Eingabe fragt sie erneut.
// Endet die Eingabe (Strg+D), beendet sie das Programm.
func (p Human) GetMove() values.Value {
	// Hinweis:
	// Geben Sie die Frage und die Züge mit `fmt.Printf` und `fmt.Println` aus,
	// z. B. `1: Stein`, und lesen Sie die Zahl mit `fmt.Scan` ein.
	// - Die Eingaben `1` bis `3` gehören zu den Konstanten `values.Rock`,
	//   `values.Paper` und `values.Scissors`, also zu den Zahlen `0` bis `2`.
	//   Mit `values.Value(...)` wandeln Sie eine Zahl in einen Zug um.
	// - Wiederholen Sie die Frage in einer Schleife, bis die Eingabe passt.
	// - `fmt.Scan` liefert als zweites Ergebnis einen Fehler. Am Ende der
	//   Eingabe ist das `io.EOF`. Dann beendet `os.Exit(0)` das Programm.

	for {
		fmt.Printf("%s, was wählst du?\n", p.Name)
		fmt.Println("  1: Stein")
		fmt.Println("  2: Papier")
		fmt.Println("  3: Schere")
		var choice int
		_, err := fmt.Scan(&choice)
		if err == io.EOF {
			fmt.Println("Keine Eingabe mehr, das Spiel wird beendet.")
			os.Exit(0)
		}
		if choice >= 1 && choice <= 3 {
			return values.Value(choice - 1)
		}
		fmt.Println("Bitte 1, 2 oder 3 eingeben.")
	}
	// Anmerkung:
	// Ende der Eingabe:
	// Am Ende der Eingabe liefert `fmt.Scan` bei jedem Aufruf sofort wieder
	// `io.EOF`. Ohne `os.Exit` fragte die Schleife dann endlos.
	// Sonst beendet ein Paket das Programm besser nicht selbst, sondern meldet
	// den Fehler dem Aufrufer. Dafür sieht das Interface `Player` aber keinen
	// Weg vor: `GetMove` liefert nur einen Zug.
}

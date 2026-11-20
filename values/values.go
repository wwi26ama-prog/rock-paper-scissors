// Package values enthält die Züge bei Schere, Stein, Papier.
package values

// Diese Aufgaben schreiben die Methoden des eigenen Typs `Value`
// für die drei Züge: Sie geben einen Zug als Text aus
// und prüfen, welcher von zwei Zügen gewinnt.

// Value ist ein Zug: Stein, Papier oder Schere.
type Value int

// Die drei Züge.
const (
	Rock Value = iota
	Paper
	Scissors
)

// Ein eigener Typ:
// - `type Value int` definiert den neuen Typ `Value`, dessen Werte ganze Zahlen
//   sind. `Value` und `int` sind aber verschiedene Typen: Wo ein `Value` erwartet
//   wird, passt keine Variable vom Typ `int`, und umgekehrt. Umwandeln lassen
//   sich die Werte mit `Value(n)` und `int(v)`.
// - `iota` zählt in einem `const`-Block von `0` an hoch: `Rock` ist `0`,
//   `Paper` ist `1` und `Scissors` ist `2`. Der Typ `Value` in der ersten
//   Zeile gilt für alle drei Konstanten.
// - Der Typ schränkt die Zahlen nicht ein: Auch `Value(3)` ist ein `Value`,
//   aber keiner der drei Züge.
// - Ein eigener Typ kann Methoden haben, wie `String` und `Beats` unten.

// String liefert den Namen des Zugs: "Stein", "Papier" oder "Schere".
// Für andere Zahlen liefert die Methode "Unbekannt".
func (v Value) String() string {
	// Hinweis:
	// Verwenden Sie eine `switch`-Anweisung mit einem `case` für jede Konstante.
	// Alle anderen Zahlen landen im Fall `default`.

	switch v {
	case Rock:
		return "Stein"
	case Paper:
		return "Papier"
	case Scissors:
		return "Schere"
	default:
		return "Unbekannt"
	}
}

// Die Methode `String`:
// - Der Empfänger `(v Value)` vor dem Namen macht die Funktion zu einer Methode
//   des Typs `Value`. Aufgerufen wird sie mit einem Wert und einem Punkt davor,
//   z. B. `Rock.String()`. In der Methode ist `v` dieser Wert.
// - `fmt.Println` und `%v` in `fmt.Printf` rufen die Methode `String` selbst auf,
//   wenn ein Typ eine hat. Deshalb gibt `fmt.Println(Rock)` `Stein` aus und nicht `0`.

// Beats liefert `true`, falls der Zug `v` den Zug `w` schlägt:
// Stein schlägt Schere, Schere schlägt Papier und Papier schlägt Stein.
// Bei gleichen Zügen schlägt keiner den anderen.
func (v Value) Beats(w Value) bool {
	// Hinweis:
	// Unterscheiden Sie mit `if`/`else if` oder `switch` die drei Züge für `v`
	// und vergleichen Sie `w` jeweils mit dem Zug, den `v` schlägt.
	// Alternativ lässt sich das Ergebnis berechnen: Wandeln Sie die Züge mit
	// `int(v)` und `int(w)` in Zahlen um und betrachten Sie die Reihenfolge
	// der Konstanten.

	return int(v) == (int(w)+1)%3
	// Anmerkung:
	// Rechnen statt unterscheiden:
	// In der Reihenfolge der Konstanten schlägt jeder Zug den vorherigen:
	// Papier (`1`) schlägt Stein (`0`) und Schere (`2`) schlägt Papier (`1`).
	// Mit `% 3` folgt auf Schere (`2`) wieder Stein (`0`), und Stein schlägt Schere.
	// Das gilt nur für die drei Züge, nicht für andere Zahlen wie `Value(3)`.
}

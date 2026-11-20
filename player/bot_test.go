package player

import (
	"fmt"
	"slices"

	"rock-paper-scissors/values"
)

func ExampleBot_IncrementScore() {
	p := NewBot("Alice")
	p.IncrementScore()
	p.IncrementScore()
	fmt.Println(p.GetScore())

	// Output:
	// 2
}

func ExampleBot_GetName() {
	p := NewBot("Alice")

	fmt.Println(p.GetName())

	// Output:
	// Alice
}

// Die Züge sind zufällig. Der Test prüft deshalb nur, dass nach vielen Zügen
// jeder der drei Züge vorkommt und kein anderer. Dass nach `300` Zügen einer
// fehlt, ist so unwahrscheinlich, dass es praktisch nie vorkommt.
func ExampleBot_GetMove() {
	p := NewBot("Alice")
	moves := []values.Value{}
	for range 300 {
		move := p.GetMove()
		if !slices.Contains(moves, move) {
			moves = append(moves, move)
		}
	}
	slices.Sort(moves)
	fmt.Println(moves)

	// Output:
	// [Stein Papier Schere]
}

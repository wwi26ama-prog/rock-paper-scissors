package player

import "fmt"

// Die Liste hat den Typ `[]Player` und enthält trotzdem einen `*Human`
// und einen `*Bot`: Beide erfüllen das Interface.
func ExamplePlayer() {
	players := []Player{NewHuman("Alice"), NewBot("Bob")}
	players[1].IncrementScore()

	for _, p := range players {
		fmt.Println(p.GetName(), p.GetScore())
	}

	// Output:
	// Alice 0
	// Bob 1
}

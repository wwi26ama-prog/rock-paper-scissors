package game

import "rock-paper-scissors/values"

func ExampleGame_PrintScores() {
	g := NewHumanGame("A", "B")
	g.PrintScores()

	g.Player1.IncrementScore()
	g.PrintScores()

	g.Player2.IncrementScore()
	g.PrintScores()

	// Output:
	// Punktestand:
	//   A: 0
	//   B: 0
	//
	// Punktestand:
	//   A: 1
	//   B: 0
	//
	// Punktestand:
	//   A: 1
	//   B: 1
}

// fixedPlayer ist ein Spieler für die Tests: Er macht der Reihe nach
// die Züge aus der Liste `moves`. Wie `Human` und `Bot` erfüllt er
// das Interface `player.Player` und lässt sich deshalb in einem `Game` verwenden.
type fixedPlayer struct {
	name  string
	score int
	moves []values.Value
}

func (p *fixedPlayer) GetName() string {
	return p.name
}

func (p *fixedPlayer) GetScore() int {
	return p.score
}

func (p *fixedPlayer) IncrementScore() {
	p.score++
}

func (p *fixedPlayer) GetMove() values.Value {
	move := p.moves[0]
	p.moves = p.moves[1:]
	return move
}

func ExampleGame_Play() {
	g := &Game{
		Player1: &fixedPlayer{
			name:  "Anna",
			moves: []values.Value{values.Rock, values.Paper, values.Paper},
		},
		Player2: &fixedPlayer{
			name:  "Ben",
			moves: []values.Value{values.Rock, values.Rock, values.Scissors},
		},
	}
	g.Play()
	g.Play()

	// Output:
	// Anna hat Stein gewählt.
	// Ben hat Stein gewählt.
	// Unentschieden, noch einmal.
	// Anna hat Papier gewählt.
	// Ben hat Stein gewählt.
	// Anna gewinnt.
	// Punktestand:
	//   Anna: 1
	//   Ben: 0
	//
	// Anna hat Papier gewählt.
	// Ben hat Schere gewählt.
	// Ben gewinnt.
	// Punktestand:
	//   Anna: 1
	//   Ben: 1
}

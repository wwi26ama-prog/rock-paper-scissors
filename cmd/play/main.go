package main

// Dieses Programm enthält keine Aufgaben. Es fragt nach den Namen der beiden
// Spieler und danach, ob ein Mensch oder der Computer den zweiten spielt.
// Dann spielt es zehn Runden mit den Typen aus den Paketen `game` und `player`.

import (
	"fmt"

	"rock-paper-scissors/game"
)

// rounds ist die Anzahl der Runden einer Partie.
const rounds = 10

func main() {
	var name1, name2 string
	fmt.Print("Bitte den Namen von Spieler 1 eingeben: ")
	fmt.Scanln(&name1)
	fmt.Print("Bitte den Namen von Spieler 2 eingeben: ")
	fmt.Scanln(&name2)

	var answer string
	fmt.Printf("Wird %s von einem Menschen gespielt? Falls ja, antworte mit \"Ja\" oder \"J\": ", name2)
	fmt.Scanln(&answer)

	var g *game.Game
	if answer == "J" || answer == "Ja" {
		fmt.Println("Zweispielerspiel")
		g = game.NewHumanGame(name1, name2)
	} else {
		fmt.Println("Einzelspielerspiel")
		g = game.NewBotGame(name1, name2)
	}

	for range rounds {
		g.Play()
	}
	// Eine Partie, zwei Arten von Spielern:
	// - Ob der zweite Spieler ein Mensch oder ein Bot ist, entscheidet nur
	//   die Wahl zwischen `NewHumanGame` und `NewBotGame`.
	//   Beide liefern einen `*game.Game`.
	// - Die Schleife ist für beide Fälle dieselbe: `Play` fragt die Spieler
	//   über das Interface `player.Player` nach ihren Zügen.
}

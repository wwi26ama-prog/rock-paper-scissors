# Schere, Stein, Papier

Bei Schere, Stein, Papier wählen zwei Spieler gleichzeitig einen von drei
Zügen: Stein schlägt Schere, Schere schlägt Papier und Papier schlägt Stein.

In dieser Einheit entsteht das Spiel mit eigenen Datentypen: einem Typ
für die Züge, Structs für die Spieler, einem Interface, hinter dem Mensch
und Computer gleich aussehen, und einem Struct für die Partie.
Außerdem gibt es ein Programm, das eine Partie spielt.

## Aufbau

- [`values`](values): der Typ `Value` für die drei Züge
  mit seinen Konstanten und Methoden.
- [`player`](player): das Interface `Player` und die beiden Typen,
  die es erfüllen: `Human` fragt nach einem Zug, `Bot` wählt ihn zufällig.
- [`game`](game): der Typ `Game` für eine Partie zwischen zwei Spielern
  und der Ablauf einer Runde.
- [`cmd/play`](cmd/play): das Programm, das eine Partie spielt.

## Aufgaben

Die Typen, die Funktionen `New...` und das Interface sind vorgegeben.
Für jede Methode sind Name, Parameter und eine Beschreibung im Kommentar
vorgegeben, die erwarteten Ergebnisse stehen in den Tests.
Zu schreiben ist jeweils der Rumpf der Methode.
Empfohlene Reihenfolge:

1. [`values/values.go`](values/values.go): `String` und `Beats`.
2. [`player/bot.go`](player/bot.go): `GetName`, `GetScore`,
   `IncrementScore` und `GetMove`.
3. [`player/human.go`](player/human.go): dieselben Methoden für einen
   menschlichen Spieler. Hier liest `GetMove` den Zug von der Tastatur.
4. [`game/game.go`](game/game.go): `Play` und `PrintScores`.

[`player/player.go`](player/player.go) und
[`cmd/play/main.go`](cmd/play/main.go) enthalten keine Aufgaben:
Die eine Datei definiert das Interface `Player`, die andere ist das
fertige Programm, das die Typen aus den Paketen verwendet.

Die Tests späterer Aufgaben schlagen fehl, bis die früheren gelöst sind,
z. B. geben die Tests zu `Bot` und `Game` Züge mit `String` aus.
Einzelne Tests lassen sich gezielt ausführen,
z. B. mit `go test ./values -run ExampleValue_String`.

## Hinweise

- Was an den eigenen Typen neu ist, erläutern die Kommentare im Quelltext:
  eigene Typen und `iota` sowie Methoden in `values.go`,
  Structs sowie Wert und Zeiger als Empfänger in `bot.go`,
  Interfaces in `player.go` und `game.go`.
- `Bot` wählt seine Züge zufällig. Der Test zu `GetMove` prüft deshalb nur,
  dass nach vielen Zügen jeder der drei Züge vorkommt und kein anderer.
- `GetMove` von `Human` liest von der Tastatur und hat keinen Test.
  Probieren Sie die Methode im laufenden Spiel aus oder schreiben Sie
  sich ein eigenes kleines Programm mit einer Funktion `main` dafür.
- Die Tests zu `Play` verwenden einen eigenen Spielertyp mit festen Zügen,
  `fixedPlayer` in [`game/game_test.go`](game/game_test.go). Er erfüllt
  das Interface `Player` wie `Human` und `Bot`, sodass die Tests ohne
  Tastatur und Zufall auskommen.

## Erweiterungen

- **Gesamtsieger:** Am Ende der Partie gibt das Programm aus,
  wer insgesamt gewonnen hat.
- **Weitere Bots:** Ein neuer Typ, der das Interface `Player` erfüllt,
  z. B. ein Bot, der seine Züge der Reihe nach wählt.
  `Game` kann ihn verwenden, ohne dass sich dort etwas ändert.
- **Mehr Züge:** Schere, Stein, Papier mit zwei weiteren Zügen,
  z. B. Echse und Spock. Lässt sich `Beats` dann noch berechnen?

## Ausführen

Im Verzeichnis dieser Einheit (dort, wo die Datei `go.mod` liegt):

- `go test ./...`: führt alle Tests aus.
- `go run ./cmd/play`: spielt eine Partie über zehn Runden,
  gegen den Computer oder zu zweit an derselben Tastatur.

Beim Lösen der Aufgaben helfen die Tests. Das Programm lässt sich
sinnvoll erst spielen, wenn alle Aufgaben gelöst sind.

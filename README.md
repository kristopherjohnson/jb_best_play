# Jacks-or-Better Optimal Strategy Calculator

This program is a command-line application that determines the optimal strategy for the video poker game Jacks-or-Better. Given a five-card hand, the program calculates which cards to hold to maximize the expected payout.

## Building and Running

The project is written in Go. The following commands can be used to build and run the project:

```sh
# To format the code
go fmt ./...

# To run static analysis
go vet ./...

# To run the tests
go test ./...

# To build the application
go build github.com/kristopherjohnson/jb_best_play

# To run the application
./jb_best_play
```

## Usage

Run the program and enter a five-card hand at the prompt. The cards should be separated by spaces, and each card is represented by a two-character string (rank and suit).

Example:

```
$ ./jb_best_play
2H 9D QS KD KC
Hand: 2H 9D QS KD KC; Hold: 00011
```

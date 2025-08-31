# Project Overview

This project is a Go command-line application that determines the optimal strategy for the video poker game Jacks-or-Better. Given a five-card hand, the program calculates which cards to hold to maximize the expected payout.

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

## Development Conventions

*   **Language:** Go
*   **Testing:** Unit tests are required for input/output routines and the accuracy of the results.
*   **Code Style:** Adhere to Go standards by using `go fmt` and `go vet`.
*   **Dependencies:** No external dependencies are specified. The standard library should be sufficient.

## Implementation Details

The program is implemented in several files:

*   `main.go`: Contains the main application logic, including input parsing and output formatting.
*   `hand_eval.go`: Contains the logic for evaluating a poker hand to determine its rank (e.g., Royal Flush, Straight, etc.).
*   `strategy.go`: Contains the core logic for determining the optimal strategy. It does this by calculating the expected value for each of the 32 possible "hold" combinations and selecting the one with the highest expected value.
*   `main_test.go`, `hand_eval_test.go`, `strategy_test.go`: These files contain the unit tests for the corresponding source files.

The expected value calculation is computationally intensive. For each possible hold, the program iterates through all possible combinations of replacement cards from the remaining deck, calculates the payout for each resulting hand, and then averages the payouts to determine the expected value for that hold.
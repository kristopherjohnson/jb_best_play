# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go command-line application that calculates the optimal card-holding strategy for Jacks-or-Better video poker. The program reads poker hands from stdin and outputs which cards to hold to maximize expected payout.

Key requirements from SPECIFICATION.md:
- Input: Five cards per line (e.g., "2H 9D QS KD KC")
- Output: Five-character binary string indicating which cards to hold (e.g., "00011")
- Must respond within 2 seconds on typical hardware
- Use proper Go formatting (`go fmt`) and safety checks (`go vet`)

## Development Commands

Since this is a new Go project, standard Go commands will be used:

```bash
# Initialize Go module (if not done)
go mod init github.com/kristopherjohnson/jb_best_play

# Build the application
go build -o jb_best_play

# Run tests
go test ./...

# Run specific test
go test -run TestFunctionName

# Format code
go fmt ./...

# Check for issues
go vet ./...

# Run the application
./jb_best_play
```

## Architecture Notes

The application needs to implement:

1. **Card parsing** - Convert string representations (e.g., "KD") to internal format
2. **Hand evaluation** - Determine poker hand rankings and payouts
3. **Optimal strategy calculation** - For each possible hold combination (32 total), calculate expected value considering remaining deck probabilities
4. **I/O handling** - Read from stdin, parse hands, output hold decisions

Expected payout table:
- Royal flush: 800
- Straight flush: 40  
- Four of a kind: 20
- Full house: 9
- Flush: 6
- Straight: 5
- Three of a kind: 3
- Two pair: 2
- Pair of Jacks/Queens/Kings/Aces: 1
- Other: 0

## Implementation Status

**✅ COMPLETED** - Full implementation ready for use.

### Project Structure
```
github.com/kristopherjohnson/jb_best_play/
├── main.go                    # Main CLI application
├── card/
│   ├── card.go               # Card representation and parsing
│   └── card_test.go          # Card parsing tests
├── hand/
│   ├── hand.go               # Hand evaluation logic
│   └── hand_test.go          # Hand evaluation tests
└── strategy/
    ├── strategy.go           # Expected value and optimal strategy
    └── strategy_test.go      # Strategy algorithm tests
```

### Implementation Details

**Algorithm**: Brute force expected value calculation for all 32 hold patterns (2^5):
1. For each hold pattern, determine cards to draw from remaining 47-card deck
2. Generate all possible combinations of replacement cards
3. Calculate expected payout for each outcome
4. Select hold pattern with highest expected value

**Performance**: ~1.9 seconds for worst-case hands (meets 2-second requirement)

**Key Implementation Notes**:
- Uses recursive combination generation for drawing cards
- Hand evaluation correctly handles edge cases like low ace straights (A-2-3-4-5)
- Case-insensitive card parsing (accepts both "KD" and "kd")
- Jacks-or-Better rule: only pairs of J/Q/K/A pay out (pairs of 2-10 are high card)
- All code passes `go fmt` and `go vet` standards

**Testing Coverage**:
- Card parsing with error cases
- All poker hand types including royal flush
- Strategic decisions (pair holding, flush draws, etc.)
- Specification example verification: "2H 9D QS KD KC" → "00011"
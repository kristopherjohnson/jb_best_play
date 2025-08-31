# Jacks-or-Better Optimal Play Calculator

A Go command-line application that calculates the optimal card-holding strategy for Jacks-or-Better video poker. The program reads poker hands from stdin and outputs which cards to hold to maximize expected payout.

## Usage

```bash
# Build the application
go build -o jb_best_play

# Run with input from stdin
echo "2H 9D QS KD KC" | ./jb_best_play

# Process multiple hands
echo -e "2H 9D QS KD KC\nAH KH QH JH TH\n2C 3D 5H 7S 9H" | ./jb_best_play
```

### Input Format

Each line should contain exactly 5 cards separated by spaces. Cards are specified with two characters:
- **Rank**: 2, 3, 4, 5, 6, 7, 8, 9, T (Ten), J (Jack), Q (Queen), K (King), A (Ace)
- **Suit**: C (Clubs), D (Diamonds), H (Hearts), S (Spades)

Both uppercase and lowercase letters are accepted.

### Output Format

For each hand, the program outputs:
```
Hand: 2H 9D QS KD KC; Hold: 00011
```

The hold pattern is a 5-character string where:
- `1` = Hold this card
- `0` = Discard this card

## Algorithm

The program uses brute force expected value calculation:

1. For each of the 32 possible hold patterns (2^5)
2. Calculate the expected payout by examining all possible ways to complete the hand
3. Select the hold pattern with the highest expected value

Performance meets the 2-second requirement on typical modern hardware.

## Jacks-or-Better Payouts

- Royal flush: 800
- Straight flush: 40
- Four of a kind: 20
- Full house: 9
- Flush: 6
- Straight: 5
- Three of a kind: 3
- Two pair: 2
- Pair of Jacks, Queens, Kings, or Aces: 1
- All other hands: 0

## Development

```bash
# Run tests
go test ./...

# Format code
go fmt ./...

# Check for issues
go vet ./...

# Run specific test
go test -run TestFunctionName ./...
```

## Project Structure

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

## Examples

```bash
$ echo "2H 9D QS KD KC" | ./jb_best_play
Hand: 2H 9D QS KD KC; Hold: 00011

$ echo "AH KH QH JH TH" | ./jb_best_play  
Hand: AH KH QH JH TH; Hold: 11111

$ echo "2C 3D 5H 7S 9H" | ./jb_best_play
Hand: 2C 3D 5H 7S 9H; Hold: 00000
```

## License

This project is released into the public domain under the Creative Commons Zero v1.0 Universal license.
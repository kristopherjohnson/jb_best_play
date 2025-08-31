package main

import (
	"bufio"
	"fmt"
	"github.com/kristopherjohnson/jb_best_play/card"
	"github.com/kristopherjohnson/jb_best_play/strategy"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Parse the hand
		cards, err := card.ParseHand(line)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing hand '%s': %v\n", line, err)
			continue
		}

		// Find optimal hold pattern
		optimalHold := strategy.FindOptimalHold(cards)

		// Output result in required format
		fmt.Printf("Hand: %s; Hold: %s\n", card.HandString(cards), optimalHold.String())
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}
}

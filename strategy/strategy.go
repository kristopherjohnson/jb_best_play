package strategy

import (
	"github.com/kristopherjohnson/jb_best_play/card"
	"github.com/kristopherjohnson/jb_best_play/hand"
)

// HoldPattern represents which cards to hold (true) or discard (false)
type HoldPattern [5]bool

// String returns a string representation like "00011"
func (hp HoldPattern) String() string {
	result := make([]byte, 5)
	for i, hold := range hp {
		if hold {
			result[i] = '1'
		} else {
			result[i] = '0'
		}
	}
	return string(result)
}

// CalculateExpectedValue calculates the expected payout for a given hand and hold pattern
func CalculateExpectedValue(dealtCards []card.Card, holdPattern HoldPattern) float64 {
	if len(dealtCards) != 5 {
		return 0.0
	}

	// Create the remaining deck (all cards except those dealt)
	remainingDeck := createRemainingDeck(dealtCards)

	// Identify held cards and positions to fill
	heldCards := make([]card.Card, 0, 5)
	positionsToFill := make([]int, 0, 5)

	for i, hold := range holdPattern {
		if hold {
			heldCards = append(heldCards, dealtCards[i])
		} else {
			positionsToFill = append(positionsToFill, i)
		}
	}

	numToDraw := len(positionsToFill)

	// If holding all 5 cards, just evaluate the current hand
	if numToDraw == 0 {
		handType := hand.EvaluateHand(dealtCards)
		return float64(handType.Payout())
	}

	totalValue := 0.0
	totalCombinations := 0

	// Generate all combinations of cards to draw
	generateCombinations(remainingDeck, numToDraw, []card.Card{}, func(drawnCards []card.Card) {
		// Create the final hand
		finalHand := make([]card.Card, 5)

		// Place held cards
		heldIndex := 0
		for i, hold := range holdPattern {
			if hold {
				finalHand[i] = heldCards[heldIndex]
				heldIndex++
			}
		}

		// Place drawn cards
		drawnIndex := 0
		for _, pos := range positionsToFill {
			finalHand[pos] = drawnCards[drawnIndex]
			drawnIndex++
		}

		// Evaluate the final hand and add to expected value
		handType := hand.EvaluateHand(finalHand)
		totalValue += float64(handType.Payout())
		totalCombinations++
	})

	if totalCombinations == 0 {
		return 0.0
	}

	return totalValue / float64(totalCombinations)
}

// createRemainingDeck creates a deck with all cards except those dealt
func createRemainingDeck(dealtCards []card.Card) []card.Card {
	fullDeck := card.NewDeck()

	// Create a set of dealt cards for efficient lookup
	dealtSet := make(map[card.Card]bool)
	for _, dealtCard := range dealtCards {
		dealtSet[dealtCard] = true
	}

	// Filter out dealt cards
	remainingDeck := make([]card.Card, 0, 47)
	for _, card := range fullDeck {
		if !dealtSet[card] {
			remainingDeck = append(remainingDeck, card)
		}
	}

	return remainingDeck
}

// generateCombinations generates all combinations of k cards from the deck
func generateCombinations(deck []card.Card, k int, current []card.Card, callback func([]card.Card)) {
	if k == 0 {
		// Make a copy of current to avoid issues with slice reuse
		combination := make([]card.Card, len(current))
		copy(combination, current)
		callback(combination)
		return
	}

	if len(deck) < k {
		return
	}

	// Include the first card
	generateCombinations(deck[1:], k-1, append(current, deck[0]), callback)

	// Exclude the first card
	generateCombinations(deck[1:], k, current, callback)
}

// FindOptimalHold finds the best hold pattern for the given hand
func FindOptimalHold(dealtCards []card.Card) HoldPattern {
	if len(dealtCards) != 5 {
		return HoldPattern{}
	}

	bestPattern := HoldPattern{}
	bestValue := -1.0

	// Try all 32 possible hold patterns (2^5)
	for pattern := 0; pattern < 32; pattern++ {
		holdPattern := HoldPattern{}
		for i := 0; i < 5; i++ {
			holdPattern[i] = (pattern & (1 << i)) != 0
		}

		expectedValue := CalculateExpectedValue(dealtCards, holdPattern)
		if expectedValue > bestValue {
			bestValue = expectedValue
			bestPattern = holdPattern
		}
	}

	return bestPattern
}

package main

import (
	"fmt"
)

// NewDeck creates a standard 52-card deck.
func NewDeck() Deck {
	deck := make(Deck, 52)
	i := 0
	for suit := Clubs; suit <= Spades; suit++ {
		for rank := Two; rank <= Ace; rank++ {
			deck[i] = Card{Rank: rank, Suit: suit}
			i++
		}
	}
	return deck
}

// OptimalHold determines the best set of cards to hold for a given hand.
func OptimalHold(hand Hand) string {
	deck := NewDeck()
	// Remove hand from deck
	deck = removeCards(deck, hand[:]...)

	bestHold := ""
	maxEV := -1.0

	for i := 0; i < 32; i++ {
		holdPattern := fmt.Sprintf("%05b", i)
		heldCards := []Card{}
		for j, bit := range holdPattern {
			if bit == '1' {
				heldCards = append(heldCards, hand[j])
			}
		}

		ev := calculateEV(heldCards, deck)

		if ev > maxEV {
			maxEV = ev
			bestHold = holdPattern
		}
	}

	return bestHold
}

func calculateEV(heldCards []Card, deck Deck) float64 {
	numToDraw := 5 - len(heldCards)
	if numToDraw == 0 {
		hand := Hand{}
		copy(hand[:], heldCards)
		return float64(Payouts[Evaluate(hand)])
	}

	totalPayout := 0
	combinations := getCombinations(deck, numToDraw)

	for _, combo := range combinations {
		newHand := Hand{}
		copy(newHand[:], heldCards)
		copy(newHand[len(heldCards):], combo)
		totalPayout += Payouts[Evaluate(newHand)]
	}

	return float64(totalPayout) / float64(len(combinations))
}

// getCombinations generates all combinations of k cards from a deck.
func getCombinations(deck Deck, k int) [][]Card {
	var combos [][]Card
	data := make([]Card, k)
	var helper func(int, int)
	helper = func(start, index int) {
		if index == k {
			combo := make([]Card, k)
			copy(combo, data)
			combos = append(combos, combo)
			return
		}
		for i := start; i <= len(deck)-1 && len(deck)-i >= k-index; i++ {
			data[index] = deck[i]
			helper(i+1, index+1)
		}
	}
	helper(0, 0)
	return combos
}

func removeCards(deck Deck, cards ...Card) Deck {
	var newDeck Deck
	for _, c := range deck {
		found := false
		for _, remove := range cards {
			if c == remove {
				found = true
				break
			}
		}
		if !found {
			newDeck = append(newDeck, c)
		}
	}
	return newDeck
}

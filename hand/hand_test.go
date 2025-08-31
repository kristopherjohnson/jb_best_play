package hand

import (
	"github.com/kristopherjohnson/jb_best_play/card"
	"testing"
)

func TestEvaluateHand(t *testing.T) {
	tests := []struct {
		name     string
		cards    []card.Card
		expected HandType
	}{
		{
			name: "Royal Flush",
			cards: []card.Card{
				{Rank: card.Ten, Suit: card.Hearts},
				{Rank: card.Jack, Suit: card.Hearts},
				{Rank: card.Queen, Suit: card.Hearts},
				{Rank: card.King, Suit: card.Hearts},
				{Rank: card.Ace, Suit: card.Hearts},
			},
			expected: RoyalFlush,
		},
		{
			name: "Straight Flush",
			cards: []card.Card{
				{Rank: card.Five, Suit: card.Spades},
				{Rank: card.Six, Suit: card.Spades},
				{Rank: card.Seven, Suit: card.Spades},
				{Rank: card.Eight, Suit: card.Spades},
				{Rank: card.Nine, Suit: card.Spades},
			},
			expected: StraightFlush,
		},
		{
			name: "Four of a Kind",
			cards: []card.Card{
				{Rank: card.Seven, Suit: card.Hearts},
				{Rank: card.Seven, Suit: card.Diamonds},
				{Rank: card.Seven, Suit: card.Clubs},
				{Rank: card.Seven, Suit: card.Spades},
				{Rank: card.King, Suit: card.Hearts},
			},
			expected: FourOfAKind,
		},
		{
			name: "Full House",
			cards: []card.Card{
				{Rank: card.Three, Suit: card.Hearts},
				{Rank: card.Three, Suit: card.Diamonds},
				{Rank: card.Three, Suit: card.Clubs},
				{Rank: card.Eight, Suit: card.Spades},
				{Rank: card.Eight, Suit: card.Hearts},
			},
			expected: FullHouse,
		},
		{
			name: "Flush",
			cards: []card.Card{
				{Rank: card.Two, Suit: card.Clubs},
				{Rank: card.Five, Suit: card.Clubs},
				{Rank: card.Seven, Suit: card.Clubs},
				{Rank: card.Jack, Suit: card.Clubs},
				{Rank: card.Ace, Suit: card.Clubs},
			},
			expected: Flush,
		},
		{
			name: "Straight",
			cards: []card.Card{
				{Rank: card.Four, Suit: card.Hearts},
				{Rank: card.Five, Suit: card.Diamonds},
				{Rank: card.Six, Suit: card.Clubs},
				{Rank: card.Seven, Suit: card.Spades},
				{Rank: card.Eight, Suit: card.Hearts},
			},
			expected: Straight,
		},
		{
			name: "Low Ace Straight",
			cards: []card.Card{
				{Rank: card.Two, Suit: card.Hearts},
				{Rank: card.Three, Suit: card.Diamonds},
				{Rank: card.Four, Suit: card.Clubs},
				{Rank: card.Five, Suit: card.Spades},
				{Rank: card.Ace, Suit: card.Hearts},
			},
			expected: Straight,
		},
		{
			name: "Three of a Kind",
			cards: []card.Card{
				{Rank: card.Nine, Suit: card.Hearts},
				{Rank: card.Nine, Suit: card.Diamonds},
				{Rank: card.Nine, Suit: card.Clubs},
				{Rank: card.Four, Suit: card.Spades},
				{Rank: card.Seven, Suit: card.Hearts},
			},
			expected: ThreeOfAKind,
		},
		{
			name: "Two Pair",
			cards: []card.Card{
				{Rank: card.King, Suit: card.Hearts},
				{Rank: card.King, Suit: card.Diamonds},
				{Rank: card.Four, Suit: card.Clubs},
				{Rank: card.Four, Suit: card.Spades},
				{Rank: card.Seven, Suit: card.Hearts},
			},
			expected: TwoPair,
		},
		{
			name: "Jacks or Better - Jacks",
			cards: []card.Card{
				{Rank: card.Jack, Suit: card.Hearts},
				{Rank: card.Jack, Suit: card.Diamonds},
				{Rank: card.Four, Suit: card.Clubs},
				{Rank: card.Seven, Suit: card.Spades},
				{Rank: card.Nine, Suit: card.Hearts},
			},
			expected: JacksOrBetter,
		},
		{
			name: "Jacks or Better - Queens",
			cards: []card.Card{
				{Rank: card.Queen, Suit: card.Hearts},
				{Rank: card.Queen, Suit: card.Diamonds},
				{Rank: card.Four, Suit: card.Clubs},
				{Rank: card.Seven, Suit: card.Spades},
				{Rank: card.Nine, Suit: card.Hearts},
			},
			expected: JacksOrBetter,
		},
		{
			name: "Jacks or Better - Kings",
			cards: []card.Card{
				{Rank: card.King, Suit: card.Hearts},
				{Rank: card.King, Suit: card.Diamonds},
				{Rank: card.Four, Suit: card.Clubs},
				{Rank: card.Seven, Suit: card.Spades},
				{Rank: card.Nine, Suit: card.Hearts},
			},
			expected: JacksOrBetter,
		},
		{
			name: "Jacks or Better - Aces",
			cards: []card.Card{
				{Rank: card.Ace, Suit: card.Hearts},
				{Rank: card.Ace, Suit: card.Diamonds},
				{Rank: card.Four, Suit: card.Clubs},
				{Rank: card.Seven, Suit: card.Spades},
				{Rank: card.Nine, Suit: card.Hearts},
			},
			expected: JacksOrBetter,
		},
		{
			name: "High Card - Low Pair",
			cards: []card.Card{
				{Rank: card.Ten, Suit: card.Hearts},
				{Rank: card.Ten, Suit: card.Diamonds},
				{Rank: card.Four, Suit: card.Clubs},
				{Rank: card.Seven, Suit: card.Spades},
				{Rank: card.Nine, Suit: card.Hearts},
			},
			expected: HighCard, // Pair of tens doesn't qualify for Jacks or Better
		},
		{
			name: "High Card - No Pair",
			cards: []card.Card{
				{Rank: card.Two, Suit: card.Hearts},
				{Rank: card.Five, Suit: card.Diamonds},
				{Rank: card.Seven, Suit: card.Clubs},
				{Rank: card.Nine, Suit: card.Spades},
				{Rank: card.Jack, Suit: card.Hearts},
			},
			expected: HighCard,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := EvaluateHand(test.cards)
			if result != test.expected {
				t.Errorf("EvaluateHand() = %v, expected %v", result, test.expected)
			}
		})
	}
}

func TestHandTypePayout(t *testing.T) {
	tests := []struct {
		handType HandType
		expected int
	}{
		{RoyalFlush, 800},
		{StraightFlush, 40},
		{FourOfAKind, 20},
		{FullHouse, 9},
		{Flush, 6},
		{Straight, 5},
		{ThreeOfAKind, 3},
		{TwoPair, 2},
		{JacksOrBetter, 1},
		{HighCard, 0},
	}

	for _, test := range tests {
		result := test.handType.Payout()
		if result != test.expected {
			t.Errorf("Payout() for %v = %d, expected %d", test.handType, result, test.expected)
		}
	}
}

// Additional test for the specific example from the specification
func TestSpecificationExample(t *testing.T) {
	// 2H 9D QS KD KC - should be high card (pair of kings doesn't count as jacks or better... wait)
	// Actually, pair of kings DOES count as jacks or better!
	cards := []card.Card{
		{Rank: card.Two, Suit: card.Hearts},
		{Rank: card.Nine, Suit: card.Diamonds},
		{Rank: card.Queen, Suit: card.Spades},
		{Rank: card.King, Suit: card.Diamonds},
		{Rank: card.King, Suit: card.Clubs},
	}

	result := EvaluateHand(cards)
	expected := JacksOrBetter // Pair of Kings qualifies
	if result != expected {
		t.Errorf("Specification example: EvaluateHand() = %v, expected %v", result, expected)
	}
}

package strategy

import (
	"github.com/kristopherjohnson/jb_best_play/card"
	"testing"
)

func TestHoldPatternString(t *testing.T) {
	tests := []struct {
		pattern  HoldPattern
		expected string
	}{
		{HoldPattern{false, false, false, false, false}, "00000"},
		{HoldPattern{true, true, true, true, true}, "11111"},
		{HoldPattern{false, false, false, true, true}, "00011"},
		{HoldPattern{true, false, true, false, true}, "10101"},
	}

	for _, test := range tests {
		result := test.pattern.String()
		if result != test.expected {
			t.Errorf("HoldPattern.String() = %s, expected %s", result, test.expected)
		}
	}
}

func TestCalculateExpectedValue_HoldAll(t *testing.T) {
	// Test holding all 5 cards (should just return current hand value)
	cards := []card.Card{
		{Rank: card.King, Suit: card.Hearts},
		{Rank: card.King, Suit: card.Diamonds},
		{Rank: card.Four, Suit: card.Clubs},
		{Rank: card.Seven, Suit: card.Spades},
		{Rank: card.Nine, Suit: card.Hearts},
	}

	holdAll := HoldPattern{true, true, true, true, true}
	expectedValue := CalculateExpectedValue(cards, holdAll)

	// This should be exactly 1.0 (Jacks or Better payout for pair of Kings)
	expected := 1.0
	if expectedValue != expected {
		t.Errorf("CalculateExpectedValue(hold all) = %f, expected %f", expectedValue, expected)
	}
}

func TestCalculateExpectedValue_HoldNothing(t *testing.T) {
	// Test holding no cards (should calculate expected value of random 5-card hand)
	cards := []card.Card{
		{Rank: card.Two, Suit: card.Hearts},
		{Rank: card.Four, Suit: card.Diamonds},
		{Rank: card.Six, Suit: card.Clubs},
		{Rank: card.Eight, Suit: card.Spades},
		{Rank: card.Ten, Suit: card.Hearts},
	}

	holdNone := HoldPattern{false, false, false, false, false}
	expectedValue := CalculateExpectedValue(cards, holdNone)

	// The expected value should be positive (some hands will have payouts)
	// but less than 1.0 (most random hands are high card)
	if expectedValue <= 0 || expectedValue >= 1.0 {
		t.Errorf("CalculateExpectedValue(hold none) = %f, expected between 0 and 1", expectedValue)
	}
}

func TestFindOptimalHold_PairOfKings(t *testing.T) {
	// For a pair of Kings, optimal strategy should be to hold the pair
	cards := []card.Card{
		{Rank: card.Two, Suit: card.Hearts},
		{Rank: card.Nine, Suit: card.Diamonds},
		{Rank: card.Queen, Suit: card.Spades},
		{Rank: card.King, Suit: card.Diamonds},
		{Rank: card.King, Suit: card.Clubs},
	}

	optimal := FindOptimalHold(cards)

	// Should hold positions 3 and 4 (the Kings)
	expected := HoldPattern{false, false, false, true, true}
	if optimal != expected {
		t.Errorf("FindOptimalHold(pair of Kings) = %s, expected %s", optimal.String(), expected.String())
	}
}

func TestFindOptimalHold_RoyalFlushDraw(t *testing.T) {
	// Four cards to a royal flush - should hold all four
	cards := []card.Card{
		{Rank: card.Ten, Suit: card.Hearts},
		{Rank: card.Jack, Suit: card.Hearts},
		{Rank: card.Queen, Suit: card.Hearts},
		{Rank: card.King, Suit: card.Hearts},
		{Rank: card.Two, Suit: card.Clubs},
	}

	optimal := FindOptimalHold(cards)

	// Should hold the first 4 cards (royal flush draw)
	expected := HoldPattern{true, true, true, true, false}
	if optimal != expected {
		t.Errorf("FindOptimalHold(royal flush draw) = %s, expected %s", optimal.String(), expected.String())
	}
}

func TestFindOptimalHold_CompletedHand(t *testing.T) {
	// Already have a straight - should hold all 5 cards
	cards := []card.Card{
		{Rank: card.Four, Suit: card.Hearts},
		{Rank: card.Five, Suit: card.Diamonds},
		{Rank: card.Six, Suit: card.Clubs},
		{Rank: card.Seven, Suit: card.Spades},
		{Rank: card.Eight, Suit: card.Hearts},
	}

	optimal := FindOptimalHold(cards)

	// Should hold all 5 cards
	expected := HoldPattern{true, true, true, true, true}
	if optimal != expected {
		t.Errorf("FindOptimalHold(straight) = %s, expected %s", optimal.String(), expected.String())
	}
}

// Test a simple case to verify the logic works
func TestCalculateExpectedValue_SimpleCase(t *testing.T) {
	// Hold a single Ace (high card) - expected value should be low but positive
	cards := []card.Card{
		{Rank: card.Ace, Suit: card.Hearts},
		{Rank: card.Two, Suit: card.Diamonds},
		{Rank: card.Four, Suit: card.Clubs},
		{Rank: card.Six, Suit: card.Spades},
		{Rank: card.Eight, Suit: card.Hearts},
	}

	holdAce := HoldPattern{true, false, false, false, false}
	expectedValue := CalculateExpectedValue(cards, holdAce)

	// Should be greater than 0 (some chance of making pairs, etc.)
	if expectedValue <= 0 {
		t.Errorf("CalculateExpectedValue(hold ace) = %f, expected > 0", expectedValue)
	}
}

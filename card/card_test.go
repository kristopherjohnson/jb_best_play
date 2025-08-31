package card

import (
	"reflect"
	"testing"
)

func TestParseCard(t *testing.T) {
	tests := []struct {
		input    string
		expected Card
		hasError bool
	}{
		{"KD", Card{Rank: King, Suit: Diamonds}, false},
		{"2h", Card{Rank: Two, Suit: Hearts}, false},
		{"AS", Card{Rank: Ace, Suit: Spades}, false},
		{"tc", Card{Rank: Ten, Suit: Clubs}, false},
		{"", Card{}, true},
		{"K", Card{}, true},
		{"KDD", Card{}, true},
		{"XD", Card{}, true},
		{"KX", Card{}, true},
	}

	for _, test := range tests {
		result, err := ParseCard(test.input)
		if test.hasError {
			if err == nil {
				t.Errorf("ParseCard(%s) expected error but got none", test.input)
			}
		} else {
			if err != nil {
				t.Errorf("ParseCard(%s) unexpected error: %v", test.input, err)
			} else if result != test.expected {
				t.Errorf("ParseCard(%s) = %v, expected %v", test.input, result, test.expected)
			}
		}
	}
}

func TestParseHand(t *testing.T) {
	tests := []struct {
		input    string
		expected []Card
		hasError bool
	}{
		{
			"2H 9D QS KD KC",
			[]Card{
				{Rank: Two, Suit: Hearts},
				{Rank: Nine, Suit: Diamonds},
				{Rank: Queen, Suit: Spades},
				{Rank: King, Suit: Diamonds},
				{Rank: King, Suit: Clubs},
			},
			false,
		},
		{
			"ah kd qc js th",
			[]Card{
				{Rank: Ace, Suit: Hearts},
				{Rank: King, Suit: Diamonds},
				{Rank: Queen, Suit: Clubs},
				{Rank: Jack, Suit: Spades},
				{Rank: Ten, Suit: Hearts},
			},
			false,
		},
		{"2H 9D QS KD", []Card{}, true},       // Too few cards
		{"2H 9D QS KD KC JH", []Card{}, true}, // Too many cards
		{"2H 9D QS KD XY", []Card{}, true},    // Invalid card
	}

	for _, test := range tests {
		result, err := ParseHand(test.input)
		if test.hasError {
			if err == nil {
				t.Errorf("ParseHand(%s) expected error but got none", test.input)
			}
		} else {
			if err != nil {
				t.Errorf("ParseHand(%s) unexpected error: %v", test.input, err)
			} else if !reflect.DeepEqual(result, test.expected) {
				t.Errorf("ParseHand(%s) = %v, expected %v", test.input, result, test.expected)
			}
		}
	}
}

func TestCardString(t *testing.T) {
	tests := []struct {
		card     Card
		expected string
	}{
		{Card{Rank: King, Suit: Diamonds}, "KD"},
		{Card{Rank: Two, Suit: Hearts}, "2H"},
		{Card{Rank: Ace, Suit: Spades}, "AS"},
		{Card{Rank: Ten, Suit: Clubs}, "TC"},
	}

	for _, test := range tests {
		result := test.card.String()
		if result != test.expected {
			t.Errorf("Card.String() = %s, expected %s", result, test.expected)
		}
	}
}

func TestNewDeck(t *testing.T) {
	deck := NewDeck()
	if len(deck) != 52 {
		t.Errorf("NewDeck() returned %d cards, expected 52", len(deck))
	}

	// Check that all cards are unique
	seen := make(map[Card]bool)
	for _, card := range deck {
		if seen[card] {
			t.Errorf("Duplicate card in deck: %v", card)
		}
		seen[card] = true
	}
}

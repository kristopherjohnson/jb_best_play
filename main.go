package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Suit represents the suit of a card.
type Suit int

const (
	Clubs Suit = iota
	Diamonds
	Hearts
	Spades
)

// Rank represents the rank of a card.
type Rank int

const (
	Two Rank = iota
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
	Ten
	Jack
	Queen
	King
	Ace
)

// Card represents a playing card with a rank and suit.
type Card struct {
	Rank Rank
	Suit Suit
}

// Hand represents a collection of 5 cards.
type Hand [5]Card

// Deck represents a collection of 52 cards.
type Deck []Card

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		hand, err := ParseHand(line)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error parsing hand:", err)
			continue
		}
	
hold := OptimalHold(hand)
		fmt.Printf("Hand: %s; Hold: %s\n", line, hold)
	}
}

// ParseHand parses a string representation of a hand into a Hand object.
func ParseHand(s string) (Hand, error) {
	var hand Hand
	parts := strings.Fields(s)
	if len(parts) != 5 {
		return hand, fmt.Errorf("expected 5 cards, got %d", len(parts))
	}

	for i, part := range parts {
		if len(part) != 2 {
			return hand, fmt.Errorf("invalid card format: %s", part)
		}
		part = strings.ToUpper(part)
		rank, err := parseRank(part[0])
		if err != nil {
			return hand, err
		}
		suit, err := parseSuit(part[1])
		if err != nil {
			return hand, err
		}
		hand[i] = Card{Rank: rank, Suit: suit}
	}
	return hand, nil
}

func parseRank(r byte) (Rank, error) {
	switch r {
	case '2':
		return Two, nil
	case '3':
		return Three, nil
	case '4':
		return Four, nil
	case '5':
		return Five, nil
	case '6':
		return Six, nil
	case '7':
		return Seven, nil
	case '8':
		return Eight, nil
	case '9':
		return Nine, nil
	case 'T':
		return Ten, nil
	case 'J':
		return Jack, nil
	case 'Q':
		return Queen, nil
	case 'K':
		return King, nil
	case 'A':
		return Ace, nil
	default:
		return 0, fmt.Errorf("invalid rank: %c", r)
	}
}

func parseSuit(s byte) (Suit, error) {
	switch s {
	case 'C':
		return Clubs, nil
	case 'D':
		return Diamonds, nil
	case 'H':
		return Hearts, nil
	case 'S':
		return Spades, nil
	default:
		return 0, fmt.Errorf("invalid suit: %c", s)
	}
}

package card

import (
	"fmt"
	"strings"
)

// Suit represents a card suit
type Suit int

const (
	Clubs Suit = iota
	Diamonds
	Hearts
	Spades
)

// Rank represents a card rank
type Rank int

const (
	Two Rank = iota + 2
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

// Card represents a playing card
type Card struct {
	Rank Rank
	Suit Suit
}

// String returns the string representation of a card (e.g., "KD")
func (c Card) String() string {
	rankChar := map[Rank]string{
		Two: "2", Three: "3", Four: "4", Five: "5", Six: "6",
		Seven: "7", Eight: "8", Nine: "9", Ten: "T",
		Jack: "J", Queen: "Q", King: "K", Ace: "A",
	}[c.Rank]

	suitChar := map[Suit]string{
		Clubs: "C", Diamonds: "D", Hearts: "H", Spades: "S",
	}[c.Suit]

	return rankChar + suitChar
}

// ParseCard parses a card string like "KD" or "2h" into a Card
func ParseCard(s string) (Card, error) {
	if len(s) != 2 {
		return Card{}, fmt.Errorf("invalid card string: %s", s)
	}

	s = strings.ToUpper(s)
	rankChar, suitChar := s[0], s[1]

	// Parse rank
	var rank Rank
	switch rankChar {
	case '2':
		rank = Two
	case '3':
		rank = Three
	case '4':
		rank = Four
	case '5':
		rank = Five
	case '6':
		rank = Six
	case '7':
		rank = Seven
	case '8':
		rank = Eight
	case '9':
		rank = Nine
	case 'T':
		rank = Ten
	case 'J':
		rank = Jack
	case 'Q':
		rank = Queen
	case 'K':
		rank = King
	case 'A':
		rank = Ace
	default:
		return Card{}, fmt.Errorf("invalid rank: %c", rankChar)
	}

	// Parse suit
	var suit Suit
	switch suitChar {
	case 'C':
		suit = Clubs
	case 'D':
		suit = Diamonds
	case 'H':
		suit = Hearts
	case 'S':
		suit = Spades
	default:
		return Card{}, fmt.Errorf("invalid suit: %c", suitChar)
	}

	return Card{Rank: rank, Suit: suit}, nil
}

// ParseHand parses a hand string like "2H 9D QS KD KC" into a slice of Cards
func ParseHand(s string) ([]Card, error) {
	cardStrings := strings.Fields(s)
	if len(cardStrings) != 5 {
		return nil, fmt.Errorf("hand must contain exactly 5 cards, got %d", len(cardStrings))
	}

	cards := make([]Card, 5)
	for i, cardStr := range cardStrings {
		card, err := ParseCard(cardStr)
		if err != nil {
			return nil, fmt.Errorf("error parsing card %d: %v", i+1, err)
		}
		cards[i] = card
	}

	return cards, nil
}

// NewDeck creates a complete deck of 52 cards
func NewDeck() []Card {
	deck := make([]Card, 0, 52)
	for suit := Clubs; suit <= Spades; suit++ {
		for rank := Two; rank <= Ace; rank++ {
			deck = append(deck, Card{Rank: rank, Suit: suit})
		}
	}
	return deck
}

// HandString formats a hand for display
func HandString(cards []Card) string {
	strs := make([]string, len(cards))
	for i, card := range cards {
		strs[i] = card.String()
	}
	return strings.Join(strs, " ")
}

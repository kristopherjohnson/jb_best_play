package hand

import (
	"github.com/kristopherjohnson/jb_best_play/card"
	"sort"
)

// HandType represents the type of poker hand
type HandType int

const (
	HighCard HandType = iota
	JacksOrBetter
	TwoPair
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
	RoyalFlush
)

// Payout returns the payout for each hand type in Jacks or Better
func (ht HandType) Payout() int {
	payouts := map[HandType]int{
		HighCard:      0,
		JacksOrBetter: 1,
		TwoPair:       2,
		ThreeOfAKind:  3,
		Straight:      5,
		Flush:         6,
		FullHouse:     9,
		FourOfAKind:   20,
		StraightFlush: 40,
		RoyalFlush:    800,
	}
	return payouts[ht]
}

// EvaluateHand determines the best hand type for the given cards
func EvaluateHand(cards []card.Card) HandType {
	if len(cards) != 5 {
		return HighCard
	}

	// Sort cards by rank for easier analysis
	sortedCards := make([]card.Card, len(cards))
	copy(sortedCards, cards)
	sort.Slice(sortedCards, func(i, j int) bool {
		return sortedCards[i].Rank < sortedCards[j].Rank
	})

	isFlush := checkFlush(sortedCards)
	isStraight := checkStraight(sortedCards)
	isRoyal := checkRoyal(sortedCards)

	// Check for royal flush (A-K-Q-J-10 all same suit)
	if isFlush && isRoyal {
		return RoyalFlush
	}

	// Check for straight flush
	if isFlush && isStraight {
		return StraightFlush
	}

	// Count rank occurrences
	rankCounts := make(map[card.Rank]int)
	for _, c := range sortedCards {
		rankCounts[c.Rank]++
	}

	counts := make([]int, 0, len(rankCounts))
	for _, count := range rankCounts {
		counts = append(counts, count)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(counts)))

	// Check for four of a kind
	if len(counts) == 2 && counts[0] == 4 {
		return FourOfAKind
	}

	// Check for full house
	if len(counts) == 2 && counts[0] == 3 && counts[1] == 2 {
		return FullHouse
	}

	// Check for flush
	if isFlush {
		return Flush
	}

	// Check for straight
	if isStraight {
		return Straight
	}

	// Check for three of a kind
	if len(counts) == 3 && counts[0] == 3 {
		return ThreeOfAKind
	}

	// Check for two pair
	if len(counts) == 3 && counts[0] == 2 && counts[1] == 2 {
		return TwoPair
	}

	// Check for jacks or better pair
	if len(counts) == 4 && counts[0] == 2 {
		// Find the paired rank
		for rank, count := range rankCounts {
			if count == 2 {
				// Jacks or better (Jack=11, Queen=12, King=13, Ace=14)
				if rank >= card.Jack {
					return JacksOrBetter
				}
				break
			}
		}
	}

	return HighCard
}

// checkFlush returns true if all cards are the same suit
func checkFlush(cards []card.Card) bool {
	if len(cards) == 0 {
		return false
	}
	suit := cards[0].Suit
	for _, c := range cards[1:] {
		if c.Suit != suit {
			return false
		}
	}
	return true
}

// checkStraight returns true if cards form a straight
func checkStraight(cards []card.Card) bool {
	if len(cards) != 5 {
		return false
	}

	// Check for A-2-3-4-5 (low ace straight)
	if cards[0].Rank == card.Two && cards[1].Rank == card.Three &&
		cards[2].Rank == card.Four && cards[3].Rank == card.Five &&
		cards[4].Rank == card.Ace {
		return true
	}

	// Check for normal consecutive straight
	for i := 1; i < len(cards); i++ {
		if cards[i].Rank != cards[i-1].Rank+1 {
			return false
		}
	}
	return true
}

// checkRoyal returns true if cards are 10-J-Q-K-A (royal flush ranks)
func checkRoyal(cards []card.Card) bool {
	if len(cards) != 5 {
		return false
	}
	return cards[0].Rank == card.Ten && cards[1].Rank == card.Jack &&
		cards[2].Rank == card.Queen && cards[3].Rank == card.King &&
		cards[4].Rank == card.Ace
}

package main

import (
	"sort"
)

// HandRank represents the rank of a poker hand.

type HandRank int

const (
	HighCard HandRank = iota
	Pair
	TwoPair
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
	RoyalFlush
)

// Payouts maps hand ranks to their payout values.
var Payouts = map[HandRank]int{
	RoyalFlush:    800,
	StraightFlush: 40,
	FourOfAKind:   20,
	FullHouse:     9,
	Flush:         6,
	Straight:      5,
	ThreeOfAKind:  3,
	TwoPair:       2,
	Pair:          1, // Jacks or Better
	HighCard:      0,
}

// byRank implements sort.Interface for []Card based on the Rank field.
type byRank []Card

func (a byRank) Len() int           { return len(a) }
func (a byRank) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a byRank) Less(i, j int) bool { return a[i].Rank < a[j].Rank }

// Evaluate determines the rank of a given hand.
func Evaluate(hand Hand) HandRank {
	sortedHand := make([]Card, len(hand))
	copy(sortedHand, hand[:])
	sort.Sort(byRank(sortedHand))

	isFlush := isFlush(sortedHand)
	isStraight := isStraight(sortedHand)

	if isStraight && isFlush && sortedHand[4].Rank == Ace {
		return RoyalFlush
	}
	if isStraight && isFlush {
		return StraightFlush
	}

	rankCounts := getRankCounts(sortedHand)

	if isFourOfAKind(rankCounts) {
		return FourOfAKind
	}
	if isFullHouse(rankCounts) {
		return FullHouse
	}
	if isFlush {
		return Flush
	}
	if isStraight {
		return Straight
	}
	if isThreeOfAKind(rankCounts) {
		return ThreeOfAKind
	}
	if isTwoPair(rankCounts) {
		return TwoPair
	}
	if isPair(rankCounts) {
		// Check for Jacks or Better
		for rank, count := range rankCounts {
			if count == 2 && rank >= Jack {
				return Pair
			}
		}
	}

	return HighCard
}

func isFlush(hand []Card) bool {
	suit := hand[0].Suit
	for _, c := range hand {
		if c.Suit != suit {
			return false
		}
	}
	return true
}

func isStraight(hand []Card) bool {
	// Ace-low straight
	if hand[0].Rank == Two && hand[1].Rank == Three && hand[2].Rank == Four && hand[3].Rank == Five && hand[4].Rank == Ace {
		return true
	}

	for i := 0; i < len(hand)-1; i++ {
		if hand[i+1].Rank-hand[i].Rank != 1 {
			return false
		}
	}
	return true
}

func getRankCounts(hand []Card) map[Rank]int {
	counts := make(map[Rank]int)
	for _, c := range hand {
		counts[c.Rank]++
	}
	return counts
}

func isFourOfAKind(counts map[Rank]int) bool {
	for _, count := range counts {
		if count == 4 {
			return true
		}
	}
	return false
}

func isFullHouse(counts map[Rank]int) bool {
	hasThree := false
	hasTwo := false
	for _, count := range counts {
		if count == 3 {
			hasThree = true
		}
		if count == 2 {
			hasTwo = true
		}
	}
	return hasThree && hasTwo
}

func isThreeOfAKind(counts map[Rank]int) bool {
	for _, count := range counts {
		if count == 3 {
			return true
		}
	}
	return false
}

func isTwoPair(counts map[Rank]int) bool {
	pairs := 0
	for _, count := range counts {
		if count == 2 {
			pairs++
		}
	}
	return pairs == 2
}

func isPair(counts map[Rank]int) bool {
	for _, count := range counts {
		if count == 2 {
			return true
		}
	}
	return false
}

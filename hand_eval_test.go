package main

import (
	"testing"
)

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name string
		hand Hand
		want HandRank
	}{
		{
			name: "Royal Flush",
			hand: Hand{
				{Rank: Ten, Suit: Hearts},
				{Rank: Jack, Suit: Hearts},
				{Rank: Queen, Suit: Hearts},
				{Rank: King, Suit: Hearts},
				{Rank: Ace, Suit: Hearts},
			},
			want: RoyalFlush,
		},
		{
			name: "Straight Flush",
			hand: Hand{
				{Rank: Nine, Suit: Hearts},
				{Rank: Ten, Suit: Hearts},
				{Rank: Jack, Suit: Hearts},
				{Rank: Queen, Suit: Hearts},
				{Rank: King, Suit: Hearts},
			},
			want: StraightFlush,
		},
		{
			name: "Four of a Kind",
			hand: Hand{
				{Rank: Ace, Suit: Hearts},
				{Rank: Ace, Suit: Diamonds},
				{Rank: Ace, Suit: Spades},
				{Rank: Ace, Suit: Clubs},
				{Rank: King, Suit: Hearts},
			},
			want: FourOfAKind,
		},
		{
			name: "Full House",
			hand: Hand{
				{Rank: Ace, Suit: Hearts},
				{Rank: Ace, Suit: Diamonds},
				{Rank: Ace, Suit: Spades},
				{Rank: King, Suit: Clubs},
				{Rank: King, Suit: Hearts},
			},
			want: FullHouse,
		},
		{
			name: "Flush",
			hand: Hand{
				{Rank: Two, Suit: Hearts},
				{Rank: Four, Suit: Hearts},
				{Rank: Six, Suit: Hearts},
				{Rank: Eight, Suit: Hearts},
				{Rank: Ten, Suit: Hearts},
			},
			want: Flush,
		},
		{
			name: "Straight",
			hand: Hand{
				{Rank: Two, Suit: Hearts},
				{Rank: Three, Suit: Diamonds},
				{Rank: Four, Suit: Spades},
				{Rank: Five, Suit: Clubs},
				{Rank: Six, Suit: Hearts},
			},
			want: Straight,
		},
		{
			name: "Three of a Kind",
			hand: Hand{
				{Rank: Ace, Suit: Hearts},
				{Rank: Ace, Suit: Diamonds},
				{Rank: Ace, Suit: Spades},
				{Rank: King, Suit: Clubs},
				{Rank: Queen, Suit: Hearts},
			},
			want: ThreeOfAKind,
		},
		{
			name: "Two Pair",
			hand: Hand{
				{Rank: Ace, Suit: Hearts},
				{Rank: Ace, Suit: Diamonds},
				{Rank: King, Suit: Spades},
				{Rank: King, Suit: Clubs},
				{Rank: Queen, Suit: Hearts},
			},
			want: TwoPair,
		},
		{
			name: "Pair (Jacks or Better)",
			hand: Hand{
				{Rank: Jack, Suit: Hearts},
				{Rank: Jack, Suit: Diamonds},
				{Rank: King, Suit: Spades},
				{Rank: Queen, Suit: Clubs},
				{Rank: Two, Suit: Hearts},
			},
			want: Pair,
		},
		{
			name: "Pair (not Jacks or Better)",
			hand: Hand{
				{Rank: Ten, Suit: Hearts},
				{Rank: Ten, Suit: Diamonds},
				{Rank: King, Suit: Spades},
				{Rank: Queen, Suit: Clubs},
				{Rank: Two, Suit: Hearts},
			},
			want: HighCard,
		},
		{
			name: "High Card",
			hand: Hand{
				{Rank: Two, Suit: Hearts},
				{Rank: Four, Suit: Diamonds},
				{Rank: Six, Suit: Spades},
				{Rank: Eight, Suit: Clubs},
				{Rank: Ten, Suit: Hearts},
			},
			want: HighCard,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Evaluate(tt.hand); got != tt.want {
				t.Errorf("Evaluate() = %v, want %v", got, tt.want)
			}
		})
	}
}

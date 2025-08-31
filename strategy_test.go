package main

import (
	"testing"
)

func TestOptimalHold(t *testing.T) {
	tests := []struct {
		name string
		hand Hand
		want string
	}{
		{
			name: "Pair of Kings",
			hand: Hand{
				{Rank: Two, Suit: Hearts},
				{Rank: Nine, Suit: Diamonds},
				{Rank: Queen, Suit: Spades},
				{Rank: King, Suit: Diamonds},
				{Rank: King, Suit: Clubs},
			},
			want: "00011",
		},
		{
			name: "Royal Flush",
			hand: Hand{
				{Rank: Ten, Suit: Hearts},
				{Rank: Jack, Suit: Hearts},
				{Rank: Queen, Suit: Hearts},
				{Rank: King, Suit: Hearts},
				{Rank: Ace, Suit: Hearts},
			},
			want: "11111",
		},
		{
			name: "High Card",
			hand: Hand{
				{Rank: Two, Suit: Hearts},
				{Rank: Three, Suit: Diamonds},
				{Rank: Four, Suit: Spades},
				{Rank: Five, Suit: Clubs},
				{Rank: Seven, Suit: Hearts},
			},
			want: "11110",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := OptimalHold(tt.hand); got != tt.want {
				t.Errorf("OptimalHold() = %v, want %v", got, tt.want)
			}
		})
	}
}

package main

import (
	"testing"
)

func TestParseHand(t *testing.T) {
	tests := []struct {
		input string
		want  Hand
		err   bool
	}{
		{
			input: "2H 9D QS KD KC",
			want: Hand{
				{Rank: Two, Suit: Hearts},
				{Rank: Nine, Suit: Diamonds},
				{Rank: Queen, Suit: Spades},
				{Rank: King, Suit: Diamonds},
				{Rank: King, Suit: Clubs},
			},
			err: false,
		},
		{
			input: "th jh qh kh ah",
			want: Hand{
				{Rank: Ten, Suit: Hearts},
				{Rank: Jack, Suit: Hearts},
				{Rank: Queen, Suit: Hearts},
				{Rank: King, Suit: Hearts},
				{Rank: Ace, Suit: Hearts},
			},
			err: false,
		},
		{
			input: "2c 3c 4c 5c 6c",
			want: Hand{
				{Rank: Two, Suit: Clubs},
				{Rank: Three, Suit: Clubs},
				{Rank: Four, Suit: Clubs},
				{Rank: Five, Suit: Clubs},
				{Rank: Six, Suit: Clubs},
			},
			err: false,
		},
		{
			input: "AS 2S 3S 4S 5S",
			want: Hand{
				{Rank: Ace, Suit: Spades},
				{Rank: Two, Suit: Spades},
				{Rank: Three, Suit: Spades},
				{Rank: Four, Suit: Spades},
				{Rank: Five, Suit: Spades},
			},
			err: false,
		},
		{
			input: "invalid hand",
			want:  Hand{},
			err:   true,
		},
		{
			input: "2H 9D QS KD XX",
			want:  Hand{},
			err:   true,
		},
		{
			input: "2H 9D QS KD K",
			want:  Hand{},
			err:   true,
		},
	}

	for _, tc := range tests {
		got, err := ParseHand(tc.input)
		if (err != nil) != tc.err {
			t.Errorf("ParseHand(%q): error = %v, wantErr %v", tc.input, err, tc.err)
			continue
		}
		if !tc.err && got != tc.want {
			t.Errorf("ParseHand(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
}

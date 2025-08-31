// Unit tests for parsing, evaluation, and best-hold correctness

package main

import (
	"testing"
)

func TestParseHand(t *testing.T) {
	h, err := parseHand("2H 9D QS KD KC")
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if len(h) != 5 {
		t.Fatalf("expected 5 cards, got %d", len(h))
	}
	if h[2].Rank != 12 || h[2].Suit != 'S' {
		t.Fatalf("expected QS at position 3, got %v", h[2])
	}
}

func TestEvaluateHands(t *testing.T) {
	// Royal flush
	h, _ := parseHand("TH JH QH KH AH")
	p := evaluateHand(h)
	if p != 800 {
		t.Fatalf("royal flush payout expected 800, got %d", p)
	}
	// Four of a kind
	h, _ = parseHand("9D 9H 9S 9C AH")
	p = evaluateHand(h)
	if p != 20 {
		t.Fatalf("four of a kind expected 20, got %d", p)
	}
	// Pair of tens -> not paid (only jacks or better)
	h, _ = parseHand("TD TS AH 2C 3D")
	p = evaluateHand(h)
	if p != 0 {
		t.Fatalf("pair of tens expected 0, got %d", p)
	}
}

func TestBestHoldExample(t *testing.T) {
	h, _ := parseHand("2H 9D QS KD KC")
	mask := bestHoldMask(h)
	if mask != "00011" {
		t.Fatalf("expected mask 00011, got %s", mask)
	}
}

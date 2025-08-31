// Jacks-or-Better optimal hold solver
// Usage: build and run. Reads lines like `2H 9D QS KD KC` from stdin and prints
// `Hand: 2H 9D QS KD KC; Hold: 00011` indicating which cards to hold.

package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode"
)

// Card representation
type Card struct {
	Rank int    // 2..14 (Ace=14)
	Suit rune   // 'C','D','H','S'
	Text string // original two-char representation
}

var rankMap = map[rune]int{
	'2': 2, '3': 3, '4': 4, '5': 5, '6': 6, '7': 7,
	'8': 8, '9': 9, 'T': 10, 'J': 11, 'Q': 12, 'K': 13, 'A': 14,
}

// Payout table per final hand (per SPECIFICATION.md). Values are integers.
var payoutTable = map[string]int{
	"royal_flush":    800,
	"straight_flush": 40,
	"four_kind":      20,
	"full_house":     9,
	"flush":          6,
	"straight":       5,
	"three_kind":     3,
	"two_pair":       2,
	"jacks_pair":     1,
	"other":          0,
}

func parseCard(tok string) (Card, error) {
	if len(tok) < 2 {
		return Card{}, fmt.Errorf("bad card: %q", tok)
	}
	r := []rune(tok)
	rankChar := unicode.ToUpper(r[0])
	suitChar := unicode.ToUpper(r[1])
	rank, ok := rankMap[rankChar]
	if !ok {
		return Card{}, fmt.Errorf("invalid rank: %c", rankChar)
	}
	if suitChar != 'C' && suitChar != 'D' && suitChar != 'H' && suitChar != 'S' {
		return Card{}, fmt.Errorf("invalid suit: %c", suitChar)
	}
	return Card{Rank: rank, Suit: suitChar, Text: strings.ToUpper(tok)}, nil
}

func parseHand(line string) ([]Card, error) {
	parts := strings.Fields(line)
	if len(parts) != 5 {
		return nil, fmt.Errorf("expected 5 cards, got %d", len(parts))
	}
	hand := make([]Card, 5)
	seen := map[string]bool{}
	for i, p := range parts {
		c, err := parseCard(p)
		if err != nil {
			return nil, err
		}
		if seen[c.Text] {
			return nil, fmt.Errorf("duplicate card: %s", c.Text)
		}
		seen[c.Text] = true
		hand[i] = c
	}
	return hand, nil
}

func buildFullDeck(exclude []Card) []Card {
	deck := make([]Card, 0, 52-len(exclude))
	ex := map[string]bool{}
	for _, c := range exclude {
		ex[c.Text] = true
	}
	for rRune, rVal := range rankMap {
		for _, s := range []rune{'C', 'D', 'H', 'S'} {
			text := string([]rune{unicode.ToUpper(rRune), s})
			if ex[text] {
				continue
			}
			deck = append(deck, Card{Rank: rVal, Suit: s, Text: text})
		}
	}
	return deck
}

// Evaluate a 5-card hand and return payout
func evaluateHand(cards []Card) int {
	// Collect ranks and suits
	ranks := make([]int, 5)
	suits := make([]rune, 5)
	for i, c := range cards {
		ranks[i] = c.Rank
		suits[i] = c.Suit
	}
	sort.Ints(ranks)
	// Count occurrences
	count := map[int]int{}
	for _, r := range ranks {
		count[r]++
	}
	counts := []int{}
	for _, v := range count {
		counts = append(counts, v)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(counts)))
	isFlush := true
	for i := 1; i < 5; i++ {
		if suits[i] != suits[0] {
			isFlush = false
			break
		}
	}
	// Check straight (including wheel A-2-3-4-5)
	isStraight := false
	// normal straight
	if ranks[4]-ranks[0] == 4 && len(counts) == 5 {
		isStraight = true
	} else {
		// wheel: A-2-3-4-5
		if ranks[0] == 2 && ranks[1] == 3 && ranks[2] == 4 && ranks[3] == 5 && ranks[4] == 14 {
			isStraight = true
		}
	}
	if isStraight && isFlush {
		// royal if high card Ace
		if ranks[4] == 14 && ranks[0] == 10 {
			return payoutTable["royal_flush"]
		}
		return payoutTable["straight_flush"]
	}
	// Four of a kind
	if counts[0] == 4 {
		return payoutTable["four_kind"]
	}
	// Full house
	if counts[0] == 3 && counts[1] == 2 {
		return payoutTable["full_house"]
	}
	if isFlush {
		return payoutTable["flush"]
	}
	if isStraight {
		return payoutTable["straight"]
	}
	if counts[0] == 3 {
		return payoutTable["three_kind"]
	}
	if counts[0] == 2 && counts[1] == 2 {
		return payoutTable["two_pair"]
	}
	if counts[0] == 2 {
		// find the pair's rank
		pairRank := 0
		for r, c := range count {
			if c == 2 {
				pairRank = r
				break
			}
		}
		if pairRank >= 11 || pairRank == 14 { // J Q K A: ranks 11..14
			return payoutTable["jacks_pair"]
		}
	}
	return payoutTable["other"]
}

// Generate combinations of indices [start..n) choose k, call fn with each combination as slice of ints
func combinations(n, k int, start int, cur []int, fn func([]int)) {
	if k == 0 {
		out := make([]int, len(cur))
		copy(out, cur)
		fn(out)
		return
	}
	for i := start; i <= n-k; i++ {
		combinations(n, k-1, i+1, append(cur, i), fn)
	}
}

// Compute expected payout for a given hold mask (len 5 bools), by enumerating all draws
func expectedPayoutForHold(hand []Card, holdMask [5]bool) float64 {
	// Build held cards and deck of remaining
	held := make([]Card, 0, 5)
	for i := 0; i < 5; i++ {
		if holdMask[i] {
			held = append(held, hand[i])
		}
	}
	toDraw := 5 - len(held)
	deck := buildFullDeck(hand)
	n := len(deck) // 47
	if toDraw == 0 {
		return float64(evaluateHand(hand))
	}
	total := 0.0
	countComb := 0
	// iterate combinations of deck indices choose toDraw
	combinations(n, toDraw, 0, nil, func(idxs []int) {
		// build new hand
		cards := make([]Card, 0, 5)
		cards = append(cards, held...)
		for _, idx := range idxs {
			cards = append(cards, deck[idx])
		}
		p := evaluateHand(cards)
		total += float64(p)
		countComb++
	})
	if countComb == 0 {
		return 0.0
	}
	return total / float64(countComb)
}

// Convert mask int (0..31) to [5]bool where bit 0 corresponds to first card
func maskFromInt(m int) [5]bool {
	var res [5]bool
	for i := 0; i < 5; i++ {
		if (m>>i)&1 == 1 {
			res[i] = true
		}
	}
	return res
}

func maskToString(m [5]bool) string {
	b := make([]byte, 5)
	for i := 0; i < 5; i++ {
		if m[i] {
			b[i] = '1'
		} else {
			b[i] = '0'
		}
	}
	return string(b)
}

// Determine best hold mask for given hand
func bestHoldMask(hand []Card) string {
	bestMask := 0
	bestEV := -1.0
	for m := 0; m < 32; m++ {
		mask := maskFromInt(m)
		ev := expectedPayoutForHold(hand, mask)
		if ev > bestEV {
			bestEV = ev
			bestMask = m
		}
	}
	return maskToString(maskFromInt(bestMask))
}

func formatHandText(hand []Card) string {
	parts := make([]string, 5)
	for i, c := range hand {
		parts[i] = c.Text
	}
	return strings.Join(parts, " ")
}

func main() {
	in := bufio.NewScanner(os.Stdin)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for in.Scan() {
		line := strings.TrimSpace(in.Text())
		if line == "" {
			continue
		}
		hand, err := parseHand(line)
		if err != nil {
			fmt.Fprintf(w, "error parsing line: %v\n", err)
			continue
		}
		mask := bestHoldMask(hand)
		fmt.Fprintf(w, "Hand: %s; Hold: %s\n", formatHandText(hand), mask)
	}
	if err := in.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "read error: %v\n", err)
	}
}

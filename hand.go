package main

import (
	"fmt"
	"sort"
	"strings"
)

type HandVal int

const (
	HighCard HandVal = iota
	OnePair
	TwoPair
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
	RoyalFlush
)

func (hv HandVal) String() string {
	names := []string{
		"High Card", "One Pair", "Two Pairs", "Three of a Kind",
		"Straight", "Flush", "Full House", "Four of a Kind",
		"Straight Flush", "Royal Flush",
	}
	if hv < HighCard || hv > RoyalFlush {
		return "Unknown"
	}
	return names[hv]
}

type Hand struct {
	Cards []Card
}

// NewHand creates a hand from a slice of cards
func NewHand(cards []Card) *Hand {
	h := &Hand{Cards: make([]Card, len(cards))}
	copy(h.Cards, cards)
	h.Sort()
	return h
}

// ParseHand creates a hand from a string
func ParseHand(s string) (*Hand, error) {
	parts := strings.Fields(s)
	var cards []Card
	for _, p := range parts {
		c, err := ParseCard(p)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return NewHand(cards), nil
}

func (h *Hand) String() string {
	var parts []string
	for _, c := range h.Cards {
		parts = append(parts, c.String())
	}
	return strings.Join(parts, " ")
}

// Sort sorts the cards in the hand by rank descending
func (h *Hand) Sort() {
	sort.Slice(h.Cards, func(i, j int) bool {
		if h.Cards[i].Rank == h.Cards[j].Rank {
			return h.Cards[i].Suit > h.Cards[j].Suit // Secondary sort by suit just for stability/cleanliness
		}
		return h.Cards[i].Rank > h.Cards[j].Rank
	})
}

// EvaluationResult contains the type of hand and kickers for comparison
type EvaluationResult struct {
	Value   HandVal
	Kickers []Rank
}

func (h *Hand) Evaluate() EvaluationResult {
	// Ensure sorted
	h.Sort()
	cards := h.Cards

	isFlush := h.isFlush()
	isStraight, straightHigh := h.isStraight()

	if isFlush && isStraight {
		if straightHigh == RankAce {
			return EvaluationResult{Value: RoyalFlush}
		}
		return EvaluationResult{Value: StraightFlush, Kickers: []Rank{straightHigh}}
	}

	rankCounts := make(map[Rank]int)
	for _, c := range cards {
		rankCounts[c.Rank]++
	}

	// Invert map to find ranks by count
	counts := make(map[int][]Rank)
	for r, c := range rankCounts {
		counts[c] = append(counts[c], r)
	}
	// Sort ranks within counts descending
	for _, ranks := range counts {
		sort.Slice(ranks, func(i, j int) bool { return ranks[i] > ranks[j] })
	}

	// Four of a Kind
	if len(counts[4]) > 0 {
		return EvaluationResult{
			Value:   FourOfAKind,
			Kickers: []Rank{counts[4][0], counts[1][0]},
		}
	}

	// Full House
	if len(counts[3]) > 0 && len(counts[2]) > 0 {
		return EvaluationResult{
			Value:   FullHouse,
			Kickers: []Rank{counts[3][0], counts[2][0]},
		}
	}

	// Flush
	if isFlush {
		var kickers []Rank
		for _, c := range cards {
			kickers = append(kickers, c.Rank)
		}
		return EvaluationResult{Value: Flush, Kickers: kickers}
	}

	// Straight
	if isStraight {
		return EvaluationResult{Value: Straight, Kickers: []Rank{straightHigh}}
	}

	// Three of a Kind
	if len(counts[3]) > 0 {
		return EvaluationResult{
			Value:   ThreeOfAKind,
			Kickers: []Rank{counts[3][0], counts[1][0], counts[1][1]},
		}
	}

	// Two Pair
	if len(counts[2]) >= 2 {
		return EvaluationResult{
			Value:   TwoPair,
			Kickers: []Rank{counts[2][0], counts[2][1], counts[1][0]},
		}
	}

	// One Pair
	if len(counts[2]) == 1 {
		return EvaluationResult{
			Value:   OnePair,
			Kickers: []Rank{counts[2][0], counts[1][0], counts[1][1], counts[1][2]},
		}
	}

	// High Card
	var kickers []Rank
	for _, c := range cards {
		kickers = append(kickers, c.Rank)
	}
	return EvaluationResult{Value: HighCard, Kickers: kickers}
}

func (h *Hand) isFlush() bool {
	if len(h.Cards) < 5 {
		return false
	}
	suit := h.Cards[0].Suit
	for _, c := range h.Cards[1:] {
		if c.Suit != suit {
			return false
		}
	}
	return true
}

func (h *Hand) isStraight() (bool, Rank) {
	if len(h.Cards) < 5 {
		return false, 0
	}
	// Check standard straight
	isStandard := true
	for i := 0; i < 4; i++ {
		if h.Cards[i].Rank != h.Cards[i+1].Rank+1 {
			isStandard = false
			break
		}
	}
	if isStandard {
		return true, h.Cards[0].Rank
	}

	// Check Ace-low straight (A, 5, 4, 3, 2)
	// Sorted: A, 5, 4, 3, 2
	if h.Cards[0].Rank == RankAce &&
		h.Cards[1].Rank == RankFive &&
		h.Cards[2].Rank == RankFour &&
		h.Cards[3].Rank == RankThree &&
		h.Cards[4].Rank == RankTwo {
		return true, RankFive // High card of the straight logic is 5
	}

	return false, 0
}

// Compare compares this hand with another.
// Returns 1 if this hand wins, -1 if other hand wins, 0 if tie.
func (h *Hand) Compare(other *Hand) int {
	res1 := h.Evaluate()
	res2 := other.Evaluate()

	if res1.Value > res2.Value {
		return 1
	}
	if res1.Value < res2.Value {
		return -1
	}

	// Compare kickers
	for i := 0; i < len(res1.Kickers) && i < len(res2.Kickers); i++ {
		if res1.Kickers[i] > res2.Kickers[i] {
			return 1
		}
		if res1.Kickers[i] < res2.Kickers[i] {
			return -1
		}
	}
	return 0
}

// BestHand returns the best 5-card hand from a set of 7 cards (hole + community)
func BestHand(hole, community *Hand) (*Hand, error) {
	if len(hole.Cards) != 2 || len(community.Cards) != 5 {
		return nil, fmt.Errorf("need 2 hole cards and 5 community cards, got %d and %d", len(hole.Cards), len(community.Cards))
	}

	allCards := append([]Card{}, hole.Cards...)
	allCards = append(allCards, community.Cards...)

	var bestHand *Hand
	var bestRes EvaluationResult

	// Generate combinations of 5 from 7

	// Helper to get hand from indices
	getHand := func(idxs []int) *Hand {
		var cards []Card
		for _, i := range idxs {
			cards = append(cards, allCards[i])
		}
		return NewHand(cards)
	}

	// Iterate combinations
	// Simple nested loops or combinatorics algo. 7 choose 5 is small.
	// Using the "bitmask" or "lexicographical" generation might be overkill or verbose.
	// 5 for loops? No.
	// Let's use a simple recursive function or hardcoded loops?
	// 21 combinations.
	// Let's use a generic combinations generator for clarity.
	
	// Combinations logic
	n := 7
	k := 5
	
	// array of size k to keep track of indices
	// Standard algo
	s := make([]int, k)
	for i := 0; i < k; i++ {
		s[i] = i
	}
	
	for {
		// Evaluate current combination
		currentHand := getHand(s)
		currentRes := currentHand.Evaluate()
		
		if bestHand == nil {
			bestHand = currentHand
			bestRes = currentRes
		} else {
			// Compare
			cmp := 0
			if currentRes.Value > bestRes.Value {
				cmp = 1
			} else if currentRes.Value < bestRes.Value {
				cmp = -1
			} else {
				// Compare kickers
				for i := 0; i < len(currentRes.Kickers) && i < len(bestRes.Kickers); i++ {
					if currentRes.Kickers[i] > bestRes.Kickers[i] {
						cmp = 1
						break
					}
					if currentRes.Kickers[i] < bestRes.Kickers[i] {
						cmp = -1
						break
					}
				}
			}
			
			if cmp == 1 {
				bestHand = currentHand
				bestRes = currentRes
			}
		}
		
		// Next combination
		i := k - 1
		for i >= 0 && s[i] == n-k+i {
			i--
		}
		if i < 0 {
			break
		}
		s[i]++
		for j := i + 1; j < k; j++ {
			s[j] = s[j-1] + 1
		}
	}

	return bestHand, nil
}

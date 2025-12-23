package main

import (
	"fmt"
)

// Suit represents the suit of a card
type Suit int

const (
	SuitSpades Suit = iota
	SuitHearts
	SuitDiamonds
	SuitClubs
)

func (s Suit) String() string {
	switch s {
	case SuitSpades:
		return "S"
	case SuitHearts:
		return "H"
	case SuitDiamonds:
		return "D"
	case SuitClubs:
		return "C"
	default:
		return "?"
	}
}

// Rank represents the rank of a card
type Rank int

const (
	RankTwo Rank = iota + 2
	RankThree
	RankFour
	RankFive
	RankSix
	RankSeven
	RankEight
	RankNine
	RankTen
	RankJack
	RankQueen
	RankKing
	RankAce
)

func (r Rank) String() string {
	switch r {
	case RankTwo:
		return "2"
	case RankThree:
		return "3"
	case RankFour:
		return "4"
	case RankFive:
		return "5"
	case RankSix:
		return "6"
	case RankSeven:
		return "7"
	case RankEight:
		return "8"
	case RankNine:
		return "9"
	case RankTen:
		return "T"
	case RankJack:
		return "J"
	case RankQueen:
		return "Q"
	case RankKing:
		return "K"
	case RankAce:
		return "A"
	default:
		return "?"
	}
}

// Card represents a playing card
type Card struct {
	Rank Rank
	Suit Suit
}

// String returns the string representation of the card (e.g., "Ah" for Ace of Hearts)
// Wait, the input format is "SuitRank" e.g., "H2". My previous code handled "H2".
// Let's stick to the input format "SuitRank" for consistency with test files.
// Test files: "CT" (Clubs Ten). Suit first, then Rank.
func (c *Card) String() string {
	return fmt.Sprintf("%s%s", c.Suit, c.Rank)
}

// ParseCard parses a string like "H2" into a Card
func ParseCard(s string) (Card, error) {
	if len(s) != 2 {
		return Card{}, fmt.Errorf("invalid card string length: %s", s)
	}

	var suit Suit
	switch s[0] {
	case 'S':
		suit = SuitSpades
	case 'H':
		suit = SuitHearts
	case 'D':
		suit = SuitDiamonds
	case 'C':
		suit = SuitClubs
	default:
		return Card{}, fmt.Errorf("invalid suit: %c", s[0])
	}

	var rank Rank
	switch s[1] {
	case '2':
		rank = RankTwo
	case '3':
		rank = RankThree
	case '4':
		rank = RankFour
	case '5':
		rank = RankFive
	case '6':
		rank = RankSix
	case '7':
		rank = RankSeven
	case '8':
		rank = RankEight
	case '9':
		rank = RankNine
	case 'T':
		rank = RankTen
	case 'J':
		rank = RankJack
	case 'Q':
		rank = RankQueen
	case 'K':
		rank = RankKing
	case 'A':
		rank = RankAce
	default:
		return Card{}, fmt.Errorf("invalid rank: %c", s[1])
	}

	return Card{Rank: rank, Suit: suit}, nil
}

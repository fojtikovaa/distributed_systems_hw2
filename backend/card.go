package main

import (
	"fmt"
	"strings"
)

// Suit represents a card suit
type Suit int

const (
	Hearts Suit = iota
	Diamonds
	Clubs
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
	Suit Suit
	Rank Rank
}

// ParseCard parses a card string (e.g., "HA" for Heart-Ace, "S7" for Spade-7)
func ParseCard(s string) (Card, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) != 2 {
		return Card{}, fmt.Errorf("invalid card format: %s (expected 2 characters)", s)
	}

	var suit Suit
	switch s[0] {
	case 'H':
		suit = Hearts
	case 'D':
		suit = Diamonds
	case 'C':
		suit = Clubs
	case 'S':
		suit = Spades
	default:
		return Card{}, fmt.Errorf("invalid suit: %c (expected H, D, C, or S)", s[0])
	}

	var rank Rank
	switch s[1] {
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
		return Card{}, fmt.Errorf("invalid rank: %c (expected 2-9, T, J, Q, K, or A)", s[1])
	}

	return Card{Suit: suit, Rank: rank}, nil
}

// String returns the string representation of a card
func (c Card) String() string {
	suitStr := ""
	switch c.Suit {
	case Hearts:
		suitStr = "H"
	case Diamonds:
		suitStr = "D"
	case Clubs:
		suitStr = "C"
	case Spades:
		suitStr = "S"
	}

	rankStr := ""
	switch c.Rank {
	case Two:
		rankStr = "2"
	case Three:
		rankStr = "3"
	case Four:
		rankStr = "4"
	case Five:
		rankStr = "5"
	case Six:
		rankStr = "6"
	case Seven:
		rankStr = "7"
	case Eight:
		rankStr = "8"
	case Nine:
		rankStr = "9"
	case Ten:
		rankStr = "T"
	case Jack:
		rankStr = "J"
	case Queen:
		rankStr = "Q"
	case King:
		rankStr = "K"
	case Ace:
		rankStr = "A"
	}

	return suitStr + rankStr
}

// ParseCards parses multiple card strings
func ParseCards(cardStrings []string) ([]Card, error) {
	cards := make([]Card, len(cardStrings))
	for i, s := range cardStrings {
		card, err := ParseCard(s)
		if err != nil {
			return nil, fmt.Errorf("error parsing card %d (%s): %w", i, s, err)
		}
		cards[i] = card
	}
	return cards, nil
}

package main

import (
	"fmt"
	"math/rand"
	"time"
)

// Deck represents a deck of 52 cards
type Deck []Card

// NewDeck creates a new deck of 52 cards
func NewDeck() Deck {
	deck := make(Deck, 0, 52)
	for suit := Hearts; suit <= Spades; suit++ {
		for rank := Two; rank <= Ace; rank++ {
			deck = append(deck, Card{Suit: suit, Rank: rank})
		}
	}
	return deck
}

// RemoveCards removes specified cards from the deck
func (d Deck) RemoveCards(cards []Card) Deck {
	result := make(Deck, 0, len(d))
	cardSet := make(map[Card]bool)
	for _, card := range cards {
		cardSet[card] = true
	}

	for _, card := range d {
		if !cardSet[card] {
			result = append(result, card)
		}
	}
	return result
}

// Shuffle shuffles the deck
func (d Deck) Shuffle(rng *rand.Rand) {
	rng.Shuffle(len(d), func(i, j int) {
		d[i], d[j] = d[j], d[i]
	})
}

// Deal deals n cards from the deck
func (d Deck) Deal(n int) ([]Card, Deck) {
	if n > len(d) {
		return d, Deck{}
	}
	return d[:n], d[n:]
}

// CalculateWinProbability calculates the probability of winning using Monte Carlo simulation
func CalculateWinProbability(holeCards []Card, communityCards []Card, numPlayers int, numSimulations int) (float64, error) {
	if len(holeCards) != 2 {
		return 0, fmt.Errorf("expected 2 hole cards, got %d", len(holeCards))
	}
	if len(communityCards) < 0 || len(communityCards) > 5 {
		return 0, fmt.Errorf("expected 0-5 community cards, got %d", len(communityCards))
	}
	if numPlayers < 2 {
		return 0, fmt.Errorf("expected at least 2 players, got %d", numPlayers)
	}
	if numSimulations < 1 {
		return 0, fmt.Errorf("expected at least 1 simulation, got %d", numSimulations)
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	wins := 0
	ties := 0

	knownCards := append(holeCards, communityCards...)

	for i := 0; i < numSimulations; i++ {
		// Create deck and remove known cards
		deck := NewDeck()
		deck = deck.RemoveCards(knownCards)
		deck.Shuffle(rng)

		// Deal remaining community cards if needed
		simCommunityCards := make([]Card, len(communityCards))
		copy(simCommunityCards, communityCards)
		if len(simCommunityCards) < 5 {
			needed := 5 - len(simCommunityCards)
			dealt, remaining := deck.Deal(needed)
			simCommunityCards = append(simCommunityCards, dealt...)
			deck = remaining
		}

		// Evaluate our hand
		ourHand, err := EvaluateBestHand(holeCards, simCommunityCards)
		if err != nil {
			return 0, fmt.Errorf("error evaluating our hand: %w", err)
		}

		// Deal cards to other players and evaluate their hands
		bestOtherHand := Hand{Value: 0}
		for p := 0; p < numPlayers-1; p++ {
			otherHoleCards, remaining := deck.Deal(2)
			deck = remaining

			otherHand, err := EvaluateBestHand(otherHoleCards, simCommunityCards)
			if err != nil {
				return 0, fmt.Errorf("error evaluating opponent hand: %w", err)
			}

			if otherHand.Value > bestOtherHand.Value {
				bestOtherHand = otherHand
			}
		}

		// Compare hands
		comparison := CompareHands(ourHand, bestOtherHand)
		if comparison > 0 {
			wins++
		} else if comparison == 0 {
			ties++
		}
	}

	// Probability is wins / simulations (ties count as partial wins)
	probability := float64(wins) / float64(numSimulations)
	return probability, nil
}

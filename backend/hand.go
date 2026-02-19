package main

import (
	"fmt"
	"sort"
)

// HandType represents the type of poker hand
type HandType int

const (
	HighCard HandType = iota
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

// Hand represents a poker hand with its type and value
type Hand struct {
	Type  HandType
	Cards []Card
	Value int64 // Numeric value for comparison
}

// String returns a string representation of the hand type
func (ht HandType) String() string {
	switch ht {
	case HighCard:
		return "High Card"
	case OnePair:
		return "One Pair"
	case TwoPair:
		return "Two Pair"
	case ThreeOfAKind:
		return "Three of a Kind"
	case Straight:
		return "Straight"
	case Flush:
		return "Flush"
	case FullHouse:
		return "Full House"
	case FourOfAKind:
		return "Four of a Kind"
	case StraightFlush:
		return "Straight Flush"
	case RoyalFlush:
		return "Royal Flush"
	default:
		return "Unknown"
	}
}

// EvaluateBestHand finds the best 5-card hand from 7 cards (2 hole cards + 5 community cards)
func EvaluateBestHand(holeCards []Card, communityCards []Card) (Hand, error) {
	if len(holeCards) != 2 {
		return Hand{}, fmt.Errorf("expected 2 hole cards, got %d", len(holeCards))
	}
	if len(communityCards) < 0 || len(communityCards) > 5 {
		return Hand{}, fmt.Errorf("expected 0-5 community cards, got %d", len(communityCards))
	}

	allCards := append(holeCards, communityCards...)
	if len(allCards) < 5 {
		return Hand{}, fmt.Errorf("need at least 5 cards total, got %d", len(allCards))
	}

	// Generate all possible 5-card combinations
	bestHand := Hand{Type: HighCard, Value: 0}
	combinations := generateCombinations(allCards, 5)

	for _, combo := range combinations {
		hand := evaluate5CardHand(combo)
		if hand.Value > bestHand.Value {
			bestHand = hand
		}
	}

	return bestHand, nil
}

// generateCombinations generates all combinations of n cards from the given cards
func generateCombinations(cards []Card, n int) [][]Card {
	if n == 0 {
		return [][]Card{{}}
	}
	if len(cards) < n {
		return [][]Card{}
	}
	if n == len(cards) {
		return [][]Card{cards}
	}

	var result [][]Card
	for i := 0; i <= len(cards)-n; i++ {
		subCombos := generateCombinations(cards[i+1:], n-1)
		for _, subCombo := range subCombos {
			combo := append([]Card{cards[i]}, subCombo...)
			result = append(result, combo)
		}
	}
	return result
}

// evaluate5CardHand evaluates a 5-card hand and returns its type and value.
//
// Value encoding uses fixed bit positions so hand types never overlap:
//   bits [23:20] = hand type (0-9)
//   bits [19:16] = primary rank component
//   bits [15:12] = secondary rank component
//   bits [11:8]  = tertiary rank component
//   bits [7:4]   = quaternary rank component
//   bits [3:0]   = quinary rank component
func evaluate5CardHand(cards []Card) Hand {
	if len(cards) != 5 {
		panic("evaluate5CardHand requires exactly 5 cards")
	}

	sortedCards := make([]Card, len(cards))
	copy(sortedCards, cards)
	sort.Slice(sortedCards, func(i, j int) bool {
		return sortedCards[i].Rank < sortedCards[j].Rank
	})

	isFlush := true
	for i := 1; i < len(sortedCards); i++ {
		if sortedCards[i].Suit != sortedCards[0].Suit {
			isFlush = false
			break
		}
	}

	rankCounts := make(map[Rank]int)
	for _, card := range sortedCards {
		rankCounts[card.Rank]++
	}

	type rankCount struct {
		rank  Rank
		count int
	}
	rankCountList := make([]rankCount, 0, len(rankCounts))
	for rank, count := range rankCounts {
		rankCountList = append(rankCountList, rankCount{rank: rank, count: count})
	}
	sort.Slice(rankCountList, func(i, j int) bool {
		if rankCountList[i].count != rankCountList[j].count {
			return rankCountList[i].count > rankCountList[j].count
		}
		return rankCountList[i].rank > rankCountList[j].rank
	})

	isStraight := checkStraight(sortedCards)

	if isFlush && isStraight && sortedCards[0].Rank == Ten && sortedCards[4].Rank == Ace {
		return Hand{
			Type:  RoyalFlush,
			Cards: sortedCards,
			Value: int64(RoyalFlush) << 20,
		}
	}

	if isFlush && isStraight {
		highCard := sortedCards[4].Rank
		if sortedCards[0].Rank == Two && sortedCards[4].Rank == Ace {
			highCard = Five
		}
		return Hand{
			Type:  StraightFlush,
			Cards: sortedCards,
			Value: int64(StraightFlush)<<20 | int64(highCard)<<16,
		}
	}

	if rankCountList[0].count == 4 {
		return Hand{
			Type:  FourOfAKind,
			Cards: sortedCards,
			Value: int64(FourOfAKind)<<20 | int64(rankCountList[0].rank)<<16 | int64(rankCountList[1].rank)<<12,
		}
	}

	if rankCountList[0].count == 3 && rankCountList[1].count == 2 {
		return Hand{
			Type:  FullHouse,
			Cards: sortedCards,
			Value: int64(FullHouse)<<20 | int64(rankCountList[0].rank)<<16 | int64(rankCountList[1].rank)<<12,
		}
	}

	if isFlush {
		return Hand{
			Type:  Flush,
			Cards: sortedCards,
			Value: int64(Flush)<<20 |
				int64(sortedCards[4].Rank)<<16 | int64(sortedCards[3].Rank)<<12 |
				int64(sortedCards[2].Rank)<<8 | int64(sortedCards[1].Rank)<<4 |
				int64(sortedCards[0].Rank),
		}
	}

	if isStraight {
		highCard := sortedCards[4].Rank
		if sortedCards[0].Rank == Two && sortedCards[4].Rank == Ace {
			highCard = Five
		}
		return Hand{
			Type:  Straight,
			Cards: sortedCards,
			Value: int64(Straight)<<20 | int64(highCard)<<16,
		}
	}

	if rankCountList[0].count == 3 {
		return Hand{
			Type:  ThreeOfAKind,
			Cards: sortedCards,
			Value: int64(ThreeOfAKind)<<20 | int64(rankCountList[0].rank)<<16 |
				int64(rankCountList[1].rank)<<12 | int64(rankCountList[2].rank)<<8,
		}
	}

	if rankCountList[0].count == 2 && rankCountList[1].count == 2 {
		return Hand{
			Type:  TwoPair,
			Cards: sortedCards,
			Value: int64(TwoPair)<<20 | int64(rankCountList[0].rank)<<16 |
				int64(rankCountList[1].rank)<<12 | int64(rankCountList[2].rank)<<8,
		}
	}

	if rankCountList[0].count == 2 {
		return Hand{
			Type:  OnePair,
			Cards: sortedCards,
			Value: int64(OnePair)<<20 | int64(rankCountList[0].rank)<<16 |
				int64(rankCountList[1].rank)<<12 | int64(rankCountList[2].rank)<<8 |
				int64(rankCountList[3].rank)<<4,
		}
	}

	return Hand{
		Type:  HighCard,
		Cards: sortedCards,
		Value: int64(HighCard)<<20 |
			int64(sortedCards[4].Rank)<<16 | int64(sortedCards[3].Rank)<<12 |
			int64(sortedCards[2].Rank)<<8 | int64(sortedCards[1].Rank)<<4 |
			int64(sortedCards[0].Rank),
	}
}

// checkStraight checks if the sorted cards form a straight
func checkStraight(sortedCards []Card) bool {
	// Check for regular straight
	isStraight := true
	for i := 1; i < len(sortedCards); i++ {
		if sortedCards[i].Rank != sortedCards[i-1].Rank+1 {
			isStraight = false
			break
		}
	}

	// Check for A-2-3-4-5 straight (wheel)
	if !isStraight && sortedCards[0].Rank == Two && sortedCards[1].Rank == Three &&
		sortedCards[2].Rank == Four && sortedCards[3].Rank == Five && sortedCards[4].Rank == Ace {
		return true
	}

	return isStraight
}

// CompareHands compares two hands and returns:
// -1 if hand1 < hand2, 0 if hand1 == hand2, 1 if hand1 > hand2
func CompareHands(hand1, hand2 Hand) int {
	if hand1.Value < hand2.Value {
		return -1
	}
	if hand1.Value > hand2.Value {
		return 1
	}
	return 0
}

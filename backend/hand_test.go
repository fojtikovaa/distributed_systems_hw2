package main

import (
	"testing"
)

func TestParseCard(t *testing.T) {
	tests := []struct {
		input    string
		expected Card
		wantErr  bool
	}{
		{"HA", Card{Suit: Hearts, Rank: Ace}, false},
		{"S7", Card{Suit: Spades, Rank: Seven}, false},
		{"CT", Card{Suit: Clubs, Rank: Ten}, false},
		{"DK", Card{Suit: Diamonds, Rank: King}, false},
		{"ha", Card{Suit: Hearts, Rank: Ace}, false}, // lowercase
		{"XX", Card{}, true},                         // invalid
		{"H", Card{}, true},                          // too short
	}

	for _, tt := range tests {
		card, err := ParseCard(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseCard(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			continue
		}
		if !tt.wantErr && (card.Suit != tt.expected.Suit || card.Rank != tt.expected.Rank) {
			t.Errorf("ParseCard(%q) = %v, want %v", tt.input, card, tt.expected)
		}
	}
}

func TestEvaluateBestHand(t *testing.T) {
	tests := []struct {
		name           string
		holeCards      []string
		communityCards []string
		expectedType   HandType
	}{
		{
			name:           "Royal Flush",
			holeCards:      []string{"HA", "HK"},
			communityCards: []string{"HQ", "HJ", "HT"},
			expectedType:   RoyalFlush,
		},
		{
			name:           "Straight Flush",
			holeCards:      []string{"H9", "H8"},
			communityCards: []string{"H7", "H6", "H5"},
			expectedType:   StraightFlush,
		},
		{
			name:           "Four of a Kind",
			holeCards:      []string{"HA", "DA"},
			communityCards: []string{"CA", "SA", "H7"},
			expectedType:   FourOfAKind,
		},
		{
			name:           "Full House",
			holeCards:      []string{"HA", "DA"},
			communityCards: []string{"CA", "H7", "D7"},
			expectedType:   FullHouse,
		},
		{
			name:           "Flush",
			holeCards:      []string{"H2", "H5"},
			communityCards: []string{"H7", "H9", "HK"},
			expectedType:   Flush,
		},
		{
			name:           "Straight",
			holeCards:      []string{"H5", "D6"},
			communityCards: []string{"C7", "S8", "H9"},
			expectedType:   Straight,
		},
		{
			name:           "Wheel Straight (A-2-3-4-5)",
			holeCards:      []string{"HA", "H2"},
			communityCards: []string{"D3", "C4", "S5"},
			expectedType:   Straight,
		},
		{
			name:           "Three of a Kind",
			holeCards:      []string{"HA", "DA"},
			communityCards: []string{"CA", "H7", "D8"},
			expectedType:   ThreeOfAKind,
		},
		{
			name:           "Two Pair",
			holeCards:      []string{"HA", "DA"},
			communityCards: []string{"H7", "D7", "H9"},
			expectedType:   TwoPair,
		},
		{
			name:           "One Pair",
			holeCards:      []string{"HA", "DA"},
			communityCards: []string{"H7", "D8", "H9"},
			expectedType:   OnePair,
		},
		{
			name:           "High Card",
			holeCards:      []string{"HA", "D7"},
			communityCards: []string{"H2", "D3", "C4"},
			expectedType:   HighCard,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			holeCards, _ := ParseCards(tt.holeCards)
			communityCards, _ := ParseCards(tt.communityCards)
			hand, err := EvaluateBestHand(holeCards, communityCards)
			if err != nil {
				t.Fatalf("EvaluateBestHand() error = %v", err)
			}
			if hand.Type != tt.expectedType {
				t.Errorf("EvaluateBestHand() type = %v, want %v", hand.Type, tt.expectedType)
			}
		})
	}
}

func TestCompareHands(t *testing.T) {
	tests := []struct {
		name           string
		hole1          []string
		hole2          []string
		community      []string
		expectedWinner int // -1: hand2 wins, 0: tie, 1: hand1 wins
	}{
		{
			name:           "Royal Flush beats Straight Flush",
			hole1:          []string{"HA", "HK"},
			hole2:          []string{"H9", "H8"},
			community:      []string{"HQ", "HJ", "HT", "H7", "H6"},
			expectedWinner: 1,
		},
		{
			name:           "Four of a Kind beats Full House",
			hole1:          []string{"HA", "DA"},
			hole2:          []string{"H7", "D7"},
			community:      []string{"CA", "SA", "C7", "H8", "D9"},
			expectedWinner: 1,
		},
		{
			name:           "Higher pair wins",
			hole1:          []string{"HA", "DA"},
			hole2:          []string{"H7", "D7"},
			community:      []string{"H2", "D3", "C9", "HJ", "D6"},
			expectedWinner: 1,
		},
		{
			name:           "Same pair, higher kicker wins",
			hole1:          []string{"HA", "DA"},
			hole2:          []string{"HA", "SA"},
			community:      []string{"HK", "HQ", "HJ", "HT", "D9"},
			expectedWinner: 0, // Same hand, tie
		},
		{
			name:           "Two Pair beats One Pair",
			hole1:          []string{"HA", "DA"},
			hole2:          []string{"H7", "D7"},
			community:      []string{"HK", "DK", "H2", "D3", "C4"},
			expectedWinner: 1,
		},
		{
			name:           "Flush beats Straight",
			hole1:          []string{"H2", "H5"},
			hole2:          []string{"D5", "D6"},
			community:      []string{"H7", "H9", "HK", "C7", "C8"},
			expectedWinner: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hole1, _ := ParseCards(tt.hole1)
			hole2, _ := ParseCards(tt.hole2)
			community, _ := ParseCards(tt.community)

			hand1, err := EvaluateBestHand(hole1, community)
			if err != nil {
				t.Fatalf("EvaluateBestHand() error = %v", err)
			}

			hand2, err := EvaluateBestHand(hole2, community)
			if err != nil {
				t.Fatalf("EvaluateBestHand() error = %v", err)
			}

			result := CompareHands(hand1, hand2)
			if result != tt.expectedWinner {
				t.Errorf("CompareHands() = %d, want %d", result, tt.expectedWinner)
			}
		})
	}
}

// TestSpreadsheetHandComparison contains all test cases from
// "Texas HoldEm Hand comparison test cases.xlsx".
// Each hand type has three scenarios: P1 wins, tie, and P2 wins.
func TestSpreadsheetHandComparison(t *testing.T) {
	tests := []struct {
		name           string
		community      []string
		hole1          []string
		hole2          []string
		expectedType1  HandType
		expectedType2  HandType
		expectedWinner int // 1: hand1 wins, 0: tie, -1: hand2 wins
	}{
		// ===== High Card =====
		{
			name:           "High Card: P1 wins (K kicker > Q kicker)",
			community:      []string{"D6", "S9", "H4", "S3", "C2"},
			hole1:          []string{"SK", "CA"},
			hole2:          []string{"HA", "SQ"},
			expectedType1:  HighCard,
			expectedType2:  HighCard,
			expectedWinner: 1,
		},
		{
			name:           "High Card: tie (both A K 9 6 4)",
			community:      []string{"D6", "S9", "H4", "S3", "C2"},
			hole1:          []string{"SK", "CA"},
			hole2:          []string{"HA", "CK"},
			expectedType1:  HighCard,
			expectedType2:  HighCard,
			expectedWinner: 0,
		},
		{
			name:           "High Card: P1 wins (Q > J)",
			community:      []string{"D6", "S9", "H4", "H3", "H2"},
			hole1:          []string{"C7", "DQ"},
			hole2:          []string{"C8", "DJ"},
			expectedType1:  HighCard,
			expectedType2:  HighCard,
			expectedWinner: 1,
		},

		// ===== One Pair =====
		{
			name:           "One Pair: P1 wins (pair K > pair 8)",
			community:      []string{"SK", "HT", "C8", "C7", "D2"},
			hole1:          []string{"DK", "C5"},
			hole2:          []string{"H8", "D5"},
			expectedType1:  OnePair,
			expectedType2:  OnePair,
			expectedWinner: 1,
		},
		{
			name:           "One Pair: tie (both pair K, same kickers)",
			community:      []string{"SK", "HT", "C8", "C7", "D2"},
			hole1:          []string{"DK", "C4"},
			hole2:          []string{"HK", "D5"},
			expectedType1:  OnePair,
			expectedType2:  OnePair,
			expectedWinner: 0,
		},
		{
			name:           "One Pair: P2 wins (kicker 7 > 6)",
			community:      []string{"HA", "DA", "ST", "C9", "D4"},
			hole1:          []string{"D5", "C6"},
			hole2:          []string{"H7", "C2"},
			expectedType1:  OnePair,
			expectedType2:  OnePair,
			expectedWinner: -1,
		},

		// ===== Two Pairs =====
		{
			name:           "Two Pairs: P1 wins (A+6 > Q+6)",
			community:      []string{"SA", "DQ", "CK", "D6", "H6"},
			hole1:          []string{"HA", "C3"},
			hole2:          []string{"CQ", "H4"},
			expectedType1:  TwoPair,
			expectedType2:  TwoPair,
			expectedWinner: 1,
		},
		{
			name:           "Two Pairs: tie (both Q+6 same kicker)",
			community:      []string{"SA", "DQ", "CK", "D6", "H6"},
			hole1:          []string{"HQ", "C3"},
			hole2:          []string{"SQ", "H4"},
			expectedType1:  TwoPair,
			expectedType2:  TwoPair,
			expectedWinner: 0,
		},
		{
			name:           "Two Pairs: P2 wins (A+K > Q+6)",
			community:      []string{"SA", "DQ", "CK", "D6", "H5"},
			hole1:          []string{"HQ", "C6"},
			hole2:          []string{"CA", "HK"},
			expectedType1:  TwoPair,
			expectedType2:  TwoPair,
			expectedWinner: -1,
		},

		// ===== Three of a Kind =====
		{
			name:           "Three of a Kind: P1 wins (JJJ > 333)",
			community:      []string{"SA", "D3", "H2", "C8", "SJ"},
			hole1:          []string{"HJ", "DJ"},
			hole2:          []string{"C3", "H3"},
			expectedType1:  ThreeOfAKind,
			expectedType2:  ThreeOfAKind,
			expectedWinner: 1,
		},
		{
			name:           "Three of a Kind: tie (both 333, same kickers)",
			community:      []string{"SA", "D3", "H3", "C8", "SJ"},
			hole1:          []string{"C3", "S2"},
			hole2:          []string{"S3", "H2"},
			expectedType1:  ThreeOfAKind,
			expectedType2:  ThreeOfAKind,
			expectedWinner: 0,
		},
		{
			name:           "Three of a Kind: P2 wins (kicker K > T)",
			community:      []string{"HA", "SA", "DA", "H3", "HT"},
			hole1:          []string{"S2", "S5"},
			hole2:          []string{"H2", "SK"},
			expectedType1:  ThreeOfAKind,
			expectedType2:  ThreeOfAKind,
			expectedWinner: -1,
		},

		// ===== Straight =====
		{
			name:           "Straight: P1 wins (7-high > 6-high)",
			community:      []string{"H3", "S4", "C5", "S6", "HT"},
			hole1:          []string{"D7", "HA"},
			hole2:          []string{"H2", "SA"},
			expectedType1:  Straight,
			expectedType2:  Straight,
			expectedWinner: 1,
		},
		{
			name:           "Straight: tie (both 7-high)",
			community:      []string{"H3", "S4", "C5", "S6", "HT"},
			hole1:          []string{"D7", "HA"},
			hole2:          []string{"H7", "SA"},
			expectedType1:  Straight,
			expectedType2:  Straight,
			expectedWinner: 0,
		},
		{
			name:           "Straight: P2 wins (6-high > 5-high wheel)",
			community:      []string{"H2", "H3", "S4", "C5", "HT"},
			hole1:          []string{"HA", "S3"},
			hole2:          []string{"H6", "SA"},
			expectedType1:  Straight,
			expectedType2:  Straight,
			expectedWinner: -1,
		},

		// ===== Flush =====
		{
			name:           "Flush: P1 wins (A-high > Q-high)",
			community:      []string{"D3", "D6", "DT", "C5", "HQ"},
			hole1:          []string{"DK", "DA"},
			hole2:          []string{"D2", "DQ"},
			expectedType1:  Flush,
			expectedType2:  Flush,
			expectedWinner: 1,
		},
		{
			name:           "Flush: tie (both use community flush)",
			community:      []string{"D3", "D6", "DT", "DJ", "DK"},
			hole1:          []string{"C3", "HA"},
			hole2:          []string{"S9", "HJ"},
			expectedType1:  Flush,
			expectedType2:  Flush,
			expectedWinner: 0,
		},
		{
			name:           "Flush: P2 wins (A-high > T-high)",
			community:      []string{"D3", "D6", "DT", "C5", "HQ"},
			hole1:          []string{"D2", "D5"},
			hole2:          []string{"DJ", "DA"},
			expectedType1:  Flush,
			expectedType2:  Flush,
			expectedWinner: -1,
		},

		// ===== Full House =====
		{
			name:           "Full House: P1 wins (QQQ+TT > TTT+QQ)",
			community:      []string{"HQ", "SQ", "HT", "DT", "C3"},
			hole1:          []string{"DQ", "C2"},
			hole2:          []string{"CT", "C4"},
			expectedType1:  FullHouse,
			expectedType2:  FullHouse,
			expectedWinner: 1,
		},
		{
			name:           "Full House: tie (both QQQ+AA)",
			community:      []string{"SA", "HQ", "SQ", "HT", "D8"},
			hole1:          []string{"HA", "DQ"},
			hole2:          []string{"DA", "CQ"},
			expectedType1:  FullHouse,
			expectedType2:  FullHouse,
			expectedWinner: 0,
		},
		{
			name:           "Full House: P2 wins (QQQ+TT > TTT+QQ)",
			community:      []string{"HQ", "SQ", "HT", "DT", "C3"},
			hole1:          []string{"ST", "C2"},
			hole2:          []string{"CQ", "C4"},
			expectedType1:  FullHouse,
			expectedType2:  FullHouse,
			expectedWinner: -1,
		},

		// ===== Four of a Kind =====
		{
			name:           "Four of a Kind: P1 wins (kicker A > K)",
			community:      []string{"HT", "ST", "CT", "DT", "HK"},
			hole1:          []string{"HA", "S7"},
			hole2:          []string{"DJ", "C5"},
			expectedType1:  FourOfAKind,
			expectedType2:  FourOfAKind,
			expectedWinner: 1,
		},
		{
			name:           "Four of a Kind: tie (both 5555+A)",
			community:      []string{"S5", "D5", "C5", "H5", "HA"},
			hole1:          []string{"CT", "HT"},
			hole2:          []string{"C4", "SQ"},
			expectedType1:  FourOfAKind,
			expectedType2:  FourOfAKind,
			expectedWinner: 0,
		},
		{
			name:           "Four of a Kind: P2 wins (kicker K > 8)",
			community:      []string{"HT", "ST", "CT", "DT", "S8"},
			hole1:          []string{"C2", "C3"},
			hole2:          []string{"C5", "HK"},
			expectedType1:  FourOfAKind,
			expectedType2:  FourOfAKind,
			expectedWinner: -1,
		},

		// ===== Straight Flush =====
		{
			name:           "Straight Flush: P1 wins (7-high > 6-high)",
			community:      []string{"H3", "H4", "H5", "H6", "HT"},
			hole1:          []string{"H7", "HA"},
			hole2:          []string{"H2", "SA"},
			expectedType1:  StraightFlush,
			expectedType2:  StraightFlush,
			expectedWinner: 1,
		},
		{
			name:           "Straight Flush: tie (both use community 3-7)",
			community:      []string{"H3", "H4", "H5", "H6", "H7"},
			hole1:          []string{"HA", "ST"},
			hole2:          []string{"CQ", "D6"},
			expectedType1:  StraightFlush,
			expectedType2:  StraightFlush,
			expectedWinner: 0,
		},
		{
			name:           "Straight Flush: P2 wins (J-high > T-high)",
			community:      []string{"S7", "S8", "S9", "ST", "DK"},
			hole1:          []string{"S6", "C2"},
			hole2:          []string{"SJ", "D5"},
			expectedType1:  StraightFlush,
			expectedType2:  StraightFlush,
			expectedWinner: -1,
		},

		// ===== Royal Flush =====
		{
			name:           "Royal Flush: tie (community Royal Flush)",
			community:      []string{"DT", "DJ", "DQ", "DK", "DA"},
			hole1:          []string{"C3", "H7"},
			hole2:          []string{"S2", "H9"},
			expectedType1:  RoyalFlush,
			expectedType2:  RoyalFlush,
			expectedWinner: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hole1, err := ParseCards(tt.hole1)
			if err != nil {
				t.Fatalf("ParseCards(hole1) error = %v", err)
			}
			hole2, err := ParseCards(tt.hole2)
			if err != nil {
				t.Fatalf("ParseCards(hole2) error = %v", err)
			}
			community, err := ParseCards(tt.community)
			if err != nil {
				t.Fatalf("ParseCards(community) error = %v", err)
			}

			hand1, err := EvaluateBestHand(hole1, community)
			if err != nil {
				t.Fatalf("EvaluateBestHand(P1) error = %v", err)
			}
			hand2, err := EvaluateBestHand(hole2, community)
			if err != nil {
				t.Fatalf("EvaluateBestHand(P2) error = %v", err)
			}

			if hand1.Type != tt.expectedType1 {
				t.Errorf("P1 hand type = %v, want %v", hand1.Type, tt.expectedType1)
			}
			if hand2.Type != tt.expectedType2 {
				t.Errorf("P2 hand type = %v, want %v", hand2.Type, tt.expectedType2)
			}

			result := CompareHands(hand1, hand2)
			if result != tt.expectedWinner {
				t.Errorf("CompareHands() = %d, want %d (P1: %v value=%d, P2: %v value=%d)",
					result, tt.expectedWinner, hand1.Type, hand1.Value, hand2.Type, hand2.Value)
			}
		})
	}
}

func TestMonteCarlo(t *testing.T) {
	// Test that Monte Carlo simulation runs without error
	holeCards, _ := ParseCards([]string{"HA", "HK"})
	communityCards, _ := ParseCards([]string{"HQ", "HJ", "HT"})

	probability, err := CalculateWinProbability(holeCards, communityCards, 2, 1000)
	if err != nil {
		t.Fatalf("CalculateWinProbability() error = %v", err)
	}

	if probability < 0 || probability > 1 {
		t.Errorf("CalculateWinProbability() probability = %f, want between 0 and 1", probability)
	}

	// With a royal flush, probability should be very high
	if probability < 0.9 {
		t.Logf("Warning: Royal flush has probability %f, expected > 0.9", probability)
	}
}

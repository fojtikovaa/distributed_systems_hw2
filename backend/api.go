package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

// Request structures
type EvaluateHandRequest struct {
	HoleCards       []string `json:"holeCards"`
	CommunityCards []string `json:"communityCards"`
}

type CompareHandsRequest struct {
	Player1HoleCards []string `json:"player1HoleCards"`
	Player2HoleCards []string `json:"player2HoleCards"`
	CommunityCards   []string `json:"communityCards"`
}

type WinProbabilityRequest struct {
	HoleCards       []string `json:"holeCards"`
	CommunityCards  []string `json:"communityCards"`
	NumPlayers      int      `json:"numPlayers"`
	NumSimulations  int      `json:"numSimulations"`
}

// Response structures
type EvaluateHandResponse struct {
	HandType string   `json:"handType"`
	Cards    []string `json:"cards"`
	Value    int64    `json:"value"`
}

type CompareHandsResponse struct {
	Player1Hand HandResult `json:"player1Hand"`
	Player2Hand HandResult `json:"player2Hand"`
	Winner      string     `json:"winner"`
}

type HandResult struct {
	HandType string   `json:"handType"`
	Cards    []string `json:"cards"`
	Value    int64    `json:"value"`
}

type WinProbabilityResponse struct {
	Probability float64 `json:"probability"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func main() {
	r := mux.NewRouter()

	// API endpoints
	r.HandleFunc("/api/evaluate", evaluateHandHandler).Methods("POST")
	r.HandleFunc("/api/compare", compareHandsHandler).Methods("POST")
	r.HandleFunc("/api/win-probability", winProbabilityHandler).Methods("POST")
	r.HandleFunc("/api/health", healthHandler).Methods("GET")

	// CORS middleware
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})

	handler := c.Handler(r)

	port := ":8080"
	log.Printf("Starting server on port %s", port)
	log.Fatal(http.ListenAndServe(port, handler))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func evaluateHandHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req EvaluateHandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	holeCards, err := ParseCards(req.HoleCards)
	if err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid hole cards: %v", err))
		return
	}

	communityCards, err := ParseCards(req.CommunityCards)
	if err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid community cards: %v", err))
		return
	}

	hand, err := EvaluateBestHand(holeCards, communityCards)
	if err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Error evaluating hand: %v", err))
		return
	}

	cardStrings := make([]string, len(hand.Cards))
	for i, card := range hand.Cards {
		cardStrings[i] = card.String()
	}

	response := EvaluateHandResponse{
		HandType: hand.Type.String(),
		Cards:    cardStrings,
		Value:    hand.Value,
	}

	json.NewEncoder(w).Encode(response)
}

func compareHandsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req CompareHandsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	player1HoleCards, err := ParseCards(req.Player1HoleCards)
	if err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid player1 hole cards: %v", err))
		return
	}

	player2HoleCards, err := ParseCards(req.Player2HoleCards)
	if err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid player2 hole cards: %v", err))
		return
	}

	communityCards, err := ParseCards(req.CommunityCards)
	if err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid community cards: %v", err))
		return
	}

	hand1, err := EvaluateBestHand(player1HoleCards, communityCards)
	if err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Error evaluating player1 hand: %v", err))
		return
	}

	hand2, err := EvaluateBestHand(player2HoleCards, communityCards)
	if err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Error evaluating player2 hand: %v", err))
		return
	}

	cardStrings1 := make([]string, len(hand1.Cards))
	for i, card := range hand1.Cards {
		cardStrings1[i] = card.String()
	}

	cardStrings2 := make([]string, len(hand2.Cards))
	for i, card := range hand2.Cards {
		cardStrings2[i] = card.String()
	}

	comparison := CompareHands(hand1, hand2)
	winner := "tie"
	if comparison > 0 {
		winner = "player1"
	} else if comparison < 0 {
		winner = "player2"
	}

	response := CompareHandsResponse{
		Player1Hand: HandResult{
			HandType: hand1.Type.String(),
			Cards:    cardStrings1,
			Value:    hand1.Value,
		},
		Player2Hand: HandResult{
			HandType: hand2.Type.String(),
			Cards:    cardStrings2,
			Value:    hand2.Value,
		},
		Winner: winner,
	}

	json.NewEncoder(w).Encode(response)
}

func winProbabilityHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req WinProbabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	holeCards, err := ParseCards(req.HoleCards)
	if err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid hole cards: %v", err))
		return
	}

	communityCards, err := ParseCards(req.CommunityCards)
	if err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid community cards: %v", err))
		return
	}

	// Allow query parameters as fallback
	if req.NumPlayers == 0 {
		if numPlayersStr := r.URL.Query().Get("numPlayers"); numPlayersStr != "" {
			req.NumPlayers, _ = strconv.Atoi(numPlayersStr)
		}
	}
	if req.NumSimulations == 0 {
		if numSimStr := r.URL.Query().Get("numSimulations"); numSimStr != "" {
			req.NumSimulations, _ = strconv.Atoi(numSimStr)
		}
	}

	if req.NumPlayers < 2 {
		respondError(w, http.StatusBadRequest, "numPlayers must be at least 2")
		return
	}
	if req.NumSimulations < 1 {
		respondError(w, http.StatusBadRequest, "numSimulations must be at least 1")
		return
	}

	probability, err := CalculateWinProbability(holeCards, communityCards, req.NumPlayers, req.NumSimulations)
	if err != nil {
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Error calculating probability: %v", err))
		return
	}

	response := WinProbabilityResponse{
		Probability: probability,
	}

	json.NewEncoder(w).Encode(response)
}

func respondError(w http.ResponseWriter, statusCode int, message string) {
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}

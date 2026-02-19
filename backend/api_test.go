package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEvaluateHandEndpoint(t *testing.T) {
	reqBody := map[string]interface{}{
		"holeCards":      []string{"HA", "HK"},
		"communityCards": []string{"HQ", "HJ", "HT"},
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/api/evaluate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler := http.HandlerFunc(evaluateHandHandler)
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response EvaluateHandResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.HandType != "Royal Flush" {
		t.Errorf("Expected Royal Flush, got %s", response.HandType)
	}
}

func TestCompareHandsEndpoint(t *testing.T) {
	reqBody := map[string]interface{}{
		"player1HoleCards": []string{"HA", "HK"},
		"player2HoleCards": []string{"H9", "H8"},
		"communityCards":   []string{"HQ", "HJ", "HT", "H7", "H6"},
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/api/compare", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler := http.HandlerFunc(compareHandsHandler)
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response CompareHandsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Winner != "player1" {
		t.Errorf("Expected player1 to win, got %s", response.Winner)
	}
}

func TestWinProbabilityEndpoint(t *testing.T) {
	reqBody := map[string]interface{}{
		"holeCards":      []string{"HA", "HK"},
		"communityCards": []string{"HQ", "HJ", "HT"},
		"numPlayers":     2,
		"numSimulations": 1000,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/api/win-probability", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler := http.HandlerFunc(winProbabilityHandler)
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response WinProbabilityResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Probability < 0 || response.Probability > 1 {
		t.Errorf("Probability should be between 0 and 1, got %f", response.Probability)
	}
}

func TestHealthEndpoint(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/health", nil)
	w := httptest.NewRecorder()

	handler := http.HandlerFunc(healthHandler)
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

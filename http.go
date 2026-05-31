package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

// BMIResponse is the JSON shape returned by the HTTP endpoint.
type BMIResponse struct {
	BMI      float64
	Category string
	Error    string
}

// NewBMIHandler returns a handler exposing GET /bmi.
func NewBMIHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(`/bmi`, handleBMI)
	return mux
}

func handleBMI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `method not allowed`, http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	kg, err := parseQueryFloat(q.Get(`kg`))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, BMIResponse{Error: err.Error()})
		return
	}
	cm, err := parseQueryFloat(q.Get(`cm`))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, BMIResponse{Error: err.Error()})
		return
	}
	m, err := ParseMetric(kg, cm)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, BMIResponse{Error: err.Error()})
		return
	}
	bmi, err := m.BMI()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, BMIResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, BMIResponse{BMI: bmi, Category: Category(bmi)})
}

func parseQueryFloat(raw string) (float64, error) {
	if raw == `` {
		return 0, errors.New(`missing value`)
	}
	return strconv.ParseFloat(raw, 64)
}

func writeJSON(w http.ResponseWriter, status int, payload BMIResponse) {
	w.Header().Set(`Content-Type`, `application/json`)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

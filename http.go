package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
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
	metric := q.Get(`kg`) != `` || q.Get(`cm`) != ``
	imperial := q.Get(`lb`) != `` || q.Get(`in`) != ``
	if metric && imperial {
		writeJSON(w, http.StatusBadRequest, BMIResponse{Error: `choose metric or imperial`})
		return
	}
	var m Measurement
	var err error
	switch {
	case metric:
		m, err = parseMetricQuery(q)
	case imperial:
		m, err = parseImperialQuery(q)
	default:
		err = errors.New(`missing measurements`)
	}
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

func parseMetricQuery(q url.Values) (Measurement, error) {
	kg, err := parseQueryFloat(q.Get(`kg`))
	if err != nil {
		return Measurement{}, err
	}
	cm, err := parseQueryFloat(q.Get(`cm`))
	if err != nil {
		return Measurement{}, err
	}
	return ParseMetric(kg, cm)
}

func parseImperialQuery(q url.Values) (Measurement, error) {
	lb, err := parseQueryFloat(q.Get(`lb`))
	if err != nil {
		return Measurement{}, err
	}
	in, err := parseQueryFloat(q.Get(`in`))
	if err != nil {
		return Measurement{}, err
	}
	return ParseImperial(lb, in)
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

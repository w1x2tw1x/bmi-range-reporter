package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBMIHandlerMetric(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, `/bmi?kg=70&cm=175`, nil)
	rec := httptest.NewRecorder()
	NewBMIHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf(`status = %d body = %s`, rec.Code, rec.Body.String())
	}
	var got BMIResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Category != `healthy range` {
		t.Fatalf(`category = %q`, got.Category)
	}
}

func TestBMIHandlerImperial(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, `/bmi?lb=154&in=69`, nil)
	rec := httptest.NewRecorder()
	NewBMIHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf(`status = %d body = %s`, rec.Code, rec.Body.String())
	}
	var got BMIResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Category != `healthy range` {
		t.Fatalf(`category = %q`, got.Category)
	}
}

func TestBMIHandlerInvalid(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, `/bmi?kg=70`, nil)
	rec := httptest.NewRecorder()
	NewBMIHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf(`status = %d`, rec.Code)
	}
}

func TestBMIHandlerMethod(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, `/bmi`, nil)
	rec := httptest.NewRecorder()
	NewBMIHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf(`status = %d`, rec.Code)
	}
}

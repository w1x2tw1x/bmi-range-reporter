package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// Measurement stores normalized metric inputs.
type Measurement struct {
	Kilograms float64
	Meters    float64
}

// BMI returns body mass index and rejects non-positive dimensions.
func (m Measurement) BMI() (float64, error) {
	if m.Kilograms <= 0 {
		return 0, errors.New(`weight must be positive`)
	}
	if m.Meters <= 0 {
		return 0, errors.New(`height must be positive`)
	}
	return m.Kilograms / (m.Meters * m.Meters), nil
}

// Category maps a BMI value to the conventional adult range label.
func Category(bmi float64) string {
	switch {
	case bmi < 18.5:
		return `underweight`
	case bmi < 25:
		return `healthy range`
	case bmi < 30:
		return `overweight`
	default:
		return `obese range`
	}
}

// ParseMetric converts centimetres to metres.
func ParseMetric(kg, cm float64) (Measurement, error) {
	if math.IsNaN(kg) || math.IsNaN(cm) || math.IsInf(kg, 0) || math.IsInf(cm, 0) {
		return Measurement{}, errors.New(`metric values must be finite`)
	}
	return Measurement{Kilograms: kg, Meters: cm / 100}, nil
}

// ParseImperial converts pounds and inches to metric units.
func ParseImperial(lb, in float64) (Measurement, error) {
	if math.IsNaN(lb) || math.IsNaN(in) || math.IsInf(lb, 0) || math.IsInf(in, 0) {
		return Measurement{}, errors.New(`imperial values must be finite`)
	}
	return Measurement{Kilograms: lb * 0.45359237, Meters: in * 0.0254}, nil
}

// FormatReport produces the one-line CLI report.
func FormatReport(m Measurement) (string, error) {
	bmi, err := m.BMI()
	if err != nil {
		return "", err
	}
	label := Category(bmi)
	return fmt.Sprintf("BMI: %.1f (%s)\n", bmi, label), nil
}

// Normalize trims and lowercases a category for comparisons in tests or callers.
func Normalize(label string) string {
	return strings.ToLower(strings.TrimSpace(label))
}

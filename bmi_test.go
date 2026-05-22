package main

import (
	"math"
	"strings"
	"testing"
)

func TestCategoryBoundaries(t *testing.T) {
	cases := []struct {
		bmi  float64
		want string
	}{
		{18.49, `underweight`},
		{18.5, `healthy range`},
		{24.99, `healthy range`},
		{25, `overweight`},
		{29.99, `overweight`},
		{30, `obese range`},
	}
	for _, tc := range cases {
		if got := Category(tc.bmi); got != tc.want {
			t.Fatalf(`Category(%.2f) = %q, want %q`, tc.bmi, got, tc.want)
		}
	}
}

func TestMeasurementBMI(t *testing.T) {
	m := Measurement{Kilograms: 70, Meters: 1.75}
	got, err := m.BMI()
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-22.857) > 0.001 {
		t.Fatalf(`BMI = %.3f`, got)
	}
}

func TestMeasurementErrors(t *testing.T) {
	if _, err := (Measurement{Kilograms: 0, Meters: 1.7}).BMI(); err == nil {
		t.Fatal(`expected weight error`)
	}
	if _, err := (Measurement{Kilograms: 70, Meters: 0}).BMI(); err == nil {
		t.Fatal(`expected height error`)
	}
}

func TestParseMetric(t *testing.T) {
	m, err := ParseMetric(70, 175)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(m.Meters-1.75) > 0.0001 {
		t.Fatalf(`metres = %.4f`, m.Meters)
	}
}

func TestParseImperial(t *testing.T) {
	m, err := ParseImperial(154, 69)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(m.Kilograms-69.853) > 0.01 {
		t.Fatalf(`kilograms = %.3f`, m.Kilograms)
	}
	if math.Abs(m.Meters-1.7526) > 0.001 {
		t.Fatalf(`metres = %.4f`, m.Meters)
	}
}

func TestFormatReport(t *testing.T) {
	report, err := FormatReport(Measurement{Kilograms: 70, Meters: 1.75})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(report, `BMI: 22.9`) {
		t.Fatalf(`report = %q`, report)
	}
	if !strings.Contains(report, `healthy range`) {
		t.Fatalf(`report = %q`, report)
	}
}

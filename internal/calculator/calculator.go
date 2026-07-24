package calculator

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrInvalidICR          = errors.New("ICR must be greater than zero")
	ErrInvalidISF          = errors.New("ISF must be greater than zero")
	ErrInvalidCarbs        = errors.New("carbs cannot be negative")
	ErrInvalidBG           = errors.New("blood glucose must be greater than zero")
	ErrSafetyLimitExceeded = errors.New("total insulin dose exceeds safety limit")
)

// Inputs defines the clinical parameters required for calculating an insulin dose.
type Inputs struct {
	Carbs             float64 // grams of carbohydrates in the meal
	ICR               float64 // Insulin to Carb Ratio (grams covered by 1U)
	ISF               float64 // Insulin Sensitivity Factor (mg/dL drop per 1U)
	CurrentBG         float64 // Current Blood Glucose (mg/dL)
	TargetBG          float64 // Target Blood Glucose (mg/dL)
	MaxInsulin        float64 // Maximum allowed total insulin dose (Units)
}

// Outputs contains the calculated doses.
type Outputs struct {
	CarbDose       float64
	CorrectionDose float64
	TotalDose      float64
}

// Calculate determines the optimal insulin dose.
func Calculate(in Inputs) (*Outputs, error) {
	if in.ICR <= 0 {
		return nil, ErrInvalidICR
	}
	if in.ISF <= 0 {
		return nil, ErrInvalidISF
	}
	if in.Carbs < 0 {
		return nil, ErrInvalidCarbs
	}
	if in.CurrentBG <= 0 || in.TargetBG <= 0 {
		return nil, ErrInvalidBG
	}
	if in.MaxInsulin <= 0 {
		return nil, fmt.Errorf("MaxInsulin must be greater than zero")
	}

	carbDose := in.Carbs / in.ICR

	var correctionDose float64
	bgDifference := in.CurrentBG - in.TargetBG

	if bgDifference < 0 {
		// Negative correction logic:
		// When Current BG < Target BG, the correction dose is negative, which
		// subtracts from the carb dose.
		// Medical Safety Rule: Correction doses MUST be 0 if Current BG < Target BG
		// when taking a correction-only bolus (i.e. zero carbs). We cannot administer negative insulin.
		if in.Carbs == 0 {
			correctionDose = 0
		} else {
			correctionDose = bgDifference / in.ISF
		}
	} else {
		correctionDose = bgDifference / in.ISF
	}

	totalDose := carbDose + correctionDose

	// We can never administer less than 0 units of insulin overall
	if totalDose < 0 {
		totalDose = 0
	}

	// Safety limit check
	if totalDose > in.MaxInsulin {
		return nil, fmt.Errorf("%w: %.2fU exceeds %.2fU", ErrSafetyLimitExceeded, totalDose, in.MaxInsulin)
	}

	// Rounding to 2 decimal places for precision without float artifacts
	round := func(v float64) float64 {
		return math.Round(v*100) / 100
	}

	return &Outputs{
		CarbDose:       round(carbDose),
		CorrectionDose: round(correctionDose),
		TotalDose:      round(totalDose),
	}, nil
}

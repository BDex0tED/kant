package calculator_test

import (
	"errors"
	"testing"

	"github.com/bdex0ted/kant/internal/calculator"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		name          string
		inputs        calculator.Inputs
		expected      *calculator.Outputs
		expectedError error
	}{
		{
			name: "Normal Bolus - Carbs and Positive Correction",
			inputs: calculator.Inputs{
				Carbs:      60.0, // 60g carbs
				ICR:        10.0, // 1U per 10g -> 6U
				ISF:        40.0, // 1U drops 40mg/dL
				CurrentBG:  160.0,
				TargetBG:   120.0, // 40mg/dL drop needed -> 1U
				MaxInsulin: 25.0,
			},
			expected: &calculator.Outputs{
				CarbDose:       6.00,
				CorrectionDose: 1.00,
				TotalDose:      7.00,
			},
			expectedError: nil,
		},
		{
			name: "Pure Correction Bolus - Zero Carbs",
			inputs: calculator.Inputs{
				Carbs:      0.0,
				ICR:        10.0,
				ISF:        50.0,
				CurrentBG:  220.0,
				TargetBG:   120.0, // 100mg/dL drop needed -> 2U
				MaxInsulin: 25.0,
			},
			expected: &calculator.Outputs{
				CarbDose:       0.00,
				CorrectionDose: 2.00,
				TotalDose:      2.00,
			},
			expectedError: nil,
		},
		{
			name: "Pure Carb Bolus - At Target BG",
			inputs: calculator.Inputs{
				Carbs:      50.0,
				ICR:        10.0,
				ISF:        40.0,
				CurrentBG:  120.0,
				TargetBG:   120.0,
				MaxInsulin: 25.0,
			},
			expected: &calculator.Outputs{
				CarbDose:       5.00,
				CorrectionDose: 0.00,
				TotalDose:      5.00,
			},
			expectedError: nil,
		},
		{
			name: "Negative Correction with Carbs - Subtracts from meal bolus",
			inputs: calculator.Inputs{
				Carbs:      60.0, // 6U
				ICR:        10.0,
				ISF:        40.0,
				CurrentBG:  80.0,
				TargetBG:   120.0, // 40mg/dL low -> -1U
				MaxInsulin: 25.0,
			},
			expected: &calculator.Outputs{
				CarbDose:       6.00,
				CorrectionDose: -1.00,
				TotalDose:      5.00,
			},
			expectedError: nil,
		},
		{
			name: "Severe Hypoglycemia with Carbs - Total dose clamped to 0",
			inputs: calculator.Inputs{
				Carbs:      15.0, // 1.5U
				ICR:        10.0,
				ISF:        40.0,
				CurrentBG:  40.0,
				TargetBG:   120.0, // 80mg/dL low -> -2.0U
				MaxInsulin: 25.0,
			},
			expected: &calculator.Outputs{
				CarbDose:       1.50,
				CorrectionDose: -2.00,
				TotalDose:      0.00, // 1.5 - 2.0 = -0.5 -> clamps to 0
			},
			expectedError: nil,
		},
		{
			name: "Hypoglycemia with Zero Carbs - Medical Safety Rule Clamps Correction to 0",
			inputs: calculator.Inputs{
				Carbs:      0.0,
				ICR:        10.0,
				ISF:        40.0,
				CurrentBG:  80.0,
				TargetBG:   120.0, // 40mg/dL low, but no carbs
				MaxInsulin: 25.0,
			},
			expected: &calculator.Outputs{
				CarbDose:       0.00,
				CorrectionDose: 0.00, // MUST be 0
				TotalDose:      0.00,
			},
			expectedError: nil,
		},
		{
			name: "Error - Max Insulin Exceeded",
			inputs: calculator.Inputs{
				Carbs:      300.0, // 30U
				ICR:        10.0,
				ISF:        40.0,
				CurrentBG:  120.0,
				TargetBG:   120.0,
				MaxInsulin: 25.0,
			},
			expected:      nil,
			expectedError: calculator.ErrSafetyLimitExceeded,
		},
		{
			name: "Error - Invalid ICR (Zero)",
			inputs: calculator.Inputs{
				Carbs:      50.0,
				ICR:        0.0,
				ISF:        40.0,
				CurrentBG:  120.0,
				TargetBG:   120.0,
				MaxInsulin: 25.0,
			},
			expected:      nil,
			expectedError: calculator.ErrInvalidICR,
		},
		{
			name: "Error - Invalid ISF (Negative)",
			inputs: calculator.Inputs{
				Carbs:      50.0,
				ICR:        10.0,
				ISF:        -10.0,
				CurrentBG:  120.0,
				TargetBG:   120.0,
				MaxInsulin: 25.0,
			},
			expected:      nil,
			expectedError: calculator.ErrInvalidISF,
		},
		{
			name: "Error - Invalid Carbs (Negative)",
			inputs: calculator.Inputs{
				Carbs:      -10.0,
				ICR:        10.0,
				ISF:        40.0,
				CurrentBG:  120.0,
				TargetBG:   120.0,
				MaxInsulin: 25.0,
			},
			expected:      nil,
			expectedError: calculator.ErrInvalidCarbs,
		},
		{
			name: "Error - Invalid Current BG (Zero)",
			inputs: calculator.Inputs{
				Carbs:      50.0,
				ICR:        10.0,
				ISF:        40.0,
				CurrentBG:  0.0,
				TargetBG:   120.0,
				MaxInsulin: 25.0,
			},
			expected:      nil,
			expectedError: calculator.ErrInvalidBG,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calculator.Calculate(tt.inputs)

			if tt.expectedError != nil {
				if err == nil {
					t.Fatalf("expected error '%v', but got nil", tt.expectedError)
				}
				if !errors.Is(err, tt.expectedError) {
					t.Errorf("expected error '%v', got '%v'", tt.expectedError, err)
				}
				return // we expected an error and got it, skip further assertions
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got.CarbDose != tt.expected.CarbDose {
				t.Errorf("expected CarbDose %.2f, got %.2f", tt.expected.CarbDose, got.CarbDose)
			}
			if got.CorrectionDose != tt.expected.CorrectionDose {
				t.Errorf("expected CorrectionDose %.2f, got %.2f", tt.expected.CorrectionDose, got.CorrectionDose)
			}
			if got.TotalDose != tt.expected.TotalDose {
				t.Errorf("expected TotalDose %.2f, got %.2f", tt.expected.TotalDose, got.TotalDose)
			}
		})
	}
}

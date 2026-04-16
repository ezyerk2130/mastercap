package compliance

import (
	"fmt"
	"math"
)

// Tanzania Revenue Authority (TRA) tax calculation utilities.
// These implement the current Tanzania tax rules for share transfers and capital gains.

// StampDutyResult holds the output of a stamp duty calculation.
type StampDutyResult struct {
	DutyAmount float64 `json:"duty_amount"`
	DutyRate   float64 `json:"duty_rate"`
	Currency   string  `json:"currency"`
	BaseAmount float64 `json:"base_amount"`
}

// CGTResult holds the output of a capital gains tax calculation.
type CGTResult struct {
	TaxableGain float64 `json:"taxable_gain"`
	TaxAmount   float64 `json:"tax_amount"`
	TaxRate     float64 `json:"tax_rate"`
	Currency    string  `json:"currency"`
}

// TRA stamp duty rate: 1% of the higher of consideration or market value.
const stampDutyRate = 0.01

// CGT rates for Tanzania (simplified brackets).
// Resident individuals: 10% on gains from disposal of investment assets.
// Non-resident individuals and entities: 20%.
const (
	cgtRateResident    = 0.10
	cgtRateNonResident = 0.20
)

// CalculateStampDuty computes the stamp duty payable on a share transfer.
// Per Tanzania Stamp Duty Act, duty is charged at 1% of the consideration
// or market value, whichever is higher.
func CalculateStampDuty(transferAmount, marketValue float64, currency string) (StampDutyResult, error) {
	if transferAmount < 0 {
		return StampDutyResult{}, fmt.Errorf("transfer amount must be non-negative, got %f", transferAmount)
	}
	if marketValue < 0 {
		return StampDutyResult{}, fmt.Errorf("market value must be non-negative, got %f", marketValue)
	}
	if currency == "" {
		return StampDutyResult{}, fmt.Errorf("currency is required")
	}

	// Use the higher of transfer amount or market value as the base
	baseAmount := math.Max(transferAmount, marketValue)
	dutyAmount := roundToTwoDecimals(baseAmount * stampDutyRate)

	return StampDutyResult{
		DutyAmount: dutyAmount,
		DutyRate:   stampDutyRate,
		Currency:   currency,
		BaseAmount: baseAmount,
	}, nil
}

// CalculateCGT computes capital gains tax for a disposal of shares.
// The gain parameter represents the net gain (proceeds minus cost basis).
// isResident determines which CGT rate bracket applies.
func CalculateCGT(gain float64, isResident bool) CGTResult {
	if gain <= 0 {
		return CGTResult{
			TaxableGain: 0,
			TaxAmount:   0,
			TaxRate:     0,
			Currency:    "TZS",
		}
	}

	rate := cgtRateNonResident
	if isResident {
		rate = cgtRateResident
	}

	taxAmount := roundToTwoDecimals(gain * rate)

	return CGTResult{
		TaxableGain: gain,
		TaxAmount:   taxAmount,
		TaxRate:     rate,
		Currency:    "TZS",
	}
}

// roundToTwoDecimals rounds a float to two decimal places.
func roundToTwoDecimals(v float64) float64 {
	return math.Round(v*100) / 100
}

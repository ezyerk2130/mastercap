package equity

import (
	"math"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// --- ESOP vesting types ---

// VestingEvent represents a single vesting occurrence.
type VestingEvent struct {
	Date             string `json:"date"`
	OptionsVested    int64  `json:"options_vested"`
	CumulativeVested int64  `json:"cumulative_vested"`
}

// VestingSchedule holds the full vesting breakdown for a grant.
type VestingSchedule struct {
	GrantID        uuid.UUID      `json:"grant_id"`
	TotalOptions   int64          `json:"total_options"`
	VestedOptions  int64          `json:"vested_options"`
	UnvestedOptions int64         `json:"unvested_options"`
	CliffDate      string         `json:"cliff_date"`
	NextVestDate   *string        `json:"next_vest_date"`
	VestingEvents  []VestingEvent `json:"vesting_events"`
}

// CalculateVesting computes the full vesting schedule for an ESOP grant as of asOfDate.
//
// Logic:
//   - No vesting before cliff (grant_date + cliff_months).
//   - At the cliff, a proportional chunk vests (cliff_months / vesting_months * total).
//   - After cliff, vest proportionally each month over vesting_months.
//   - All intermediate amounts are rounded down; the final vest event receives the remainder
//     so that vested totals exactly equal total_options when fully vested.
func CalculateVesting(grant ESOPGrant, asOfDate time.Time) VestingSchedule {
	totalOptions, _ := strconv.ParseInt(grant.TotalOptions, 10, 64)
	grantDate, _ := time.Parse("2006-01-02", grant.GrantDate)

	cliffDate := grantDate.AddDate(0, grant.CliffMonths, 0)
	endDate := grantDate.AddDate(0, grant.VestingMonths, 0)

	schedule := VestingSchedule{
		GrantID:      grant.ID,
		TotalOptions: totalOptions,
		CliffDate:    cliffDate.Format("2006-01-02"),
	}

	if totalOptions <= 0 || grant.VestingMonths <= 0 {
		schedule.UnvestedOptions = totalOptions
		return schedule
	}

	// Build all vesting events from cliff through end of schedule.
	// Each month from cliff to end is a vest point.
	vestingMonths := grant.VestingMonths
	optionsPerMonth := float64(totalOptions) / float64(vestingMonths)

	var events []VestingEvent
	var cumulativeVested int64

	for month := grant.CliffMonths; month <= vestingMonths; month++ {
		vestDate := grantDate.AddDate(0, month, 0)

		var optionsThisEvent int64
		if month == vestingMonths {
			// Final vest: assign all remaining to avoid rounding drift.
			optionsThisEvent = totalOptions - cumulativeVested
		} else if month == grant.CliffMonths {
			// Cliff vest: months worth of vesting accumulated at once.
			optionsThisEvent = int64(math.Floor(optionsPerMonth * float64(month)))
		} else {
			// Monthly vest after cliff.
			targetCumulative := int64(math.Floor(optionsPerMonth * float64(month)))
			optionsThisEvent = targetCumulative - cumulativeVested
		}

		if optionsThisEvent <= 0 {
			continue
		}

		cumulativeVested += optionsThisEvent
		events = append(events, VestingEvent{
			Date:             vestDate.Format("2006-01-02"),
			OptionsVested:    optionsThisEvent,
			CumulativeVested: cumulativeVested,
		})
	}

	// Compute vested as of asOfDate.
	var vestedAsOf int64
	var nextVestDate *string
	foundNext := false

	for _, ev := range events {
		evDate, _ := time.Parse("2006-01-02", ev.Date)
		if !evDate.After(asOfDate) {
			vestedAsOf = ev.CumulativeVested
		} else if !foundNext {
			d := ev.Date
			nextVestDate = &d
			foundNext = true
		}
	}

	// If fully vested before or on endDate and asOfDate is past end, cap it.
	if !asOfDate.Before(endDate) {
		vestedAsOf = totalOptions
		nextVestDate = nil
	}

	schedule.VestedOptions = vestedAsOf
	schedule.UnvestedOptions = totalOptions - vestedAsOf
	schedule.NextVestDate = nextVestDate
	schedule.VestingEvents = events

	return schedule
}

// --- ESOP request / response types ---

// CreateESOPGrantRequest is the input for creating a new ESOP grant.
type CreateESOPGrantRequest struct {
	EmployeeID    string  `json:"employee_id" validate:"required,uuid"`
	ShareClassID  string  `json:"share_class_id" validate:"required,uuid"`
	TotalOptions  string  `json:"total_options" validate:"required"`
	ExercisePrice string  `json:"exercise_price" validate:"required"`
	Currency      string  `json:"currency" validate:"required,len=3"`
	GrantDate     string  `json:"grant_date" validate:"required"`
	CliffMonths   int     `json:"cliff_months" validate:"required,gte=0"`
	VestingMonths int     `json:"vesting_months" validate:"required,gte=1"`
	ExpiryDate    *string `json:"expiry_date"`
}

// ESOPGrantResponse wraps a grant for API output.
type ESOPGrantResponse struct {
	ESOPGrant
}

// ESOPGrantListResponse wraps a list of grants.
type ESOPGrantListResponse struct {
	Grants []ESOPGrant `json:"grants"`
}

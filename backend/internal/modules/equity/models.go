package equity

import (
	"time"

	"github.com/google/uuid"
)

// --- Domain entities ---

type ShareClass struct {
	ID                    uuid.UUID `json:"id"`
	OrgID                 uuid.UUID `json:"org_id"`
	Name                  string    `json:"name"`
	VotesPerShare         string    `json:"votes_per_share"`
	LiquidationPreference string    `json:"liquidation_preference"`
	ParValue              *string   `json:"par_value"`
	Currency              string    `json:"currency"`
	CreatedAt             time.Time `json:"created_at"`
}

type Shareholder struct {
	ID              uuid.UUID  `json:"id"`
	OrgID           uuid.UUID  `json:"org_id"`
	UserID          *uuid.UUID `json:"user_id,omitempty"`
	FullName        string     `json:"full_name"`
	ShareholderType string     `json:"shareholder_type"`
	Nationality     *string    `json:"nationality,omitempty"`
	Email           *string    `json:"email,omitempty"`
	IsUBO           bool       `json:"is_ubo"`
	UBOPercentage   *string    `json:"ubo_percentage,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

type ShareTransaction struct {
	ID                uuid.UUID  `json:"id"`
	OrgID             uuid.UUID  `json:"org_id"`
	TransactionType   string     `json:"transaction_type"`
	ShareClassID      uuid.UUID  `json:"share_class_id"`
	FromShareholderID *uuid.UUID `json:"from_shareholder_id,omitempty"`
	ToShareholderID   *uuid.UUID `json:"to_shareholder_id,omitempty"`
	Quantity          string     `json:"quantity"`
	PricePerShare     *string    `json:"price_per_share,omitempty"`
	Currency          string     `json:"currency"`
	ExchangeRate      *string    `json:"exchange_rate,omitempty"`
	TransactionDate   string     `json:"transaction_date"`
	ResolutionID      *uuid.UUID `json:"resolution_id,omitempty"`
	StampDutyPaid     bool       `json:"stamp_duty_paid"`
	StampDutyAmount   *string    `json:"stamp_duty_amount,omitempty"`
	GePGControlNumber *string    `json:"gepg_control_number,omitempty"`
	Notes             *string    `json:"notes,omitempty"`
	CreatedBy         *uuid.UUID `json:"created_by,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

type CapTableEntry struct {
	ShareholderID   uuid.UUID `json:"shareholder_id"`
	FullName        string    `json:"full_name"`
	ShareholderType string    `json:"shareholder_type"`
	IsUBO           bool      `json:"is_ubo"`
	ShareClassID    uuid.UUID `json:"share_class_id"`
	ShareClassName  string    `json:"share_class_name"`
	TotalShares     string    `json:"total_shares"`
	Percentage      string    `json:"percentage"`
	ParValue        *string   `json:"par_value,omitempty"`
	Currency        string    `json:"currency"`
}

type ESOPGrant struct {
	ID            uuid.UUID `json:"id"`
	OrgID         uuid.UUID `json:"org_id"`
	EmployeeID    uuid.UUID `json:"employee_id"`
	ShareClassID  uuid.UUID `json:"share_class_id"`
	TotalOptions  string    `json:"total_options"`
	ExercisePrice string    `json:"exercise_price"`
	Currency      string    `json:"currency"`
	GrantDate     string    `json:"grant_date"`
	CliffMonths   int       `json:"cliff_months"`
	VestingMonths int       `json:"vesting_months"`
	ExpiryDate    *string   `json:"expiry_date,omitempty"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// --- Request types ---

// CreateShareClassRequest is the input for creating a new share class.
type CreateShareClassRequest struct {
	Name                  string  `json:"name" validate:"required,min=1,max=100"`
	VotesPerShare         string  `json:"votes_per_share" validate:"required"`
	LiquidationPreference string  `json:"liquidation_preference" validate:"required"`
	ParValue              *string `json:"par_value"`
	Currency              string  `json:"currency" validate:"required,len=3"`
}

// CreateShareholderRequest is the input for creating a new shareholder.
type CreateShareholderRequest struct {
	UserID          *string `json:"user_id" validate:"omitempty,uuid"`
	FullName        string  `json:"full_name" validate:"required,min=1,max=255"`
	ShareholderType string  `json:"shareholder_type" validate:"required,oneof=individual corporate government trust"`
	Nationality     *string `json:"nationality" validate:"omitempty,max=100"`
	Email           *string `json:"email" validate:"omitempty,email"`
	IsUBO           bool    `json:"is_ubo"`
	UBOPercentage   *string `json:"ubo_percentage"`
}

// IssueSharesRequest is the input for issuing new shares.
type IssueSharesRequest struct {
	ShareClassID    string  `json:"share_class_id" validate:"required,uuid"`
	ToShareholderID string  `json:"to_shareholder_id" validate:"required,uuid"`
	Quantity        string  `json:"quantity" validate:"required"`
	PricePerShare   *string `json:"price_per_share"`
	Currency        string  `json:"currency" validate:"required,len=3"`
	ExchangeRate    *string `json:"exchange_rate"`
	TransactionDate string  `json:"transaction_date" validate:"required"`
	ResolutionID    string  `json:"resolution_id" validate:"required,uuid"`
	Notes           *string `json:"notes"`
}

// TransferSharesRequest is the input for transferring shares between shareholders.
type TransferSharesRequest struct {
	ShareClassID      string  `json:"share_class_id" validate:"required,uuid"`
	FromShareholderID string  `json:"from_shareholder_id" validate:"required,uuid"`
	ToShareholderID   string  `json:"to_shareholder_id" validate:"required,uuid"`
	Quantity          string  `json:"quantity" validate:"required"`
	PricePerShare     *string `json:"price_per_share"`
	Currency          string  `json:"currency" validate:"required,len=3"`
	ExchangeRate      *string `json:"exchange_rate"`
	TransactionDate   string  `json:"transaction_date" validate:"required"`
	ResolutionID      string  `json:"resolution_id" validate:"required,uuid"`
	Notes             *string `json:"notes"`
}

// --- Response types ---

// CapTableResponse wraps the full cap table with summary statistics.
type CapTableResponse struct {
	Entries     []CapTableEntry `json:"entries"`
	TotalShares string          `json:"total_shares"`
}

// ShareTransactionResponse wraps a share transaction for API responses.
type ShareTransactionResponse struct {
	ShareTransaction
}

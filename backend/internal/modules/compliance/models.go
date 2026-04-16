package compliance

import (
	"time"

	"github.com/google/uuid"
)

// --- Domain entities ---

// ComplianceItem represents a single compliance obligation for an organisation.
type ComplianceItem struct {
	ID            uuid.UUID  `json:"id"`
	OrgID         uuid.UUID  `json:"org_id"`
	ItemType      string     `json:"item_type"`
	DueDate       string     `json:"due_date"`
	Status        string     `json:"status"`
	LastAlertSent *time.Time `json:"last_alert_sent,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// --- Request types ---

// CreateComplianceItemRequest is the input for creating a new compliance item.
type CreateComplianceItemRequest struct {
	ItemType string `json:"item_type" validate:"required,oneof=annual_return business_license tax_clearance osha ubo_filing"`
	DueDate  string `json:"due_date" validate:"required"`
}

// UpdateComplianceItemRequest is the input for updating a compliance item's status.
type UpdateComplianceItemRequest struct {
	Status string `json:"status" validate:"required,oneof=pending submitted overdue waived"`
}

// CalculateStampDutyRequest is the input for stamp duty calculation.
type CalculateStampDutyRequest struct {
	TransferAmount float64 `json:"transfer_amount" validate:"required,gt=0"`
	MarketValue    float64 `json:"market_value" validate:"omitempty,gte=0"`
	Currency       string  `json:"currency" validate:"required,len=3"`
}

// PayStampDutyRequest is the input for initiating a stamp duty payment via GePG.
type PayStampDutyRequest struct {
	TransferAmount float64 `json:"transfer_amount" validate:"required,gt=0"`
	MarketValue    float64 `json:"market_value" validate:"omitempty,gte=0"`
	Currency       string  `json:"currency" validate:"required,len=3"`
	Description    string  `json:"description" validate:"required,min=1,max=500"`
	TransactionID  *string `json:"transaction_id" validate:"omitempty,uuid"`
}

// --- Response types ---

// ComplianceStatusResponse summarises the compliance posture of an organisation.
type ComplianceStatusResponse struct {
	Items       []ComplianceItem    `json:"items"`
	Summary     ComplianceSummary   `json:"summary"`
}

// ComplianceSummary aggregates compliance item counts by status.
type ComplianceSummary struct {
	Total     int `json:"total"`
	Pending   int `json:"pending"`
	Submitted int `json:"submitted"`
	Overdue   int `json:"overdue"`
	Waived    int `json:"waived"`
}

// StampDutyResponse wraps stamp duty calculation results for the API.
type StampDutyResponse struct {
	StampDutyResult
}

// StampDutyPaymentResponse wraps the GePG control number after payment initiation.
type StampDutyPaymentResponse struct {
	ControlNumber string          `json:"control_number"`
	DutyAmount    float64         `json:"duty_amount"`
	Currency      string          `json:"currency"`
	Status        string          `json:"status"`
}

// UBOEntry represents a single Ultimate Beneficial Owner in a UBO report.
type UBOEntry struct {
	ShareholderID   uuid.UUID `json:"shareholder_id"`
	FullName        string    `json:"full_name"`
	ShareholderType string    `json:"shareholder_type"`
	Nationality     *string   `json:"nationality,omitempty"`
	UBOPercentage   *string   `json:"ubo_percentage,omitempty"`
}

// UBOReportResponse wraps the UBO report data for the API.
type UBOReportResponse struct {
	OrgID       string     `json:"org_id"`
	GeneratedAt time.Time  `json:"generated_at"`
	Entries     []UBOEntry `json:"entries"`
	TotalUBOs   int        `json:"total_ubos"`
}

// AnnualReturnData holds the data needed to draft an annual return filing.
type AnnualReturnData struct {
	OrgName           string            `json:"org_name"`
	BRELANumber       *string           `json:"brela_number,omitempty"`
	IncorporationDate *string           `json:"incorporation_date,omitempty"`
	ShareCapital      *string           `json:"share_capital,omitempty"`
	Currency          string            `json:"currency"`
	Directors         []DirectorEntry   `json:"directors"`
	Shareholders      []ShareholderEntry `json:"shareholders"`
	GeneratedAt       time.Time         `json:"generated_at"`
}

// DirectorEntry is a simplified director record for annual return drafting.
type DirectorEntry struct {
	FullName        string  `json:"full_name"`
	DirectorType    string  `json:"director_type"`
	AppointmentDate string  `json:"appointment_date"`
	Status          string  `json:"status"`
}

// ShareholderEntry is a simplified shareholder record for annual return drafting.
type ShareholderEntry struct {
	FullName        string  `json:"full_name"`
	ShareholderType string  `json:"shareholder_type"`
	IsUBO           bool    `json:"is_ubo"`
	UBOPercentage   *string `json:"ubo_percentage,omitempty"`
}

// DueDiligenceExport holds all compliance-related documents for export.
type DueDiligenceExport struct {
	OrgID       string                `json:"org_id"`
	GeneratedAt time.Time             `json:"generated_at"`
	Documents   []DueDiligenceDocument `json:"documents"`
}

// DueDiligenceDocument is a document entry in the due diligence export.
type DueDiligenceDocument struct {
	DocumentID   uuid.UUID `json:"document_id"`
	DocumentType string    `json:"document_type"`
	Title        string    `json:"title"`
	FilePath     string    `json:"file_path"`
	MimeType     *string   `json:"mime_type,omitempty"`
	IsVerified   bool      `json:"is_verified"`
	CreatedAt    time.Time `json:"created_at"`
}

package admin

import "time"

// --- Onboarding pipeline stages ---

const (
	StageCollection   = "collection"
	StageDigitization = "digitization"
	StageVerification = "verification"
	StageLive         = "live"
)

// ValidStages lists all valid onboarding pipeline stages.
var ValidStages = []string{StageCollection, StageDigitization, StageVerification, StageLive}

// --- Domain entities ---

// OnboardingCase represents a company moving through the onboarding pipeline.
type OnboardingCase struct {
	ID           string    `json:"id"`
	OrgID        string    `json:"org_id"`
	OrgName      string    `json:"org_name"`
	Stage        string    `json:"stage"`
	AssignedTo   *string   `json:"assigned_to,omitempty"`
	AssignedName *string   `json:"assigned_name,omitempty"`
	Notes        *string   `json:"notes,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TaxRateConfig holds the configurable tax rates for stamp duty and CGT.
type TaxRateConfig struct {
	StampDutyRate       float64 `json:"stamp_duty_rate"`
	CGTResidentRate     float64 `json:"cgt_resident_rate"`
	CGTNonResidentRate  float64 `json:"cgt_non_resident_rate"`
}

// VerificationData aggregates all data needed for the side-by-side verifier.
type VerificationData struct {
	Organization OrganizationInfo    `json:"organization"`
	Documents    []VerificationDoc   `json:"documents"`
	BRELAData    *BRELAInfo          `json:"brela_data"`
}

// OrganizationInfo holds org details relevant to verification.
type OrganizationInfo struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	BRELANumber       *string `json:"brela_number,omitempty"`
	IncorporationDate *string `json:"incorporation_date,omitempty"`
	ShareCapital      *string `json:"share_capital,omitempty"`
	Currency          string  `json:"currency"`
	Status            string  `json:"status"`
}

// VerificationDoc represents a document attached to the org being verified.
type VerificationDoc struct {
	ID           string  `json:"id"`
	DocumentType string  `json:"document_type"`
	Title        string  `json:"title"`
	FilePath     string  `json:"file_path"`
	MimeType     *string `json:"mime_type,omitempty"`
}

// BRELAInfo holds registration data fetched from BRELA (or cached).
type BRELAInfo struct {
	CompanyName       string  `json:"company_name"`
	RegistrationNumber string `json:"registration_number"`
	IncorporationDate *string `json:"incorporation_date,omitempty"`
	Status            string  `json:"status"`
	ShareCapital      *string `json:"share_capital,omitempty"`
}

// GePGEntry represents a GePG control number tracker row.
type GePGEntry struct {
	ID            string    `json:"id"`
	ControlNumber string    `json:"control_number"`
	OrgID         string    `json:"org_id"`
	OrgName       string    `json:"org_name"`
	Amount        string    `json:"amount"`
	Currency      string    `json:"currency"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// PipelineBoard is the API response for the kanban board.
type PipelineBoard struct {
	Collection   []OnboardingCase `json:"collection"`
	Digitization []OnboardingCase `json:"digitization"`
	Verification []OnboardingCase `json:"verification"`
	Live         []OnboardingCase `json:"live"`
}

// --- Request types ---

// UpdateStageRequest is the input for moving a case to a new stage.
type UpdateStageRequest struct {
	Stage string `json:"stage" validate:"required,oneof=collection digitization verification live"`
}

// AssignCaseRequest is the input for assigning a case to an internal user.
type AssignCaseRequest struct {
	AssignedTo string `json:"assigned_to" validate:"required,uuid"`
}

// UpdateTaxRatesRequest is the input for updating tax rate configuration.
type UpdateTaxRatesRequest struct {
	StampDutyRate      *float64 `json:"stamp_duty_rate" validate:"omitempty,gte=0"`
	CGTResidentRate    *float64 `json:"cgt_resident_rate" validate:"omitempty,gte=0"`
	CGTNonResidentRate *float64 `json:"cgt_non_resident_rate" validate:"omitempty,gte=0"`
}

// SendWhatsAppRequest is the input for sending a WhatsApp notification.
type SendWhatsAppRequest struct {
	Phone   string `json:"phone" validate:"required"`
	Message string `json:"message" validate:"required,min=1,max=4096"`
}

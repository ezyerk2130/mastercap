package compliance

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// BRELA (Business Registrations and Licensing Agency) ORS integration for Tanzania.
// This is a stub implementation. The real integration requires:
// - Access to the BRELA Online Registration System (ORS) API
// - Authentication credentials issued by BRELA
// - Handling of BRELA-specific response formats

// Sentinel errors for BRELA operations.
var (
	ErrBRELAUnavailable    = errors.New("brela: service unavailable")
	ErrBRELANotFound       = errors.New("brela: company not found")
	ErrBRELAInvalidNumber  = errors.New("brela: invalid registration number")
)

// CompanyDetails holds company information retrieved from BRELA.
type CompanyDetails struct {
	BRELANumber       string    `json:"brela_number"`
	CompanyName       string    `json:"company_name"`
	RegistrationDate  *string   `json:"registration_date,omitempty"`
	CompanyType       string    `json:"company_type"`
	Status            string    `json:"status"`
	RegisteredAddress *string   `json:"registered_address,omitempty"`
	LastFilingDate    *string   `json:"last_filing_date,omitempty"`
	RetrievedAt       time.Time `json:"retrieved_at"`
}

// RegistrationStatus holds the registration status of a company at BRELA.
type RegistrationStatus struct {
	BRELANumber      string `json:"brela_number"`
	IsRegistered     bool   `json:"is_registered"`
	IsCompliant      bool   `json:"is_compliant"`
	AnnualReturnDue  *string `json:"annual_return_due,omitempty"`
	LastAnnualReturn *string `json:"last_annual_return,omitempty"`
	Status           string `json:"status"` // active | struck_off | dissolved | dormant
}

// BRELAConfig holds the configuration for the BRELA client.
type BRELAConfig struct {
	APIURL   string
	APIKey   string
}

// BRELAClient provides methods for interacting with the BRELA ORS system.
type BRELAClient struct {
	config BRELAConfig
}

// NewBRELAClient creates a new BRELA client with the given configuration.
func NewBRELAClient(cfg BRELAConfig) *BRELAClient {
	return &BRELAClient{config: cfg}
}

// FetchCompanyDetails retrieves company information from the BRELA ORS.
//
// This stub returns placeholder data. The real implementation would call
// the BRELA ORS API to fetch current company registration details.
func (b *BRELAClient) FetchCompanyDetails(ctx context.Context, brelaNumber string) (CompanyDetails, error) {
	if brelaNumber == "" {
		return CompanyDetails{}, fmt.Errorf("%w: BRELA number is required", ErrBRELAInvalidNumber)
	}

	// Stub: return placeholder company details.
	// Real implementation would:
	//   GET {APIURL}/api/companies/{brelaNumber}
	//   with appropriate authentication headers
	return CompanyDetails{
		BRELANumber:  brelaNumber,
		CompanyName:  "Company details not yet available (stub)",
		CompanyType:  "private_limited",
		Status:       "unknown",
		RetrievedAt:  time.Now(),
	}, nil
}

// CheckRegistrationStatus queries BRELA for the registration and compliance
// status of a company.
//
// This stub returns a default "unknown" status. The real implementation
// would query BRELA for current filing status and compliance information.
func (b *BRELAClient) CheckRegistrationStatus(ctx context.Context, brelaNumber string) (RegistrationStatus, error) {
	if brelaNumber == "" {
		return RegistrationStatus{}, fmt.Errorf("%w: BRELA number is required", ErrBRELAInvalidNumber)
	}

	// Stub: return unknown status.
	// Real implementation would query BRELA ORS for:
	//   - Current registration status
	//   - Annual return filing dates
	//   - Compliance standing
	return RegistrationStatus{
		BRELANumber:  brelaNumber,
		IsRegistered: false,
		IsCompliant:  false,
		Status:       "unknown",
	}, nil
}

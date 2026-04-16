package compliance

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// GePG (Government Electronic Payment Gateway) integration for Tanzania.
// This is a stub implementation. The real integration requires:
// - SOAP/REST API calls to the GePG system
// - Digital signature verification
// - Callback endpoint for payment notifications

// Sentinel errors for GePG operations.
var (
	ErrGePGUnavailable       = errors.New("gepg: service unavailable")
	ErrGePGInvalidAmount     = errors.New("gepg: invalid payment amount")
	ErrGePGControlNotFound   = errors.New("gepg: control number not found")
	ErrGePGPaymentNotFound   = errors.New("gepg: payment not found")
)

// PaymentStatus represents the current state of a GePG payment.
type PaymentStatus struct {
	ControlNumber string    `json:"control_number"`
	Status        string    `json:"status"` // pending | paid | failed | expired
	PaidAmount    *float64  `json:"paid_amount,omitempty"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
	ReceiptNumber *string   `json:"receipt_number,omitempty"`
}

// GePGConfig holds the configuration for the GePG client.
type GePGConfig struct {
	APIURL    string
	ServiceID string
	SPCode    string
}

// GePGClient provides methods for interacting with the GePG payment gateway.
type GePGClient struct {
	config GePGConfig
}

// NewGePGClient creates a new GePG client with the given configuration.
func NewGePGClient(cfg GePGConfig) *GePGClient {
	return &GePGClient{config: cfg}
}

// GenerateControlNumber requests a new GePG control number for a payment.
// In production, this sends a bill to GePG and receives a control number
// that the payer uses at any bank to make the payment.
//
// This stub returns a formatted control number for development and testing.
func (g *GePGClient) GenerateControlNumber(ctx context.Context, amount float64, currency, description string) (string, error) {
	if amount <= 0 {
		return "", fmt.Errorf("%w: amount must be positive, got %f", ErrGePGInvalidAmount, amount)
	}
	if currency == "" {
		return "", fmt.Errorf("%w: currency is required", ErrGePGInvalidAmount)
	}

	// Stub: generate a deterministic control number based on timestamp.
	// Real implementation would call the GePG API:
	//   POST {APIURL}/api/bill/sigqrequest
	//   with signed XML payload containing amount, SP code, service ID, etc.
	controlNumber := fmt.Sprintf("99%s%06d",
		g.config.SPCode,
		time.Now().UnixNano()%1000000,
	)

	return controlNumber, nil
}

// CheckPaymentStatus queries the GePG system for the current status of a payment.
//
// This stub always returns a "pending" status. The real implementation
// would query GePG or check the local payment callback log.
func (g *GePGClient) CheckPaymentStatus(ctx context.Context, controlNumber string) (PaymentStatus, error) {
	if controlNumber == "" {
		return PaymentStatus{}, fmt.Errorf("%w: control number is required", ErrGePGControlNotFound)
	}

	// Stub: return pending status.
	// Real implementation would either:
	//   1. Query GePG reconciliation API, or
	//   2. Look up the local callback log (GePG sends payment notifications via callback)
	return PaymentStatus{
		ControlNumber: controlNumber,
		Status:        "pending",
	}, nil
}

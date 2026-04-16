package admin

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/mastercap/backend/internal/platform"
)

// VerificationService provides verification-related operations.
type VerificationService struct{}

// NewVerificationService creates a new VerificationService.
func NewVerificationService() *VerificationService {
	return &VerificationService{}
}

// GetVerificationData fetches all data needed for side-by-side verification of an org.
func (vs *VerificationService) GetVerificationData(ctx context.Context, tx pgx.Tx, orgID string) (*VerificationData, error) {
	// Fetch organization details.
	var org OrganizationInfo
	err := tx.QueryRow(ctx,
		`SELECT id, name, brela_number, incorporation_date, share_capital, currency, status
		 FROM organizations
		 WHERE id = $1`, orgID,
	).Scan(&org.ID, &org.Name, &org.BRELANumber, &org.IncorporationDate, &org.ShareCapital, &org.Currency, &org.Status)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("organization %s not found", orgID)
		}
		return nil, fmt.Errorf("fetch organization: %w", err)
	}

	// Fetch documents linked to this org.
	docRows, err := tx.Query(ctx,
		`SELECT id, document_type, title, file_path, mime_type
		 FROM documents
		 WHERE org_id = $1
		 ORDER BY created_at DESC`, orgID)
	if err != nil {
		return nil, fmt.Errorf("fetch documents: %w", err)
	}
	defer docRows.Close()

	var docs []VerificationDoc
	for docRows.Next() {
		var d VerificationDoc
		if err := docRows.Scan(&d.ID, &d.DocumentType, &d.Title, &d.FilePath, &d.MimeType); err != nil {
			return nil, fmt.Errorf("scan document: %w", err)
		}
		docs = append(docs, d)
	}
	if err := docRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate documents: %w", err)
	}
	if docs == nil {
		docs = []VerificationDoc{}
	}

	// Fetch BRELA data if available (stored in brela_registrations table).
	var brela *BRELAInfo
	var b BRELAInfo
	err = tx.QueryRow(ctx,
		`SELECT company_name, registration_number, incorporation_date, status, share_capital
		 FROM brela_registrations
		 WHERE org_id = $1
		 LIMIT 1`, orgID,
	).Scan(&b.CompanyName, &b.RegistrationNumber, &b.IncorporationDate, &b.Status, &b.ShareCapital)
	if err == nil {
		brela = &b
	} else if err != pgx.ErrNoRows {
		return nil, fmt.Errorf("fetch BRELA data: %w", err)
	}

	return &VerificationData{
		Organization: org,
		Documents:    docs,
		BRELAData:    brela,
	}, nil
}

// ApproveOrg marks an organization as verified, moves its onboarding case to "live",
// and writes an audit log entry.
func (vs *VerificationService) ApproveOrg(ctx context.Context, tx pgx.Tx, userID, orgID string) error {
	// Update organization status to "active".
	tag, err := tx.Exec(ctx,
		`UPDATE organizations SET status = 'active', updated_at = NOW() WHERE id = $1`,
		orgID)
	if err != nil {
		return fmt.Errorf("approve org: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("organization %s not found", orgID)
	}

	// Move the onboarding case to "live".
	_, err = tx.Exec(ctx,
		`UPDATE onboarding_cases SET stage = $1, updated_at = NOW() WHERE org_id = $2`,
		StageLive, orgID)
	if err != nil {
		return fmt.Errorf("move case to live: %w", err)
	}

	// Write audit log.
	platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
		OrgID:      orgID,
		UserID:     userID,
		Action:     "approve",
		EntityType: "organization",
		EntityID:   orgID,
		NewValues:  map[string]string{"status": "active", "onboarding_stage": StageLive},
	})

	return nil
}

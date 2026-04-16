package platform

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
)

// AuditEntry represents an immutable audit log record.
type AuditEntry struct {
	OrgID      string
	UserID     string
	Action     string // create | update | delete | view | approve | reject
	EntityType string
	EntityID   string
	OldValues  interface{}
	NewValues  interface{}
	IPAddress  string
	UserAgent  string
}

// WriteAuditLog appends an entry to the audit_log table.
// This MUST be called within an existing transaction to ensure atomicity
// with the operation being audited.
func WriteAuditLog(ctx context.Context, tx pgx.Tx, entry AuditEntry) {
	oldJSON, err := marshalNullable(entry.OldValues)
	if err != nil {
		log.Error().Err(err).Msg("audit: failed to marshal old_values")
		return
	}

	newJSON, err := marshalNullable(entry.NewValues)
	if err != nil {
		log.Error().Err(err).Msg("audit: failed to marshal new_values")
		return
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO audit_log (org_id, user_id, action, entity_type, entity_id, old_values, new_values, ip_address, user_agent)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		nilIfEmpty(entry.OrgID),
		nilIfEmpty(entry.UserID),
		entry.Action,
		entry.EntityType,
		nilIfEmpty(entry.EntityID),
		oldJSON,
		newJSON,
		entry.IPAddress,
		entry.UserAgent,
	)
	if err != nil {
		log.Error().Err(err).
			Str("action", entry.Action).
			Str("entity_type", entry.EntityType).
			Str("entity_id", entry.EntityID).
			Msg("audit: failed to write audit log")
	}
}

func marshalNullable(v interface{}) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	return json.Marshal(v)
}

func nilIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

package jobs

import (
	"context"
	"fmt"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/modules/compliance"
	"github.com/mastercap/backend/internal/platform"
)

// GePGPoller checks the status of pending GePG payments and updates records
// when payments are confirmed.
type GePGPoller struct {
	pool *pgxpool.Pool
	cfg  *config.Config
}

// NewGePGPoller creates a new GePGPoller.
func NewGePGPoller(pool *pgxpool.Pool, cfg *config.Config) *GePGPoller {
	return &GePGPoller{pool: pool, cfg: cfg}
}

// Handle is invoked by Asynq when a gepg:poll task fires.
func (p *GePGPoller) Handle(ctx context.Context, t *asynq.Task) error {
	log.Info().Str("type", t.Type()).Msg("gepg poll: job started")

	// 1. Query all pending GePG payments (cross-tenant).
	type pendingPayment struct {
		ID            string
		OrgID         string
		ControlNumber string
		TransactionID *string // optional link to share_transactions
	}

	payments, err := platform.WithUnscopedResult(ctx, p.pool, func(tx pgx.Tx) ([]pendingPayment, error) {
		rows, err := tx.Query(ctx,
			`SELECT gp.id::TEXT, gp.org_id::TEXT, gp.control_number, gp.transaction_id::TEXT
			 FROM gepg_payments gp
			 WHERE gp.status = 'pending'
			 ORDER BY gp.created_at ASC`)
		if err != nil {
			return nil, fmt.Errorf("gepg poll: query pending payments: %w", err)
		}
		defer rows.Close()

		var results []pendingPayment
		for rows.Next() {
			var pp pendingPayment
			if err := rows.Scan(&pp.ID, &pp.OrgID, &pp.ControlNumber, &pp.TransactionID); err != nil {
				return nil, fmt.Errorf("gepg poll: scan payment: %w", err)
			}
			results = append(results, pp)
		}
		return results, rows.Err()
	})
	if err != nil {
		return fmt.Errorf("gepg poll: fetch pending payments: %w", err)
	}

	log.Info().Int("pending_count", len(payments)).Msg("gepg poll: found pending payments")

	if len(payments) == 0 {
		return nil
	}

	// 2. Initialize GePG client.
	gepgClient := compliance.NewGePGClient(compliance.GePGConfig{
		APIURL:    p.cfg.GePGAPIURL,
		ServiceID: p.cfg.GePGServiceID,
		SPCode:    p.cfg.GePGSPCode,
	})

	var statusChanges int

	// 3. For each pending payment, check its status via the GePG API.
	for _, payment := range payments {
		lg := log.With().
			Str("payment_id", payment.ID).
			Str("control_number", payment.ControlNumber).
			Str("org_id", payment.OrgID).
			Logger()

		status, err := gepgClient.CheckPaymentStatus(ctx, payment.ControlNumber)
		if err != nil {
			lg.Error().Err(err).Msg("gepg poll: check payment status failed, skipping")
			continue
		}

		// Skip if status hasn't changed from pending.
		if status.Status == "pending" {
			continue
		}

		lg.Info().Str("new_status", status.Status).Msg("gepg poll: payment status changed")
		statusChanges++

		// 4. Update the payment record and related share transaction in a tenant-scoped tx.
		if err := platform.WithTx(ctx, p.pool, payment.OrgID, func(tx pgx.Tx) error {
			// Update gepg_payments record.
			_, err := tx.Exec(ctx,
				`UPDATE gepg_payments
				 SET status = $2, paid_amount = $3, paid_at = $4, receipt_number = $5
				 WHERE id = $1`,
				payment.ID, status.Status, status.PaidAmount, status.PaidAt, status.ReceiptNumber,
			)
			if err != nil {
				return fmt.Errorf("gepg poll: update payment %s: %w", payment.ID, err)
			}

			// If payment is confirmed as 'paid' and linked to a share transaction,
			// mark stamp duty as paid on the transaction.
			if status.Status == "paid" && payment.TransactionID != nil {
				tag, err := tx.Exec(ctx,
					`UPDATE share_transactions SET stamp_duty_paid = true WHERE id = $1`,
					*payment.TransactionID,
				)
				if err != nil {
					return fmt.Errorf("gepg poll: update stamp_duty_paid for transaction %s: %w", *payment.TransactionID, err)
				}
				if tag.RowsAffected() > 0 {
					lg.Info().Str("transaction_id", *payment.TransactionID).Msg("gepg poll: stamp duty marked as paid")
				}
			}

			// Write audit log for the status change.
			platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
				OrgID:      payment.OrgID,
				Action:     "update",
				EntityType: "gepg_payment",
				EntityID:   payment.ID,
				OldValues:  map[string]interface{}{"status": "pending"},
				NewValues: map[string]interface{}{
					"status":         status.Status,
					"paid_amount":    status.PaidAmount,
					"paid_at":        status.PaidAt,
					"receipt_number": status.ReceiptNumber,
				},
			})

			return nil
		}); err != nil {
			lg.Error().Err(err).Msg("gepg poll: persist status change failed")
			continue
		}
	}

	log.Info().
		Int("checked", len(payments)).
		Int("status_changes", statusChanges).
		Msgf("gepg poll: checked %d payments, %d status changes", len(payments), statusChanges)

	return nil
}

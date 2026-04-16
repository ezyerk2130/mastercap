package jobs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/rs/zerolog/log"

	"github.com/mastercap/backend/config"
	"github.com/mastercap/backend/internal/platform"
)

// PDFGeneratePayload is the task payload for a PDF generation job.
type PDFGeneratePayload struct {
	TemplateType string `json:"template_type"` // share_certificate | resolution | form_14b | grant_letter
	EntityID     string `json:"entity_id"`
	TenantID     string `json:"tenant_id"`
	Language     string `json:"language"` // en | sw
}

// PDFGenerator renders HTML documents from templates and stores them in MinIO.
type PDFGenerator struct {
	pool *pgxpool.Pool
	cfg  *config.Config
}

// NewPDFGenerator creates a new PDFGenerator.
func NewPDFGenerator(pool *pgxpool.Pool, cfg *config.Config) *PDFGenerator {
	return &PDFGenerator{pool: pool, cfg: cfg}
}

// Handle is invoked by Asynq when a pdf:generate task fires.
func (g *PDFGenerator) Handle(ctx context.Context, t *asynq.Task) error {
	var payload PDFGeneratePayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("pdf: unmarshal payload: %w", err)
	}

	if payload.Language == "" {
		payload.Language = "en"
	}

	lg := log.With().
		Str("template_type", payload.TemplateType).
		Str("entity_id", payload.EntityID).
		Str("tenant_id", payload.TenantID).
		Str("language", payload.Language).
		Logger()

	lg.Info().Msg("pdf: generation job started")

	// Generate HTML based on template type.
	var html string
	var docTitle string
	var err error

	switch payload.TemplateType {
	case "share_certificate":
		html, docTitle, err = g.generateShareCertificate(ctx, payload)
	case "resolution":
		html, docTitle, err = g.generateResolution(ctx, payload)
	case "form_14b":
		html, docTitle, err = g.generateForm14B(ctx, payload)
	case "grant_letter":
		html, docTitle, err = g.generateGrantLetter(ctx, payload)
	default:
		return fmt.Errorf("pdf: unsupported template type %q", payload.TemplateType)
	}
	if err != nil {
		return fmt.Errorf("pdf: generate %s: %w", payload.TemplateType, err)
	}

	// Upload the generated HTML to MinIO.
	minioClient, err := minio.New(g.cfg.MinIOEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(g.cfg.MinIORootUser, g.cfg.MinIORootPass, ""),
		Secure: false,
	})
	if err != nil {
		return fmt.Errorf("pdf: create minio client: %w", err)
	}

	fileUUID := uuid.New().String()
	objectKey := fmt.Sprintf("%s/%s/%s.html", payload.TenantID, payload.TemplateType, fileUUID)
	htmlBytes := []byte(html)

	_, err = minioClient.PutObject(ctx, g.cfg.MinIOBucketDocs, objectKey,
		bytes.NewReader(htmlBytes), int64(len(htmlBytes)),
		minio.PutObjectOptions{ContentType: "text/html"})
	if err != nil {
		return fmt.Errorf("pdf: upload to minio: %w", err)
	}

	// Create a document record in the DB.
	if err := platform.WithTx(ctx, g.pool, payload.TenantID, func(tx pgx.Tx) error {
		mimeType := "text/html"
		fileSize := int64(len(htmlBytes))
		linkedEntityType := payload.TemplateType
		entityUUID, parseErr := uuid.Parse(payload.EntityID)
		if parseErr != nil {
			return fmt.Errorf("pdf: invalid entity_id: %w", parseErr)
		}

		var docID uuid.UUID
		err := tx.QueryRow(ctx,
			`INSERT INTO documents (org_id, document_type, title, file_path, file_size_bytes, mime_type, linked_entity_type, linked_entity_id)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			 RETURNING id`,
			payload.TenantID, payload.TemplateType, docTitle, objectKey,
			fileSize, mimeType, linkedEntityType, entityUUID,
		).Scan(&docID)
		if err != nil {
			return fmt.Errorf("pdf: create document record: %w", err)
		}

		platform.WriteAuditLog(ctx, tx, platform.AuditEntry{
			OrgID:      payload.TenantID,
			Action:     "create",
			EntityType: "document",
			EntityID:   docID.String(),
			NewValues: map[string]interface{}{
				"template_type": payload.TemplateType,
				"entity_id":     payload.EntityID,
				"language":      payload.Language,
				"file_path":     objectKey,
			},
		})

		return nil
	}); err != nil {
		return fmt.Errorf("pdf: persist document: %w", err)
	}

	lg.Info().Str("object_key", objectKey).Msg("pdf: generation job completed")
	return nil
}

// --- Template generators ---

func (g *PDFGenerator) generateShareCertificate(ctx context.Context, p PDFGeneratePayload) (string, string, error) {
	type certData struct {
		OrgName         string
		ShareholderName string
		ShareClass      string
		NumShares       int
		TransactionDate string
		CertNumber      string
	}

	data, err := platform.WithTxResult(ctx, g.pool, p.TenantID, func(tx pgx.Tx) (certData, error) {
		var d certData
		err := tx.QueryRow(ctx,
			`SELECT o.name, s.full_name, st.share_class, st.num_shares, st.transaction_date::TEXT, st.id::TEXT
			 FROM share_transactions st
			 JOIN shareholders s ON s.id = st.shareholder_id
			 JOIN organizations o ON o.id = st.org_id
			 WHERE st.id = $1`, p.EntityID,
		).Scan(&d.OrgName, &d.ShareholderName, &d.ShareClass, &d.NumShares, &d.TransactionDate, &d.CertNumber)
		if err != nil {
			return d, fmt.Errorf("fetch share certificate data: %w", err)
		}
		return d, nil
	})
	if err != nil {
		return "", "", err
	}

	title := fmt.Sprintf("Share Certificate - %s", data.ShareholderName)
	heading := "Share Certificate"
	if p.Language == "sw" {
		heading = "Cheti cha Hisa"
		title = fmt.Sprintf("Cheti cha Hisa - %s", data.ShareholderName)
	}

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="%s">
<head><meta charset="UTF-8"><title>%s</title>
<style>body{font-family:serif;margin:40px;} h1{text-align:center;} .field{margin:12px 0;} .label{font-weight:bold;}</style>
</head>
<body>
<h1>%s</h1>
<p style="text-align:center;">%s</p>
<hr>
<div class="field"><span class="label">Certificate No:</span> %s</div>
<div class="field"><span class="label">Shareholder:</span> %s</div>
<div class="field"><span class="label">Share Class:</span> %s</div>
<div class="field"><span class="label">Number of Shares:</span> %d</div>
<div class="field"><span class="label">Date:</span> %s</div>
<br><br>
<p>This certifies that the above-named is the registered holder of the shares described.</p>
<p style="margin-top:60px;">____________________<br>Director Signature</p>
<p style="font-size:0.8em;color:#888;">Generated by MasterCap on %s</p>
</body></html>`,
		p.Language, title, heading, data.OrgName,
		data.CertNumber, data.ShareholderName, data.ShareClass,
		data.NumShares, data.TransactionDate, time.Now().Format("2006-01-02"))

	return html, title, nil
}

func (g *PDFGenerator) generateResolution(ctx context.Context, p PDFGeneratePayload) (string, string, error) {
	type resData struct {
		OrgName        string
		ResolutionType string
		Title          string
		Body           string
		PassedAt       string
	}

	data, err := platform.WithTxResult(ctx, g.pool, p.TenantID, func(tx pgx.Tx) (resData, error) {
		var d resData
		err := tx.QueryRow(ctx,
			`SELECT o.name, r.resolution_type, r.title, r.body, r.passed_at::TEXT
			 FROM resolutions r
			 JOIN organizations o ON o.id = r.org_id
			 WHERE r.id = $1`, p.EntityID,
		).Scan(&d.OrgName, &d.ResolutionType, &d.Title, &d.Body, &d.PassedAt)
		if err != nil {
			return d, fmt.Errorf("fetch resolution data: %w", err)
		}
		return d, nil
	})
	if err != nil {
		return "", "", err
	}

	docTitle := fmt.Sprintf("Resolution - %s", data.Title)
	heading := "Board Resolution"
	if p.Language == "sw" {
		heading = "Azimio la Bodi"
		docTitle = fmt.Sprintf("Azimio - %s", data.Title)
	}

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="%s">
<head><meta charset="UTF-8"><title>%s</title>
<style>body{font-family:serif;margin:40px;} h1{text-align:center;} .field{margin:12px 0;} .label{font-weight:bold;}</style>
</head>
<body>
<h1>%s</h1>
<p style="text-align:center;">%s</p>
<hr>
<div class="field"><span class="label">Type:</span> %s</div>
<div class="field"><span class="label">Title:</span> %s</div>
<div class="field"><span class="label">Passed on:</span> %s</div>
<div style="margin-top:20px;white-space:pre-wrap;">%s</div>
<br><br>
<p style="margin-top:60px;">____________________<br>Chairperson</p>
<p style="font-size:0.8em;color:#888;">Generated by MasterCap on %s</p>
</body></html>`,
		p.Language, docTitle, heading, data.OrgName,
		data.ResolutionType, data.Title, data.PassedAt, data.Body,
		time.Now().Format("2006-01-02"))

	return html, docTitle, nil
}

func (g *PDFGenerator) generateForm14B(ctx context.Context, p PDFGeneratePayload) (string, string, error) {
	type uboEntry struct {
		FullName        string
		ShareholderType string
		UBOPercentage   *string
	}

	type form14BData struct {
		OrgName      string
		BRELANumber  *string
		ShareCapital *string
		Currency     string
		UBOs         []uboEntry
	}

	data, err := platform.WithTxResult(ctx, g.pool, p.TenantID, func(tx pgx.Tx) (form14BData, error) {
		var d form14BData
		err := tx.QueryRow(ctx,
			`SELECT name, brela_number, share_capital::TEXT, currency
			 FROM organizations WHERE id = $1`, p.TenantID,
		).Scan(&d.OrgName, &d.BRELANumber, &d.ShareCapital, &d.Currency)
		if err != nil {
			return d, fmt.Errorf("fetch org data for form 14b: %w", err)
		}

		rows, err := tx.Query(ctx,
			`SELECT full_name, shareholder_type, ubo_percentage
			 FROM shareholders
			 WHERE org_id = $1 AND is_ubo = true
			 ORDER BY ubo_percentage DESC NULLS LAST`, p.TenantID,
		)
		if err != nil {
			return d, fmt.Errorf("fetch UBO shareholders for form 14b: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var e uboEntry
			if err := rows.Scan(&e.FullName, &e.ShareholderType, &e.UBOPercentage); err != nil {
				return d, fmt.Errorf("scan UBO entry for form 14b: %w", err)
			}
			d.UBOs = append(d.UBOs, e)
		}
		if err := rows.Err(); err != nil {
			return d, fmt.Errorf("iterate UBO entries for form 14b: %w", err)
		}

		return d, nil
	})
	if err != nil {
		return "", "", err
	}

	docTitle := fmt.Sprintf("Form 14B - %s", data.OrgName)
	heading := "Form 14B - Beneficial Ownership Declaration"
	if p.Language == "sw" {
		heading = "Fomu 14B - Tamko la Umiliki wa Faida"
		docTitle = fmt.Sprintf("Fomu 14B - %s", data.OrgName)
	}

	brelaNum := "N/A"
	if data.BRELANumber != nil {
		brelaNum = *data.BRELANumber
	}
	shareCapital := "N/A"
	if data.ShareCapital != nil {
		shareCapital = *data.ShareCapital + " " + data.Currency
	}

	var uboRows strings.Builder
	for i, u := range data.UBOs {
		pct := "N/A"
		if u.UBOPercentage != nil {
			pct = *u.UBOPercentage + "%"
		}
		uboRows.WriteString(fmt.Sprintf(
			"<tr><td>%d</td><td>%s</td><td>%s</td><td>%s</td></tr>\n",
			i+1, u.FullName, u.ShareholderType, pct,
		))
	}

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="%s">
<head><meta charset="UTF-8"><title>%s</title>
<style>body{font-family:serif;margin:40px;} h1{text-align:center;} table{width:100%%;border-collapse:collapse;margin:20px 0;} th,td{border:1px solid #333;padding:8px;text-align:left;} .field{margin:12px 0;} .label{font-weight:bold;}</style>
</head>
<body>
<h1>%s</h1>
<hr>
<div class="field"><span class="label">Company:</span> %s</div>
<div class="field"><span class="label">BRELA Number:</span> %s</div>
<div class="field"><span class="label">Share Capital:</span> %s</div>
<h2>Ultimate Beneficial Owners</h2>
<table>
<thead><tr><th>#</th><th>Name</th><th>Type</th><th>Ownership</th></tr></thead>
<tbody>
%s</tbody>
</table>
<p style="margin-top:40px;">I hereby declare that the above information is true and correct.</p>
<p style="margin-top:60px;">____________________<br>Authorized Signatory</p>
<p style="font-size:0.8em;color:#888;">Generated by MasterCap on %s</p>
</body></html>`,
		p.Language, docTitle, heading,
		data.OrgName, brelaNum, shareCapital,
		uboRows.String(), time.Now().Format("2006-01-02"))

	return html, docTitle, nil
}

func (g *PDFGenerator) generateGrantLetter(ctx context.Context, p PDFGeneratePayload) (string, string, error) {
	type grantData struct {
		OrgName      string
		EmployeeName string
		PlanName     string
		NumOptions   int
		StrikePrice  string
		Currency     string
		GrantDate    string
		VestingStart string
	}

	data, err := platform.WithTxResult(ctx, g.pool, p.TenantID, func(tx pgx.Tx) (grantData, error) {
		var d grantData
		err := tx.QueryRow(ctx,
			`SELECT o.name, e.full_name, ep.plan_name, eg.num_options,
			        eg.strike_price::TEXT, ep.currency, eg.grant_date::TEXT, eg.vesting_start::TEXT
			 FROM esop_grants eg
			 JOIN esop_plans ep ON ep.id = eg.plan_id
			 JOIN employees e ON e.id = eg.employee_id
			 JOIN organizations o ON o.id = eg.org_id
			 WHERE eg.id = $1`, p.EntityID,
		).Scan(&d.OrgName, &d.EmployeeName, &d.PlanName, &d.NumOptions,
			&d.StrikePrice, &d.Currency, &d.GrantDate, &d.VestingStart)
		if err != nil {
			return d, fmt.Errorf("fetch grant letter data: %w", err)
		}
		return d, nil
	})
	if err != nil {
		return "", "", err
	}

	docTitle := fmt.Sprintf("Grant Letter - %s", data.EmployeeName)
	heading := "Employee Stock Option Grant Letter"
	if p.Language == "sw" {
		heading = "Barua ya Tuzo ya Hisa kwa Mfanyakazi"
		docTitle = fmt.Sprintf("Barua ya Tuzo - %s", data.EmployeeName)
	}

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="%s">
<head><meta charset="UTF-8"><title>%s</title>
<style>body{font-family:serif;margin:40px;} h1{text-align:center;} .field{margin:12px 0;} .label{font-weight:bold;}</style>
</head>
<body>
<h1>%s</h1>
<p style="text-align:center;">%s</p>
<hr>
<p>Dear %s,</p>
<p>We are pleased to inform you that you have been granted stock options under the
<strong>%s</strong> plan, subject to the terms and conditions described herein.</p>
<div class="field"><span class="label">Number of Options:</span> %d</div>
<div class="field"><span class="label">Strike Price:</span> %s %s</div>
<div class="field"><span class="label">Grant Date:</span> %s</div>
<div class="field"><span class="label">Vesting Start:</span> %s</div>
<p style="margin-top:30px;">The options will vest according to the schedule defined in the plan document.
Please review the full plan terms and sign below to acknowledge receipt.</p>
<br><br>
<p style="margin-top:60px;">____________________<br>Employee Signature</p>
<p>____________________<br>Director Signature</p>
<p style="font-size:0.8em;color:#888;">Generated by MasterCap on %s</p>
</body></html>`,
		p.Language, docTitle, heading, data.OrgName,
		data.EmployeeName, data.PlanName, data.NumOptions,
		data.StrikePrice, data.Currency, data.GrantDate, data.VestingStart,
		time.Now().Format("2006-01-02"))

	return html, docTitle, nil
}

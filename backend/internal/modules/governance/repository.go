package governance

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mastercap/backend/internal/crypto"
)

var (
	ErrDirectorNotFound   = errors.New("director not found")
	ErrCommitteeNotFound  = errors.New("committee not found")
	ErrResolutionNotFound = errors.New("resolution not found")
)

type Repository struct {
	pool      *pgxpool.Pool
	encryptor *crypto.Encryptor
}

func NewRepository(pool *pgxpool.Pool, encryptor *crypto.Encryptor) *Repository {
	return &Repository{pool: pool, encryptor: encryptor}
}

// --- Directors ---

// ListDirectors returns all directors for the organisation, optionally filtered by status.
func (r *Repository) ListDirectors(ctx context.Context, tx pgx.Tx, orgID string, activeOnly bool) ([]Director, error) {
	query := `SELECT id, org_id, shareholder_id, full_name, director_type, nationality, nida_number,
				appointment_date, resignation_date, status, created_at
			  FROM directors
			  WHERE org_id = $1`
	if activeOnly {
		query += ` AND status = 'active'`
	}
	query += ` ORDER BY appointment_date ASC`

	rows, err := tx.Query(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("list directors: %w", err)
	}
	defer rows.Close()

	var directors []Director
	for rows.Next() {
		var d Director
		var encryptedName string
		var encryptedNationality, encryptedNida *string

		if err := rows.Scan(
			&d.ID, &d.OrgID, &d.ShareholderID, &encryptedName, &d.DirectorType,
			&encryptedNationality, &encryptedNida,
			&d.AppointmentDate, &d.ResignationDate, &d.Status, &d.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan director: %w", err)
		}

		decryptedName, err := r.encryptor.Decrypt(encryptedName)
		if err != nil {
			return nil, fmt.Errorf("decrypt director name: %w", err)
		}
		d.FullName = decryptedName

		d.Nationality, err = r.encryptor.DecryptOptional(encryptedNationality)
		if err != nil {
			return nil, fmt.Errorf("decrypt director nationality: %w", err)
		}

		d.NidaNumber, err = r.encryptor.DecryptOptional(encryptedNida)
		if err != nil {
			return nil, fmt.Errorf("decrypt director nida: %w", err)
		}

		directors = append(directors, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate directors: %w", err)
	}

	return directors, nil
}

// CreateDirector inserts a new director with encrypted PII fields.
func (r *Repository) CreateDirector(ctx context.Context, tx pgx.Tx, orgID string, req CreateDirectorRequest) (*Director, error) {
	encryptedName, err := r.encryptor.Encrypt(req.FullName)
	if err != nil {
		return nil, fmt.Errorf("encrypt director name: %w", err)
	}

	encryptedNationality, err := r.encryptor.EncryptOptional(req.Nationality)
	if err != nil {
		return nil, fmt.Errorf("encrypt director nationality: %w", err)
	}

	encryptedNida, err := r.encryptor.EncryptOptional(req.NidaNumber)
	if err != nil {
		return nil, fmt.Errorf("encrypt director nida: %w", err)
	}

	var shareholderID *uuid.UUID
	if req.ShareholderID != nil {
		parsed, err := uuid.Parse(*req.ShareholderID)
		if err != nil {
			return nil, fmt.Errorf("parse shareholder_id: %w", err)
		}
		shareholderID = &parsed
	}

	var d Director
	err = tx.QueryRow(ctx,
		`INSERT INTO directors (org_id, shareholder_id, full_name, director_type, nationality, nida_number, appointment_date, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, 'active')
		 RETURNING id, org_id, shareholder_id, director_type, appointment_date, resignation_date, status, created_at`,
		orgID, shareholderID, encryptedName, req.DirectorType,
		encryptedNationality, encryptedNida, req.AppointmentDate,
	).Scan(
		&d.ID, &d.OrgID, &d.ShareholderID, &d.DirectorType,
		&d.AppointmentDate, &d.ResignationDate, &d.Status, &d.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create director: %w", err)
	}

	// Return decrypted values in the response
	d.FullName = req.FullName
	d.Nationality = req.Nationality
	d.NidaNumber = req.NidaNumber

	return &d, nil
}

// ResignDirector marks a director as resigned.
func (r *Repository) ResignDirector(ctx context.Context, tx pgx.Tx, directorID, resignationDate string) error {
	tag, err := tx.Exec(ctx,
		`UPDATE directors SET status = 'resigned', resignation_date = $2 WHERE id = $1 AND status = 'active'`,
		directorID, resignationDate,
	)
	if err != nil {
		return fmt.Errorf("resign director: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrDirectorNotFound
	}
	return nil
}

// --- Committees ---

// ListCommittees returns all committees for the organisation.
func (r *Repository) ListCommittees(ctx context.Context, tx pgx.Tx, orgID string) ([]Committee, error) {
	rows, err := tx.Query(ctx,
		`SELECT id, org_id, name, description, created_at
		 FROM committees
		 WHERE org_id = $1
		 ORDER BY name ASC`, orgID)
	if err != nil {
		return nil, fmt.Errorf("list committees: %w", err)
	}
	defer rows.Close()

	var committees []Committee
	for rows.Next() {
		var cm Committee
		if err := rows.Scan(&cm.ID, &cm.OrgID, &cm.Name, &cm.Description, &cm.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan committee: %w", err)
		}
		committees = append(committees, cm)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate committees: %w", err)
	}

	return committees, nil
}

// CreateCommittee inserts a new committee.
func (r *Repository) CreateCommittee(ctx context.Context, tx pgx.Tx, orgID string, req CreateCommitteeRequest) (*Committee, error) {
	var cm Committee
	err := tx.QueryRow(ctx,
		`INSERT INTO committees (org_id, name, description)
		 VALUES ($1, $2, $3)
		 RETURNING id, org_id, name, description, created_at`,
		orgID, req.Name, req.Description,
	).Scan(&cm.ID, &cm.OrgID, &cm.Name, &cm.Description, &cm.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create committee: %w", err)
	}
	return &cm, nil
}

// AddCommitteeMember adds a director to a committee.
func (r *Repository) AddCommitteeMember(ctx context.Context, tx pgx.Tx, committeeID string, req AddCommitteeMemberRequest) (*CommitteeMember, error) {
	directorID, err := uuid.Parse(req.DirectorID)
	if err != nil {
		return nil, fmt.Errorf("parse director_id: %w", err)
	}

	cmID, err := uuid.Parse(committeeID)
	if err != nil {
		return nil, fmt.Errorf("parse committee_id: %w", err)
	}

	var m CommitteeMember
	err = tx.QueryRow(ctx,
		`INSERT INTO committee_members (committee_id, director_id, role)
		 VALUES ($1, $2, $3)
		 RETURNING id, committee_id, director_id, role, joined_at, left_at`,
		cmID, directorID, req.Role,
	).Scan(&m.ID, &m.CommitteeID, &m.DirectorID, &m.Role, &m.JoinedAt, &m.LeftAt)
	if err != nil {
		return nil, fmt.Errorf("add committee member: %w", err)
	}
	return &m, nil
}

// ListCommitteeMembers returns all active members of a committee.
func (r *Repository) ListCommitteeMembers(ctx context.Context, tx pgx.Tx, committeeID string) ([]CommitteeMember, error) {
	rows, err := tx.Query(ctx,
		`SELECT id, committee_id, director_id, role, joined_at, left_at
		 FROM committee_members
		 WHERE committee_id = $1 AND left_at IS NULL
		 ORDER BY joined_at ASC`, committeeID)
	if err != nil {
		return nil, fmt.Errorf("list committee members: %w", err)
	}
	defer rows.Close()

	var members []CommitteeMember
	for rows.Next() {
		var m CommitteeMember
		if err := rows.Scan(&m.ID, &m.CommitteeID, &m.DirectorID, &m.Role, &m.JoinedAt, &m.LeftAt); err != nil {
			return nil, fmt.Errorf("scan committee member: %w", err)
		}
		members = append(members, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate committee members: %w", err)
	}

	return members, nil
}

// --- Resolutions ---

// ListResolutions returns all resolutions for the organisation.
func (r *Repository) ListResolutions(ctx context.Context, tx pgx.Tx, orgID string, limit, offset int) ([]Resolution, error) {
	rows, err := tx.Query(ctx,
		`SELECT id, org_id, resolution_type, title, body_en, body_sw, passed_date::TEXT, status, proposed_by, resolved_at, created_at
		 FROM resolutions
		 WHERE org_id = $1
		 ORDER BY created_at DESC
		 LIMIT $2 OFFSET $3`, orgID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list resolutions: %w", err)
	}
	defer rows.Close()

	var resolutions []Resolution
	for rows.Next() {
		var res Resolution
		if err := rows.Scan(
			&res.ID, &res.OrgID, &res.ResolutionType, &res.Title, &res.BodyEN, &res.BodySW, &res.PassedDate,
			&res.Status, &res.ProposedBy, &res.ResolvedAt, &res.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan resolution: %w", err)
		}
		resolutions = append(resolutions, res)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate resolutions: %w", err)
	}

	return resolutions, nil
}

// CountResolutions returns the total number of resolutions for an org.
func (r *Repository) CountResolutions(ctx context.Context, tx pgx.Tx, orgID string) (int, error) {
	var count int
	err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM resolutions WHERE org_id = $1`, orgID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count resolutions: %w", err)
	}
	return count, nil
}

// CreateResolution inserts a new resolution.
func (r *Repository) CreateResolution(ctx context.Context, tx pgx.Tx, orgID string, proposedBy *uuid.UUID, req CreateResolutionRequest) (*Resolution, error) {
	var res Resolution
	err := tx.QueryRow(ctx,
		`INSERT INTO resolutions (org_id, resolution_type, title, body_en, body_sw, status, proposed_by)
		 VALUES ($1, $2, $3, $4, $5, 'draft', $6)
		 RETURNING id, org_id, resolution_type, title, body_en, body_sw, passed_date::TEXT, status, proposed_by, resolved_at, created_at`,
		orgID, req.ResolutionType, req.Title, req.BodyEN, req.BodySW, proposedBy,
	).Scan(
		&res.ID, &res.OrgID, &res.ResolutionType, &res.Title, &res.BodyEN, &res.BodySW, &res.PassedDate,
		&res.Status, &res.ProposedBy, &res.ResolvedAt, &res.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create resolution: %w", err)
	}
	return &res, nil
}

// UpdateResolutionStatus updates the status of a resolution.
// Terminal statuses (passed, rejected) also set resolved_at.
func (r *Repository) UpdateResolutionStatus(ctx context.Context, tx pgx.Tx, resolutionID, newStatus string) (*Resolution, error) {
	resolvedClause := ""
	if newStatus == "passed" || newStatus == "rejected" {
		resolvedClause = ", resolved_at = NOW()"
	}

	var res Resolution
	err := tx.QueryRow(ctx,
		fmt.Sprintf(
			`UPDATE resolutions SET status = $2%s WHERE id = $1
			 RETURNING id, org_id, resolution_type, title, body_en, body_sw, passed_date::TEXT, status, proposed_by, resolved_at, created_at`,
			resolvedClause,
		),
		resolutionID, newStatus,
	).Scan(
		&res.ID, &res.OrgID, &res.ResolutionType, &res.Title, &res.BodyEN, &res.BodySW, &res.PassedDate,
		&res.Status, &res.ProposedBy, &res.ResolvedAt, &res.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrResolutionNotFound
		}
		return nil, fmt.Errorf("update resolution status: %w", err)
	}
	return &res, nil
}

// GetResolution returns a single resolution by ID.
func (r *Repository) GetResolution(ctx context.Context, tx pgx.Tx, resolutionID string) (*Resolution, error) {
	var res Resolution
	err := tx.QueryRow(ctx,
		`SELECT id, org_id, resolution_type, title, body_en, body_sw, passed_date::TEXT, status, proposed_by, resolved_at, created_at
		 FROM resolutions WHERE id = $1`, resolutionID,
	).Scan(
		&res.ID, &res.OrgID, &res.ResolutionType, &res.Title, &res.BodyEN, &res.BodySW, &res.PassedDate,
		&res.Status, &res.ProposedBy, &res.ResolvedAt, &res.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrResolutionNotFound
		}
		return nil, fmt.Errorf("get resolution: %w", err)
	}
	return &res, nil
}

// --- Governance Tree ---

// GetGovernanceTree builds the hierarchical governance structure:
// shareholders (with ownership %) -> board (directors) -> committees (with members).
func (r *Repository) GetGovernanceTree(ctx context.Context, tx pgx.Tx, orgID string) (*GovernanceTree, error) {
	tree := &GovernanceTree{}

	// 1. Shareholders with aggregate holdings
	shRows, err := tx.Query(ctx,
		`SELECT
			sh.id,
			sh.full_name,
			sh.shareholder_type,
			COALESCE(SUM(
				CASE
					WHEN st.to_shareholder_id = sh.id THEN CAST(st.quantity AS NUMERIC)
					WHEN st.from_shareholder_id = sh.id THEN -CAST(st.quantity AS NUMERIC)
					ELSE 0
				END
			), 0) AS total_shares
		 FROM shareholders sh
		 LEFT JOIN share_transactions st
			ON st.org_id = $1
			AND (st.to_shareholder_id = sh.id OR st.from_shareholder_id = sh.id)
		 WHERE sh.org_id = $1
		 GROUP BY sh.id, sh.full_name, sh.shareholder_type
		 HAVING COALESCE(SUM(
			CASE
				WHEN st.to_shareholder_id = sh.id THEN CAST(st.quantity AS NUMERIC)
				WHEN st.from_shareholder_id = sh.id THEN -CAST(st.quantity AS NUMERIC)
				ELSE 0
			END
		 ), 0) > 0
		 ORDER BY total_shares DESC`, orgID)
	if err != nil {
		return nil, fmt.Errorf("governance tree shareholders: %w", err)
	}
	defer shRows.Close()

	grandTotal := new(big.Float)
	type shEntry struct {
		node   GovernanceShareholderNode
		shares *big.Float
	}
	var shEntries []shEntry

	for shRows.Next() {
		var node GovernanceShareholderNode
		var encryptedName string

		if err := shRows.Scan(&node.ID, &encryptedName, &node.ShareholderType, &node.TotalShares); err != nil {
			return nil, fmt.Errorf("scan governance shareholder: %w", err)
		}

		decryptedName, err := r.encryptor.Decrypt(encryptedName)
		if err != nil {
			return nil, fmt.Errorf("decrypt governance shareholder name: %w", err)
		}
		node.FullName = decryptedName

		shares, _, err := new(big.Float).Parse(node.TotalShares, 10)
		if err != nil {
			return nil, fmt.Errorf("parse governance shareholder shares: %w", err)
		}
		grandTotal.Add(grandTotal, shares)
		shEntries = append(shEntries, shEntry{node: node, shares: shares})
	}
	if err := shRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate governance shareholders: %w", err)
	}

	for _, e := range shEntries {
		if grandTotal.Sign() == 0 {
			e.node.Percentage = "0.00"
		} else {
			pct := new(big.Float).Quo(e.shares, grandTotal)
			pct.Mul(pct, new(big.Float).SetFloat64(100))
			e.node.Percentage = pct.Text('f', 2)
		}
		tree.Shareholders = append(tree.Shareholders, e.node)
	}

	// 2. Active directors
	directors, err := r.ListDirectors(ctx, tx, orgID, true)
	if err != nil {
		return nil, fmt.Errorf("governance tree directors: %w", err)
	}

	directorMap := make(map[uuid.UUID]string)
	for _, d := range directors {
		tree.Board.Directors = append(tree.Board.Directors, GovernanceDirectorNode{
			ID:              d.ID,
			FullName:        d.FullName,
			DirectorType:    d.DirectorType,
			AppointmentDate: d.AppointmentDate,
			Status:          d.Status,
		})
		directorMap[d.ID] = d.FullName
	}

	// 3. Committees with members
	committees, err := r.ListCommittees(ctx, tx, orgID)
	if err != nil {
		return nil, fmt.Errorf("governance tree committees: %w", err)
	}

	for _, cm := range committees {
		node := GovernanceCommitteeNode{
			ID:   cm.ID,
			Name: cm.Name,
		}

		members, err := r.ListCommitteeMembers(ctx, tx, cm.ID.String())
		if err != nil {
			return nil, fmt.Errorf("governance tree committee members for %s: %w", cm.ID, err)
		}

		for _, m := range members {
			dirName := directorMap[m.DirectorID]
			if dirName == "" {
				dirName = "Unknown"
			}
			node.Members = append(node.Members, GovernanceCommitteeMemberNode{
				DirectorID:   m.DirectorID,
				DirectorName: dirName,
				Role:         m.Role,
			})
		}

		tree.Board.Committees = append(tree.Board.Committees, node)
	}

	return tree, nil
}

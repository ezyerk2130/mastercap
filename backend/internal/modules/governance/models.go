package governance

import (
	"time"

	"github.com/google/uuid"
)

// --- Domain entities ---

type Director struct {
	ID              uuid.UUID  `json:"id"`
	OrgID           uuid.UUID  `json:"org_id"`
	ShareholderID   *uuid.UUID `json:"shareholder_id,omitempty"`
	FullName        string     `json:"full_name"`
	DirectorType    string     `json:"director_type"`
	Nationality     *string    `json:"nationality,omitempty"`
	NidaNumber      *string    `json:"nida_number,omitempty"`
	AppointmentDate string     `json:"appointment_date"`
	ResignationDate *string    `json:"resignation_date,omitempty"`
	Status          string     `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
}

type Committee struct {
	ID          uuid.UUID `json:"id"`
	OrgID       uuid.UUID `json:"org_id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type CommitteeMember struct {
	ID          uuid.UUID  `json:"id"`
	CommitteeID uuid.UUID  `json:"committee_id"`
	DirectorID  uuid.UUID  `json:"director_id"`
	Role        string     `json:"role"`
	JoinedAt    time.Time  `json:"joined_at"`
	LeftAt      *time.Time `json:"left_at,omitempty"`
}

type Resolution struct {
	ID             uuid.UUID  `json:"id"`
	OrgID          uuid.UUID  `json:"org_id"`
	ResolutionType string     `json:"resolution_type"`
	Title          string     `json:"title"`
	BodyEN         *string    `json:"body_en,omitempty"`
	BodySW         *string    `json:"body_sw,omitempty"`
	PassedDate     *string    `json:"passed_date,omitempty"`
	Status         string     `json:"status"`
	ProposedBy     *uuid.UUID `json:"proposed_by,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

// GovernanceTree is the hierarchical JSON structure returned for the governance overview.
type GovernanceTree struct {
	Shareholders []GovernanceShareholderNode `json:"shareholders"`
	Board        GovernanceBoardNode         `json:"board"`
}

type GovernanceShareholderNode struct {
	ID              uuid.UUID `json:"id"`
	FullName        string    `json:"full_name"`
	ShareholderType string    `json:"shareholder_type"`
	TotalShares     string    `json:"total_shares"`
	Percentage      string    `json:"percentage"`
}

type GovernanceBoardNode struct {
	Directors  []GovernanceDirectorNode  `json:"directors"`
	Committees []GovernanceCommitteeNode `json:"committees"`
}

type GovernanceDirectorNode struct {
	ID              uuid.UUID `json:"id"`
	FullName        string    `json:"full_name"`
	DirectorType    string    `json:"director_type"`
	AppointmentDate string    `json:"appointment_date"`
	Status          string    `json:"status"`
}

type GovernanceCommitteeNode struct {
	ID      uuid.UUID                       `json:"id"`
	Name    string                          `json:"name"`
	Members []GovernanceCommitteeMemberNode `json:"members"`
}

type GovernanceCommitteeMemberNode struct {
	DirectorID   uuid.UUID `json:"director_id"`
	DirectorName string    `json:"director_name"`
	Role         string    `json:"role"`
}

// --- Request types ---

type CreateDirectorRequest struct {
	ShareholderID   *string `json:"shareholder_id" validate:"omitempty,uuid"`
	FullName        string  `json:"full_name" validate:"required,min=1,max=255"`
	DirectorType    string  `json:"director_type" validate:"required,oneof=executive non-executive independent alternate"`
	Nationality     *string `json:"nationality" validate:"omitempty,max=100"`
	NidaNumber      *string `json:"nida_number" validate:"omitempty,max=50"`
	AppointmentDate string  `json:"appointment_date" validate:"required"`
}

type ResignDirectorRequest struct {
	ResignationDate string `json:"resignation_date" validate:"required"`
}

type CreateCommitteeRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=100"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

type AddCommitteeMemberRequest struct {
	DirectorID string `json:"director_id" validate:"required,uuid"`
	Role       string `json:"role" validate:"required,oneof=chair member secretary"`
}

type CreateResolutionRequest struct {
	ResolutionType string  `json:"resolution_type" validate:"required,oneof=ordinary special written"`
	Title          string  `json:"title" validate:"required,min=1,max=255"`
	BodyEN         *string `json:"body_en" validate:"omitempty,max=5000"`
	BodySW         *string `json:"body_sw" validate:"omitempty,max=5000"`
}

type UpdateResolutionStatusRequest struct {
	Status     string  `json:"status" validate:"required,oneof=draft passed rejected"`
	PassedDate *string `json:"passed_date"`
}

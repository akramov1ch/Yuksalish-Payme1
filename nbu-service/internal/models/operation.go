package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	StatusPrepared  = "prepared"
	StatusConfirmed = "confirmed"
	StatusFailed    = "failed"
)

type Operation struct {
	ID            uuid.UUID  `db:"id"`
	OperationID   string     `db:"operation_id"`
	StudentID     string     `db:"student_id"`
	StudentUUID   string     `db:"student_uuid"`
	StudentName   string     `db:"student_name"`
	ClassName     string     `db:"class_name"`
	Amount        int64      `db:"amount"`
	BranchID      string     `db:"branch_id"`
	BranchName    string     `db:"branch_name"`
	BranchAccount string     `db:"branch_account"`
	BranchMFO     string     `db:"branch_mfo"`
	Status        string     `db:"status"`
	PaymentDate   *time.Time `db:"payment_date"`
	CreatedAt     time.Time  `db:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at"`
}

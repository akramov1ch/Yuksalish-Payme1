package repository

import (
	"context"
	"fmt"
	"time"

	"nbu-service/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OperationRepository interface {
	Create(ctx context.Context, op *models.Operation) (*models.Operation, error)
	GetByOperationID(ctx context.Context, operationID string) (*models.Operation, error)
	GetPreparedByStudentAndAmount(ctx context.Context, studentID string, amount int64) (*models.Operation, error)
	UpdateConfirmed(ctx context.Context, operationID string, paymentDate time.Time) error
}

type pgRepo struct{ db *pgxpool.Pool }

func NewOperationRepository(db *pgxpool.Pool) OperationRepository { return &pgRepo{db: db} }

func (r *pgRepo) Create(ctx context.Context, op *models.Operation) (*models.Operation, error) {
	if op.OperationID == "" {
		op.OperationID = uuid.NewString()
	}
	query := `
	INSERT INTO nbu_operations
	(operation_id, student_id, student_uuid, student_name, class_name, amount, branch_id, branch_name, branch_account, branch_mfo, status)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
	RETURNING id, created_at, updated_at`
	err := r.db.QueryRow(ctx, query,
		op.OperationID, op.StudentID, op.StudentUUID, op.StudentName, op.ClassName, op.Amount,
		op.BranchID, op.BranchName, op.BranchAccount, op.BranchMFO, op.Status,
	).Scan(&op.ID, &op.CreatedAt, &op.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create operation: %w", err)
	}
	return op, nil
}

func scanOperation(row pgx.Row) (*models.Operation, error) {
	var op models.Operation
	err := row.Scan(
		&op.ID, &op.OperationID, &op.StudentID, &op.StudentUUID, &op.StudentName,
		&op.ClassName, &op.Amount, &op.BranchID, &op.BranchName, &op.BranchAccount,
		&op.BranchMFO, &op.Status, &op.PaymentDate, &op.CreatedAt, &op.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &op, nil
}

func (r *pgRepo) GetByOperationID(ctx context.Context, operationID string) (*models.Operation, error) {
	query := `SELECT id, operation_id, student_id, student_uuid, student_name, class_name, amount, branch_id, branch_name, branch_account, branch_mfo, status, payment_date, created_at, updated_at FROM nbu_operations WHERE operation_id=$1`
	return scanOperation(r.db.QueryRow(ctx, query, operationID))
}

func (r *pgRepo) GetPreparedByStudentAndAmount(ctx context.Context, studentID string, amount int64) (*models.Operation, error) {
	query := `SELECT id, operation_id, student_id, student_uuid, student_name, class_name, amount, branch_id, branch_name, branch_account, branch_mfo, status, payment_date, created_at, updated_at FROM nbu_operations WHERE student_id=$1 AND amount=$2 AND status=$3 ORDER BY created_at DESC LIMIT 1`
	return scanOperation(r.db.QueryRow(ctx, query, studentID, amount, models.StatusPrepared))
}

func (r *pgRepo) UpdateConfirmed(ctx context.Context, operationID string, paymentDate time.Time) error {
	query := `UPDATE nbu_operations SET status=$1, payment_date=$2, updated_at=NOW() WHERE operation_id=$3`
	_, err := r.db.Exec(ctx, query, models.StatusConfirmed, paymentDate, operationID)
	return err
}

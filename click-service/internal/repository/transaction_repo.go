package repository

import (
	"click-service/internal/models"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TransactionRepository interface {
	Create(ctx context.Context, tx *models.ClickTransaction) (*models.ClickTransaction, error)
	GetByClickTransID(ctx context.Context, clickTransID int64) (*models.ClickTransaction, error)
	UpdateState(ctx context.Context, clickTransID int64, state int) error
	// Compare uchun yangi metod
	GetSuccessTransactionsByDateRange(ctx context.Context, from, to string) ([]models.ClickTransaction, error)
}

type pgTransactionRepository struct {
	db *pgxpool.Pool
}

func NewTransactionRepository(db *pgxpool.Pool) TransactionRepository {
	return &pgTransactionRepository{db: db}
}

func (r *pgTransactionRepository) Create(ctx context.Context, t *models.ClickTransaction) (*models.ClickTransaction, error) {
	// Eslatma: Agar bazada click_paydoc_id ustuni bo'lmasa, uni qo'shish kerak bo'ladi.
	// Hozircha mavjud ustunlar bilan ishlaymiz.
	query := `
		INSERT INTO click_transactions 
		(click_trans_id, click_service_id, merchant_trans_id, amount, state, sign_time)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query, 
		t.ClickTransID, t.ClickServiceID, t.MerchantTransID, t.Amount, t.State, t.SignTime,
	).Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}
	return t, nil
}

func (r *pgTransactionRepository) GetByClickTransID(ctx context.Context, clickTransID int64) (*models.ClickTransaction, error) {
	query := `
		SELECT id, click_trans_id, click_service_id, merchant_trans_id, amount, state, sign_time, created_at, updated_at
		FROM click_transactions
		WHERE click_trans_id = $1
	`
	var t models.ClickTransaction
	err := r.db.QueryRow(ctx, query, clickTransID).Scan(
		&t.ID, &t.ClickTransID, &t.ClickServiceID, &t.MerchantTransID, &t.Amount, &t.State, &t.SignTime, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}
	return &t, nil
}

func (r *pgTransactionRepository) UpdateState(ctx context.Context, clickTransID int64, state int) error {
	query := `UPDATE click_transactions SET state = $1, updated_at = NOW() WHERE click_trans_id = $2`
	_, err := r.db.Exec(ctx, query, state, clickTransID)
	return err
}

// Compare so'rovi uchun (Action=4)
func (r *pgTransactionRepository) GetSuccessTransactionsByDateRange(ctx context.Context, from, to string) ([]models.ClickTransaction, error) {
	// Click sanani "YYYY-MM-DD HH:mm:ss" formatda beradi.
	// Biz faqat Muvaffaqiyatli (State=2) tranzaksiyalarni olamiz.
	
	// Agar "from" yoki "to" bo'sh bo'lsa, xatolik oldini olish uchun default vaqt qo'yish mumkin,
	// lekin Click odatda to'g'ri yuboradi.
	
	query := `
		SELECT id, click_trans_id, click_service_id, merchant_trans_id, amount, state, sign_time, created_at, updated_at
		FROM click_transactions
		WHERE state = 2 
		AND created_at >= $1::timestamp 
		AND created_at <= $2::timestamp
	`
	
	// Context timeout qo'shish yaxshi amaliyot
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := r.db.Query(ctx, query, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to query transactions by date range: %w", err)
	}
	defer rows.Close()

	var transactions []models.ClickTransaction
	for rows.Next() {
		var t models.ClickTransaction
		if err := rows.Scan(
			&t.ID, &t.ClickTransID, &t.ClickServiceID, &t.MerchantTransID, 
			&t.Amount, &t.State, &t.SignTime, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan transaction row: %w", err)
		}
		transactions = append(transactions, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return transactions, nil
}
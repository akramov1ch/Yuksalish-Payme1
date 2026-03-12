package models

import (
	"time"
	"github.com/google/uuid"
)

// Click tranzaksiya holatlari
const (
	StatePrepare  = 1
	StateComplete = 2
	StateCanceled = -1
)

type ClickTransaction struct {
	ID              uuid.UUID `db:"id"`
	ClickTransID    int64     `db:"click_trans_id"`
	ClickServiceID  int64     `db:"click_service_id"`
	MerchantTransID string    `db:"merchant_trans_id"` // Student Account ID
	Amount          int64     `db:"amount"`
	State           int       `db:"state"`
	SignTime        string    `db:"sign_time"`
	CreatedAt       time.Time `db:"created_at"`
	UpdatedAt       time.Time `db:"updated_at"`
}
package models

import (
	"time"

	)

type TransactionState int

const (
	StateCancelled TransactionState = -1
	StatePending   TransactionState = 1
	StatePerformed TransactionState = 2
)

type Transaction struct {
	ID             int64            `json:"id" db:"id"`
	PaymeTxID      string           `json:"payme_tx_id" db:"payme_tx_id"`
	ClickTransID   *int64           `json:"click_trans_id" db:"click_trans_id"` // Pointer bo'lishi kerak (null bo'lishi mumkin)
	ClickServiceID *int64           `json:"service_id" db:"service_id"`         // Pointer
	StudentID      uuid.UUID        `json:"student_id" db:"student_id"`
	Amount         int64            `json:"amount" db:"amount"`
	CreateTime     int64            `json:"create_time" db:"create_time"`
	PerformTime    int64            `json:"perform_time" db:"perform_time"`
	CancelTime     int64            `json:"cancel_time" db:"cancel_time"`
	State          TransactionState `json:"state" db:"state"`
	Reason         *int             `json:"reason,omitempty" db:"reason"`
	Provider       string           `json:"provider" db:"provider"` // <--- MANA SHU YETISHMAYOTGAN EDI
	CreatedAt      time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at" db:"updated_at"`
}
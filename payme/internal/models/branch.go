package models

import (
	"time"
	"github.com/google/uuid"
)

type Branch struct {
	ID             uuid.UUID `json:"id" db:"id"`
	Name           string    `json:"name" db:"name"`
	MonthlyFee     int64     `json:"monthly_fee" db:"monthly_fee"`
	MfoCode        string    `json:"mfo_code" db:"mfo_code"`
	AccountNumber  string    `json:"account_number" db:"account_number"`
	MerchantID     *string   `json:"merchant_id" db:"merchant_id"`
	ClickServiceID int64     `json:"click_service_id" db:"click_service_id"` // YANGI
	TopicID        int64     `json:"topic_id" db:"topic_id"`
	MxikCode       string    `json:"mxik_code" db:"mxik_code"`
	VatPercent     int32     `json:"vat_percent" db:"vat_percent"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}
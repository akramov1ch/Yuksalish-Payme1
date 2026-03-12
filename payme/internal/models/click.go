package models

import "github.com/google/uuid"

// Click Service ga javob qaytarish uchun
type StudentPaymentInfo struct {
	Found         bool
	StudentID     uuid.UUID
	BranchName    string
	MxikCode      string
	MonthlyFee    int64
	Status        bool
	VatPercent    int32
	FullName      string
	// --- YANGI QO'SHILGAN MAYDONLAR ---
	ParentName    string
	AmountToPay   int64
	MfoCode       string
	AccountNumber string
	BranchID      string
}

// Click Service dan kelgan to'lov so'rovi
type ExternalPaymentRequest struct {
	StudentID       string // UUID string
	Amount          int64
	Source          string
	TransactionTime int64
	ExternalID      int64
}
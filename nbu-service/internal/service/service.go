package service

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	paymeclient "nbu-service/internal/clients/payme"
	"nbu-service/internal/models"
	"nbu-service/internal/repository"
)

var (
	ErrInvalidStudentID = errors.New("INVALID_STUDENT_ID")
	ErrAlreadyPaid      = errors.New("ALREADY_PAID")
	ErrInvalidOperation = errors.New("INVALID_OPERATION_ID")
)

type Service struct {
	repo  repository.OperationRepository
	payme *paymeclient.Client
}

func New(repo repository.OperationRepository, payme *paymeclient.Client) *Service {
	return &Service{repo: repo, payme: payme}
}

type PrepaymentResponse struct {
	StudentID   string         `json:"studentId"`
	StudentName string         `json:"studentName"`
	ClassName   string         `json:"class"`
	Amount      int64          `json:"amount"`
	Branch      map[string]any `json:"branch"`
}

type PrepareRequest struct {
	StudentID   string `json:"studentId"`
	StudentName string `json:"studentName"`
	ClassName   string `json:"class"`
	Amount      int64  `json:"amount"`
	BranchID    string `json:"branchId"`
}

type ConfirmRequest struct {
	OperationID string `json:"operationId"`
	PaymentDate string `json:"paymentDate"`
}

func (s *Service) GetPrepayment(ctx context.Context, studentID string) (*PrepaymentResponse, error) {
	info, err := s.payme.GetStudentInfo(ctx, strings.TrimSpace(studentID))
	if err != nil {
		return nil, fmt.Errorf("get student info: %w", err)
	}
	if info == nil || !info.Found {
		return nil, ErrInvalidStudentID
	}
	if info.AmountToPay <= 0 {
		return nil, ErrAlreadyPaid
	}
	return &PrepaymentResponse{
		StudentID:   studentID,
		StudentName: info.FullName,
		ClassName:   "",
		Amount:      info.AmountToPay,
		Branch: map[string]any{
			"branchId": info.BranchId,
			"account":  info.AccountNumber,
			"mfo":      info.MfoCode,
			"name":     info.BranchName,
		},
	}, nil
}

func (s *Service) Prepare(ctx context.Context, req PrepareRequest) (string, error) {
	info, err := s.payme.GetStudentInfo(ctx, strings.TrimSpace(req.StudentID))
	if err != nil {
		return "", fmt.Errorf("get student info: %w", err)
	}
	if info == nil || !info.Found {
		return "", ErrInvalidStudentID
	}
	if info.AmountToPay <= 0 {
		return "", ErrAlreadyPaid
	}
	if req.Amount <= 0 || req.Amount != info.AmountToPay {
		return "", ErrAlreadyPaid
	}
	if strings.TrimSpace(req.BranchID) != "" && strings.TrimSpace(req.BranchID) != strings.TrimSpace(info.BranchId) {
		return "", ErrInvalidStudentID
	}

	existing, err := s.repo.GetPreparedByStudentAndAmount(ctx, req.StudentID, req.Amount)
	if err != nil {
		return "", fmt.Errorf("find prepared operation: %w", err)
	}
	if existing != nil {
		return existing.OperationID, nil
	}

	op := &models.Operation{
		StudentID:     req.StudentID,
		StudentUUID:   info.StudentId,
		StudentName:   coalesce(req.StudentName, info.FullName),
		ClassName:     req.ClassName,
		Amount:        req.Amount,
		BranchID:      info.BranchId,
		BranchName:    info.BranchName,
		BranchAccount: info.AccountNumber,
		BranchMFO:     info.MfoCode,
		Status:        models.StatusPrepared,
	}
	created, err := s.repo.Create(ctx, op)
	if err != nil {
		return "", err
	}
	return created.OperationID, nil
}

func (s *Service) Confirm(ctx context.Context, req ConfirmRequest) error {
	op, err := s.repo.GetByOperationID(ctx, req.OperationID)
	if err != nil {
		return fmt.Errorf("get operation: %w", err)
	}
	if op == nil {
		return ErrInvalidOperation
	}
	if op.Status == models.StatusConfirmed {
		return nil
	}
	paymentDate, err := parsePaymentDate(req.PaymentDate)
	if err != nil {
		paymentDate = time.Now()
	}
	if err := s.payme.AddPayment(ctx, op.StudentUUID, op.Amount, stableExternalID(op.OperationID), paymentDate); err != nil {
		return fmt.Errorf("add external payment: %w", err)
	}
	if err := s.repo.UpdateConfirmed(ctx, op.OperationID, paymentDate); err != nil {
		return fmt.Errorf("update operation: %w", err)
	}
	return nil
}

func (s *Service) Check(ctx context.Context, operationID string) (*models.Operation, error) {
	op, err := s.repo.GetByOperationID(ctx, operationID)
	if err != nil {
		return nil, err
	}
	if op == nil {
		return nil, ErrInvalidOperation
	}
	return op, nil
}

func parsePaymentDate(v string) (time.Time, error) {
	layouts := []string{"2006-01-02 15:04:05", time.RFC3339, "2006-01-02T15:04:05"}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, strings.TrimSpace(v), time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid payment date")
}

func stableExternalID(operationID string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(operationID))
	return int64(h.Sum64() & 0x7fffffffffffffff)
}

func coalesce(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

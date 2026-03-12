package service

import (
	"click-service/genproto/click"
	"click-service/internal/clients/payme"
	"click-service/internal/models"
	"click-service/internal/repository"
	"context"
	"fmt"
	"log"
)

// Click Xatolik Kodlari
const (
	ClickSuccess           = 0
	ClickErrorSign         = -1
	ClickErrorAmount       = -2
	ClickErrorAction       = -3
	ClickErrorAlreadyPaid  = -4
	ClickErrorUserNotFound = -5
	ClickErrorTxNotFound   = -6
	ClickErrorUpdateUser   = -7
	ClickErrorRequest      = -8
	ClickErrorCancelled    = -9
)

type ClickService interface {
	GetInfo(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error)
	Prepare(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error)
	Complete(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error)
	Check(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error)
	Compare(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error)
}

type clickService struct {
	repo        repository.TransactionRepository
	paymeClient *payme.PaymeClient
}

func NewClickService(repo repository.TransactionRepository, paymeClient *payme.PaymeClient) ClickService {
	return &clickService{repo: repo, paymeClient: paymeClient}
}

// --- 1. GET INFO (Action = 0) ---
func (s *clickService) GetInfo(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error) {
	studentInfo, err := s.paymeClient.GetStudentInfo(ctx, req.MerchantTransId)
	if err != nil || studentInfo == nil || !studentInfo.Found {
		return &click.ClickResponse{
			ClickTransId:    req.ClickTransId,
			MerchantTransId: req.MerchantTransId,
			Error:           ClickErrorUserNotFound,
			ErrorNote:       "User does not exist",
		}, nil
	}

	// Foydalanuvchiga ko'rsatiladigan ma'lumotlar
	params := map[string]string{
		"student_id":   req.MerchantTransId,
		"full_name":    studentInfo.FullName,
		"parent_name":  studentInfo.ParentName,
		"branch_name":  studentInfo.BranchName,
		"amount":       fmt.Sprintf("%d", studentInfo.AmountToPay),
		"service_type": "O'quv kursi uchun to'lov",
	}

	return &click.ClickResponse{
		ClickTransId:    req.ClickTransId,
		MerchantTransId: req.MerchantTransId,
		Error:           ClickSuccess,
		ErrorNote:       "Success",
		Params:          params,
	}, nil
}

// --- 2. PREPARE (Action = 1) ---
func (s *clickService) Prepare(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error) {
	// Click talabi: Prepare'da click_trans_id o'rniga attempt_trans_id qaytishi mumkin
	responseTransID := req.ClickTransId
	if req.AttemptTransId != 0 {
		responseTransID = req.AttemptTransId
	}

	if req.Amount <= 0 {
		return &click.ClickResponse{
			ClickTransId:    responseTransID,
			MerchantTransId: req.MerchantTransId,
			Error:           ClickErrorAmount,
			ErrorNote:       "Incorrect parameter amount",
		}, nil
	}

	studentInfo, err := s.paymeClient.GetStudentInfo(ctx, req.MerchantTransId)
	if err != nil || studentInfo == nil || !studentInfo.Found {
		return &click.ClickResponse{
			ClickTransId:    responseTransID,
			MerchantTransId: req.MerchantTransId,
			Error:           ClickErrorUserNotFound,
			ErrorNote:       "User does not exist",
		}, nil
	}

	// Click talabi: branch_id sifatida raqamli Click Service ID yuborilishi shart (UUID emas)
	prepareParams := map[string]string{
		"branch_id":        fmt.Sprintf("%d", studentInfo.ClickServiceId),
		"click_service_id": fmt.Sprintf("%d", studentInfo.ClickServiceId),
	}

	// Idempotency: Avval yaratilganmi?
	existingTx, _ := s.repo.GetByClickTransID(ctx, req.ClickTransId)
	if existingTx != nil {
		if existingTx.State == models.StateCanceled {
			return &click.ClickResponse{
				ClickTransId:      responseTransID,
				MerchantTransId:   req.MerchantTransId,
				Error:             ClickErrorCancelled,
				ErrorNote:         "Transaction cancelled",
			}, nil
		}
		return &click.ClickResponse{
			ClickTransId:      responseTransID,
			ClickPaydocId:     req.ClickPaydocId,
			AttemptTransId:    req.AttemptTransId,
			MerchantTransId:   req.MerchantTransId,
			MerchantPrepareId: existingTx.ID.String(),
			Error:             ClickSuccess,
			ErrorNote:         "Success",
			Params:            prepareParams,
			FiscalData:        s.buildFiscalData(studentInfo, req.Amount),
		}, nil
	}

	// Click so'mda yuboradi, biz tiyinda saqlaymiz (* 100)
	amountInTiyin := int64(req.Amount * 100)

	newTx := &models.ClickTransaction{
		ClickTransID:    req.ClickTransId,
		ClickServiceID:  req.ServiceId,
		MerchantTransID: req.MerchantTransId,
		Amount:          amountInTiyin,
		State:           models.StatePrepare,
		SignTime:        req.SignTime,
	}

	createdTx, err := s.repo.Create(ctx, newTx)
	if err != nil {
		log.Printf("Error creating transaction: %v", err)
		return &click.ClickResponse{
			ClickTransId: responseTransID,
			Error:        ClickErrorUpdateUser,
			ErrorNote:    "Failed to create transaction",
		}, nil
	}

	return &click.ClickResponse{
		ClickTransId:      responseTransID,
		ClickPaydocId:     req.ClickPaydocId,
		AttemptTransId:    req.AttemptTransId,
		MerchantTransId:   req.MerchantTransId,
		MerchantPrepareId: createdTx.ID.String(),
		Error:             ClickSuccess,
		ErrorNote:         "Success",
		Params:            prepareParams,
		FiscalData:        s.buildFiscalData(studentInfo, req.Amount),
	}, nil
}

// --- 3. COMPLETE (Action = 2) ---
func (s *clickService) Complete(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error) {
	tx, err := s.repo.GetByClickTransID(ctx, req.ClickTransId)
	if err != nil || tx == nil {
		return &click.ClickResponse{
			ClickTransId:    req.ClickTransId,
			MerchantTransId: req.MerchantTransId,
			Error:           ClickErrorTxNotFound,
			ErrorNote:       "Transaction does not exist",
		}, nil
	}

	if tx.State == models.StateComplete {
		return &click.ClickResponse{
			ClickTransId:      req.ClickTransId,
			MerchantTransId:   req.MerchantTransId,
			MerchantConfirmId: tx.ID.String(),
			Error:             ClickErrorAlreadyPaid,
			ErrorNote:         "Already paid",
		}, nil
	}

	if tx.State == models.StateCanceled {
		return &click.ClickResponse{
			ClickTransId:    req.ClickTransId,
			MerchantTransId: req.MerchantTransId,
			Error:           ClickErrorCancelled,
			ErrorNote:       "Transaction cancelled",
		}, nil
	}

	// Summani tekshirish
	amountInTiyin := int64(req.Amount * 100)
	if amountInTiyin != tx.Amount {
		return &click.ClickResponse{
			ClickTransId:    req.ClickTransId,
			MerchantTransId: req.MerchantTransId,
			Error:           ClickErrorAmount,
			ErrorNote:       "Incorrect parameter amount",
		}, nil
	}

	// Payme (Asosiy) servisga to'lovni o'tkazish (Balansni to'ldirish)
	studentInfo, err := s.paymeClient.GetStudentInfo(ctx, tx.MerchantTransID)
	if err != nil {
		return &click.ClickResponse{Error: ClickErrorUpdateUser, ErrorNote: "Failed to update user"}, nil
	}

	err = s.paymeClient.AddPayment(ctx, studentInfo.StudentId, tx.Amount, tx.ClickTransID)
	if err != nil {
		log.Printf("Failed to add payment to Payme Service: %v", err)
		return &click.ClickResponse{Error: ClickErrorUpdateUser, ErrorNote: "Failed to update user"}, nil
	}

	// Bazada statusni yangilash
	err = s.repo.UpdateState(ctx, tx.ClickTransID, models.StateComplete)
	if err != nil {
		log.Printf("Failed to update state: %v", err)
	}

	return &click.ClickResponse{
		ClickTransId:      req.ClickTransId,
		MerchantTransId:   req.MerchantTransId,
		MerchantConfirmId: tx.ID.String(),
		Error:             ClickSuccess,
		ErrorNote:         "Success",
	}, nil
}

// --- 4. CHECK (Action = 3) ---
func (s *clickService) Check(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error) {
	tx, err := s.repo.GetByClickTransID(ctx, req.ClickTransId)
	if err != nil || tx == nil {
		return &click.ClickResponse{
			ClickTransId:    req.ClickTransId,
			MerchantTransId: req.MerchantTransId,
			Error:           ClickErrorTxNotFound,
			ErrorNote:       "Transaction does not exist",
		}, nil
	}

	var status int64
	if tx.State == models.StateComplete {
		status = 2
	} else if tx.State == models.StateCanceled {
		status = -9
	} else {
		status = 0
	}

	return &click.ClickResponse{
		ClickTransId:      req.ClickTransId,
		ClickPaydocId:     req.ClickPaydocId,
		MerchantTransId:   req.MerchantTransId,
		MerchantPrepareId: tx.ID.String(),
		MerchantConfirmId: tx.ID.String(),
		Error:             ClickSuccess,
		ErrorNote:         "Success",
		Status:            status,
	}, nil
}

// --- 5. COMPARE (Action = 4) ---
func (s *clickService) Compare(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error) {
	transactions, err := s.repo.GetSuccessTransactionsByDateRange(ctx, req.FromDate, req.TillDate)
	if err != nil {
		return &click.ClickResponse{Error: ClickErrorRequest, ErrorNote: "Database error"}, nil
	}

	requestsMap := make(map[string]*click.ClickTransactionInfo)
	for _, tx := range transactions {
		key := fmt.Sprintf("%d", tx.ClickTransID)
		requestsMap[key] = &click.ClickTransactionInfo{
			ClickPaydocId:   tx.ClickTransID,
			Amount:          tx.Amount,
			MerchantTransId: tx.MerchantTransID,
			Date:            tx.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return &click.ClickResponse{
		Error:     ClickSuccess,
		ErrorNote: "Success",
		Requests:  requestsMap,
	}, nil
}

// Fiskal ma'lumotlarni shakllantirish
func (s *clickService) buildFiscalData(info *payment.StudentPaymentInfo, amount float32) *click.FiscalData {
	mxik := info.MxikCode
	if mxik == "" {
		mxik = "06204001001000000" // Default MXIK
	}
	return &click.FiscalData{
		Items: []*click.FiscalItem{
			{
				Spic:        mxik,
				PackageCode: "",
				VatPercent:  info.VatPercent,
				Price:       amount,
				Quantity:    1,
				Name:        "O'quv kursi uchun to'lov (" + info.BranchName + ")",
				Units:       0,
			},
		},
	}
}
package service

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"payme/genproto/bot_admin"
	"payme/internal/models"
	"payme/internal/repository"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type ManagementService interface {
	// --- Branch CRUD ---
	CreateBranch(ctx context.Context, branch *models.Branch) (*models.Branch, error)
	GetBranch(ctx context.Context, id string) (*models.Branch, error)
	ListBranches(ctx context.Context) ([]models.Branch, error)
	UpdateBranch(ctx context.Context, branch *models.Branch) (*models.Branch, error)
	DeleteBranch(ctx context.Context, id string) error

	// --- Student CRUD ---
	CreateStudent(ctx context.Context, student *models.Student) (*models.Student, error)
	GetStudentByAccountId(ctx context.Context, accountId string) (*models.Student, error)
	ListStudents(ctx context.Context) ([]models.Student, error)
	UpdateStudent(ctx context.Context, student *models.Student) (*models.Student, error)
	DeleteStudentByAccountId(ctx context.Context, accountId string) error

	// --- Batch Operations ---
	CreateStudentsBatch(ctx context.Context, students []*models.Student) ([]*models.Student, error)
	UpdateStudentsBatch(ctx context.Context, students []*models.Student) error
	DeleteStudentsBatch(ctx context.Context, accountIDs []string) error

	// --- CLICK INTEGRATION METHODS ---
	GetStudentForPayment(ctx context.Context, accountID string) (*models.StudentPaymentInfo, error)
	AddExternalPayment(ctx context.Context, req *models.ExternalPaymentRequest) error
}

type managementService struct {
	db          *pgxpool.Pool
	branchRepo  repository.BranchRepository
	studentRepo repository.StudentRepository
	paymentRepo repository.PaymentRepository
	botClient   bot_admin.BotAdminServiceClient
}

func NewManagementService(
	db *pgxpool.Pool,
	branchRepo repository.BranchRepository,
	studentRepo repository.StudentRepository,
	paymentRepo repository.PaymentRepository,
	botServiceAddr string,
) ManagementService {
	rand.New(rand.NewSource(time.Now().UnixNano()))

	var botClient bot_admin.BotAdminServiceClient
	if botServiceAddr != "" {
		conn, err := grpc.NewClient(botServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Printf("[OGOHLANTIRISH] ManagementService: Botga ulanib bo'lmadi: %v", err)
		} else {
			botClient = bot_admin.NewBotAdminServiceClient(conn)
		}
	}

	return &managementService{
		db:          db,
		branchRepo:  branchRepo,
		studentRepo: studentRepo,
		paymentRepo: paymentRepo,
		botClient:   botClient,
	}
}

// =================================================================================
// BRANCH METHODS
// =================================================================================

func (s *managementService) CreateBranch(ctx context.Context, branch *models.Branch) (*models.Branch, error) {
	return s.branchRepo.Create(ctx, branch)
}

func (s *managementService) GetBranch(ctx context.Context, id string) (*models.Branch, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}
	return s.branchRepo.GetByID(ctx, uid)
}

func (s *managementService) ListBranches(ctx context.Context) ([]models.Branch, error) {
	return s.branchRepo.GetAll(ctx)
}

func (s *managementService) UpdateBranch(ctx context.Context, branch *models.Branch) (*models.Branch, error) {
	return s.branchRepo.Update(ctx, branch)
}

func (s *managementService) DeleteBranch(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return err
	}
	return s.branchRepo.Delete(ctx, uid)
}

// =================================================================================
// STUDENT METHODS
// =================================================================================

func (s *managementService) CreateStudent(ctx context.Context, student *models.Student) (*models.Student, error) {
	if student.AccountID == nil || *student.AccountID == "" {
		for {
			newID := fmt.Sprintf("YM%05d", rand.Intn(100000))
			existingStudent, err := s.studentRepo.GetByAccountID(ctx, newID)
			if err != nil {
				return nil, fmt.Errorf("ID check error: %w", err)
			}
			if existingStudent == nil {
				student.AccountID = &newID
				break
			}
		}
	}
	return s.studentRepo.Create(ctx, student)
}

func (s *managementService) GetStudentByAccountId(ctx context.Context, accountId string) (*models.Student, error) {
	return s.studentRepo.GetByAccountID(ctx, accountId)
}

func (s *managementService) ListStudents(ctx context.Context) ([]models.Student, error) {
	return s.studentRepo.GetAll(ctx)
}

func (s *managementService) UpdateStudent(ctx context.Context, student *models.Student) (*models.Student, error) {
	return s.studentRepo.Update(ctx, student)
}

func (s *managementService) DeleteStudentByAccountId(ctx context.Context, accountId string) error {
	return s.studentRepo.DeleteByAccountID(ctx, accountId)
}

// =================================================================================
// BATCH OPERATIONS (Google Sheets Sync uchun)
// =================================================================================

func (s *managementService) CreateStudentsBatch(ctx context.Context, students []*models.Student) ([]*models.Student, error) {
	if len(students) == 0 {
		return []*models.Student{}, nil
	}

	var finalResult []*models.Student
	var studentsToInsert []*models.Student
	var accountIDsToFetch []string

	processedIDsInBatch := make(map[string]bool)

	for _, student := range students {
		if student.AccountID != nil && *student.AccountID != "" {
			providedID := *student.AccountID
			if processedIDsInBatch[providedID] {
				continue
			}
			existingStudent, err := s.studentRepo.GetByAccountID(ctx, providedID)
			if err != nil {
				return nil, fmt.Errorf("ID tekshirishda xatolik: %w", err)
			}

			if existingStudent != nil {
				finalResult = append(finalResult, existingStudent)
				processedIDsInBatch[providedID] = true
			} else {
				studentsToInsert = append(studentsToInsert, student)
				accountIDsToFetch = append(accountIDsToFetch, providedID)
				processedIDsInBatch[providedID] = true
			}
		} else {
			var idToUse string
			for {
				newID := fmt.Sprintf("YM%05d", rand.Intn(100000))
				existing, _ := s.studentRepo.GetByAccountID(ctx, newID)
				if existing == nil && !processedIDsInBatch[newID] {
					idToUse = newID
					break
				}
			}
			student.AccountID = &idToUse
			studentsToInsert = append(studentsToInsert, student)
			accountIDsToFetch = append(accountIDsToFetch, idToUse)
			processedIDsInBatch[idToUse] = true
		}
	}

	if len(studentsToInsert) > 0 {
		tx, err := s.db.Begin(ctx)
		if err != nil {
			return nil, fmt.Errorf("tranzaksiyani boshlashda xatolik: %w", err)
		}
		defer tx.Rollback(ctx)

		_, err = s.studentRepo.CreateStudentsBatch(ctx, tx, studentsToInsert)
		if err != nil {
			return nil, fmt.Errorf("ommaviy yozishda xatolik: %w", err)
		}

		if err := tx.Commit(ctx); err != nil {
			return nil, fmt.Errorf("commit xatoligi: %w", err)
		}

		createdStudents, err := s.studentRepo.GetStudentsByAccountIDs(ctx, accountIDsToFetch)
		if err != nil {
			return nil, fmt.Errorf("yaratilganlarni o'qishda xatolik: %w", err)
		}
		finalResult = append(finalResult, createdStudents...)
	}

	return finalResult, nil
}

func (s *managementService) UpdateStudentsBatch(ctx context.Context, students []*models.Student) error {
	if len(students) == 0 {
		return nil
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("tranzaksiyani boshlashda xatolik: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := s.studentRepo.UpdateStudentsBatch(ctx, tx, students); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *managementService) DeleteStudentsBatch(ctx context.Context, accountIDs []string) error {
	if len(accountIDs) == 0 {
		return nil
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("tranzaksiyani boshlashda xatolik: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = s.studentRepo.DeleteStudentsByAccountIDs(ctx, tx, accountIDs)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// =================================================================================
// CLICK INTEGRATION METHODS
// =================================================================================

func (s *managementService) GetStudentForPayment(ctx context.Context, accountID string) (*models.StudentPaymentInfo, error) {
	student, branch, err := s.studentRepo.GetStudentAndBranchByAccountID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	if student == nil || branch == nil {
		return &models.StudentPaymentInfo{Found: false}, nil
	}

	mxik := branch.MxikCode
	if mxik == "" {
		mxik = "06204001001000000"
	}

	var amountToPay int64 = branch.MonthlyFee
	if student.DiscountPercent > 0 {
		discountAmount := int64(float64(branch.MonthlyFee) * (student.DiscountPercent / 100.0))
		amountToPay = branch.MonthlyFee - discountAmount
	}

	fullName := ""
	if student.FullName != nil {
		fullName = *student.FullName
	}

	return &models.StudentPaymentInfo{
		Found:          true,
		StudentID:      student.ID,
		BranchName:     branch.Name,
		MxikCode:       mxik,
		VatPercent:     branch.VatPercent,
		MonthlyFee:     branch.MonthlyFee,
		Status:         student.Status,
		FullName:       fullName,
		ParentName:     student.ParentName,
		AmountToPay:    amountToPay,
		MfoCode:        branch.MfoCode,
		AccountNumber:  branch.AccountNumber,
		BranchID:       branch.ID.String(),
		ClickServiceID: branch.ClickServiceID,
	}, nil
}

func (s *managementService) AddExternalPayment(ctx context.Context, req *models.ExternalPaymentRequest) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	studentUUID, err := uuid.Parse(req.StudentID)
	if err != nil {
		return fmt.Errorf("invalid student uuid: %w", err)
	}

	student, branch, err := s.studentRepo.GetStudentAndBranchByStudentID(ctx, studentUUID)
	if err != nil || student == nil {
		return fmt.Errorf("student not found for payment update")
	}

	newBalance := student.Balance + req.Amount
	if err := s.studentRepo.UpdateStudentBalance(ctx, tx, studentUUID, newBalance); err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}

	paymentRecord := &models.Payment{
		StudentID:  studentUUID,
		Month:      time.Now(),
		AmountPaid: req.Amount,
		PaidAt:     time.UnixMilli(req.TransactionTime),
	}

	if err := s.paymentRepo.CreatePayment(ctx, tx, paymentRecord); err != nil {
		return fmt.Errorf("failed to create payment record: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Botga va Sheets'ga yuborish uchun asinxron chaqiruv
	go s.sendNotification(student, branch, req.Amount, req.TransactionTime, req.Source)

	return nil
}

// Botga gRPC orqali muvaffaqiyatli to'lov xabarini yuboradi
func (s *managementService) sendNotification(student *models.Student, branch *models.Branch, amount int64, timeMilli int64, source string) {
	if s.botClient == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	t := time.UnixMilli(timeMilli)
	paymentTimeStr := t.Format("2006-01-02 15:04:05")

	formattedSource := "Payme"
	switch strings.ToLower(source) {
	case "click":
		formattedSource = "Click"
	case "nbu":
		formattedSource = "NBU"
	}

	studentName := ""
	if student.FullName != nil {
		studentName = *student.FullName
	}
	groupName := ""
	if student.GroupName != nil {
		groupName = *student.GroupName
	}

	req := &bot_admin.NotifyPaymentSuccessRequest{
		StudentName: studentName,
		BranchName:  branch.Name,
		GroupName:   groupName,
		Amount:      amount,
		PaymentTime: paymentTimeStr,
		TopicId:     branch.TopicID,
		Source:      formattedSource,
		ParentName:  student.ParentName, // YANGI: Sheets uchun ota-ona ismi qo'shildi
	}

	if student.AccountID != nil {
		req.AccountId = *student.AccountID
	}
	if student.ContractNumber != nil {
		req.ContractNumber = *student.ContractNumber
	}

	_, err := s.botClient.NotifyPaymentSuccess(ctx, req)
	if err != nil {
		log.Printf("Xatolik: Botga xabarnoma yuborib bo'lmadi: %v", err)
	}
}

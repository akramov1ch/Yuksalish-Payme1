package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	paymeclient "nbu-service/internal/clients/payme"
	"nbu-service/internal/config"
	"nbu-service/internal/models"
	"nbu-service/internal/repository"
	"nbu-service/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

type api struct {
	service *service.Service
	apiKey  string
}

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	db, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db connection error: %v", err)
	}
	defer db.Close()

	if err := db.Ping(context.Background()); err != nil {
		log.Fatalf("db ping error: %v", err)
	}

	payme, err := paymeclient.New(cfg.PaymeServiceAddr)
	if err != nil {
		log.Fatalf("payme connection error: %v", err)
	}

	app := &api{
		service: service.New(repository.NewOperationRepository(db), payme),
		apiKey:  cfg.APIKey,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", app.health)
	mux.HandleFunc("/prepayment/", app.auth(app.prepayment))
	mux.HandleFunc("/prepare", app.auth(app.prepare))
	mux.HandleFunc("/confirm", app.auth(app.confirm))
	mux.HandleFunc("/check/", app.auth(app.check))

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           logMiddleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("NBU service is running on port %s", cfg.AppPort)
	log.Fatal(server.ListenAndServe())
}

func (a *api) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") || strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ") != a.apiKey {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "API key noto'g'ri yoki topilmadi")
			return
		}
		next(w, r)
	}
}

func (a *api) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func (a *api) prepayment(w http.ResponseWriter, r *http.Request) {
	studentID := strings.TrimPrefix(r.URL.Path, "/prepayment/")
	data, err := a.service.GetPrepayment(r.Context(), studentID)
	if err != nil {
		handleServiceError(w, err, studentID)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": data})
}

func (a *api) prepare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only POST is allowed")
		return
	}
	var req service.PrepareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "Request body noto'g'ri")
		return
	}
	opID, err := a.service.Prepare(r.Context(), req)
	if err != nil {
		handleServiceError(w, err, req.StudentID)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": map[string]any{"operationId": opID}})
}

func (a *api) confirm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only POST is allowed")
		return
	}
	var req service.ConfirmRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "Request body noto'g'ri")
		return
	}
	if err := a.service.Confirm(r.Context(), req); err != nil {
		handleServiceError(w, err, "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": map[string]any{}})
}

func (a *api) check(w http.ResponseWriter, r *http.Request) {
	opID := strings.TrimPrefix(r.URL.Path, "/check/")
	op, err := a.service.Check(r.Context(), opID)
	if err != nil {
		handleServiceError(w, err, "")
		return
	}
	status := op.Status
	if status == models.StatusPrepared {
		status = "pending"
	}
	if status == models.StatusConfirmed {
		status = "success"
	}
	resp := map[string]any{
		"operation_id": op.OperationID,
		"student_id":   op.StudentID,
		"student_name": op.StudentName,
		"amount":       op.Amount,
		"status":       status,
	}
	if op.PaymentDate != nil {
		resp["paymentDate"] = op.PaymentDate.Format("2006-01-02 15:04:05")
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": resp})
}

func handleServiceError(w http.ResponseWriter, err error, studentID string) {
	switch err {
	case service.ErrInvalidStudentID:
		writeError(w, http.StatusBadRequest, "INVALID_STUDENT_ID", "Student with ID "+studentID+" not found")
	case service.ErrAlreadyPaid:
		writeError(w, http.StatusBadRequest, "ALREADY_PAID", "Bu oy uchun to'lov allaqachon amalga oshirilgan")
	case service.ErrInvalidOperation:
		writeError(w, http.StatusBadRequest, "INVALID_OPERATION_ID", "operationId topilmadi")
	default:
		log.Printf("internal error: %v", err)
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Server xatosi, support bilan bog'laning")
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"success": false, "error": map[string]any{"code": code, "message": message}})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

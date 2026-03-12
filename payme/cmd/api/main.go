package main

import (
	"fmt"
	"log"
	"net"
	"os"

	"payme/genproto/payment"
	"payme/internal/config"
	"payme/internal/grpc_server"
	"payme/internal/repository"
	"payme/internal/service"
	"payme/pkg/db"

	"google.golang.org/grpc"
)

func main() {
	// 1. Konfiguratsiyani yuklash
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// 2. Bot servisi manzilini olish
	botServiceAddr := os.Getenv("BOT_GRPC_SERVICE_ADDR")
	if botServiceAddr == "" {
		log.Println("OGOHLANTIRISH: BOT_GRPC_SERVICE_ADDR o'rnatilmagan, bot xabarnomalari ishlamaydi.")
	}

	// 3. Bazaga ulanish
	dbPool, err := db.NewPostgresDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbPool.Close()

	// 4. Repositoriylarni yaratish
	studentRepo := repository.NewStudentRepository(dbPool)
	paymentRepo := repository.NewPaymentRepository(dbPool)
	txRepo := repository.NewTransactionRepository(dbPool)
	branchRepo := repository.NewBranchRepository(dbPool)

	// 5. Servislarni yaratish
	paymentService := service.NewPaymentService(dbPool, studentRepo, txRepo, paymentRepo, botServiceAddr)
	
	// --- TUZATILDI: Barcha kerakli argumentlar berildi ---
	managementService := service.NewManagementService(dbPool, branchRepo, studentRepo, paymentRepo, botServiceAddr)

	// 6. gRPC Serverni sozlash
	grpcServer := grpc_server.NewGRPCServer(paymentService, managementService)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.AppPort))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	payment.RegisterPaymentServiceServer(s, grpcServer)
	payment.RegisterManagementServiceServer(s, grpcServer)

	log.Printf("Payme Service gRPC server %v manzilida ishga tushdi...", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
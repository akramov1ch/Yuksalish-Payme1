package main

import (
	"click-service/genproto/click"
	"click-service/internal/clients/payme"
	"click-service/internal/config"
	internalgrpc "click-service/internal/grpc"
	"click-service/internal/repository"
	"click-service/internal/service"
	"click-service/pkg/db"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
)

func main() {
	// 1. Konfiguratsiya yuklash
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Config error: %v", err)
	}

	// 2. Bazaga ulanish
	dbPool, err := db.NewPostgresDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer dbPool.Close()

	// 3. Payme Service ga ulanish (Client)
	// TUZATILDI: Configdagi to'g'ri maydon nomi ishlatildi
	paymeClient, err := payme.NewPaymeClient(cfg.PaymeServiceAddr)
	if err != nil {
		log.Fatalf("Payme Service connection error: %v", err)
	}

	// 4. Komponentlarni ulash
	repo := repository.NewTransactionRepository(dbPool)
	svc := service.NewClickService(repo, paymeClient)
	grpcServerHandler := internalgrpc.NewGRPCServer(svc)

	// 5. gRPC Serverni ishga tushirish
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.AppPort))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	click.RegisterClickServiceServer(s, grpcServerHandler)

	log.Printf("Click Service gRPC server running on port %s...", cfg.AppPort)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
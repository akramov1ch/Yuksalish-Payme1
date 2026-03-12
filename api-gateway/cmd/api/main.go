package main

import (
	"api-gateway/internal/config"
	"api-gateway/internal/grpc_client"
	"api-gateway/internal/handler"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("So'zlamalarni yuklashda xatolik: %v", err)
	}
	if cfg.PaymePassword == "" {
		log.Fatalf("DIQQAT: PAYME_PASSWORD muhit o'zgaruvchisi .env faylida o'rnatilmagan!")
	}
	if cfg.PaymeLogin == "" {
		log.Fatalf("DIQQAT: PAYME_LOGIN muhit o'zgaruvchisi .env faylida o'rnatilmagan!")
	}

	// TUZATILDI: NewGrpcClient endi 2 ta argument qabul qiladi (Payme va Click manzillari)
	grpcClient, err := grpc_client.NewGrpcClient(cfg.PaymeServiceAddress, cfg.ClickServiceAddress)
	if err != nil {
		log.Fatalf("gRPC servislariga ulanishda xatolik: %v", err)
	}

	rpcHandler := handler.NewRPCHandler(grpcClient, cfg)
	nbuHandler := handler.NewNBUHandler(cfg)
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// Payme uchun endpoint
	router.POST("/rpc", rpcHandler.HandleRequest)

	// Click uchun endpoint
	router.POST("/click", rpcHandler.HandleClickRequest)

	// NBU uchun endpointlar
	router.GET("/nbu/health", nbuHandler.Health)
	router.GET("/nbu/prepayment/:student_id", nbuHandler.Prepayment)
	router.POST("/nbu/prepare", nbuHandler.Prepare)
	router.POST("/nbu/confirm", nbuHandler.Confirm)
	router.GET("/nbu/check/:operation_id", nbuHandler.Check)

	log.Printf("API Gateway (HTTPS/JSON-RPC) %s portda ishga tushdi...", cfg.AppPort)
	if err := router.RunTLS(fmt.Sprintf(":%s", cfg.AppPort), cfg.CertFilePath, cfg.KeyFilePath); err != nil {
		log.Fatalf("HTTPS serverni ishga tushirishda xatolik: %v", err)
	}
}

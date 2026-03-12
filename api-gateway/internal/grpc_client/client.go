package grpc_client

import (
	"api-gateway/genproto/click"   // YANGI
	"api-gateway/genproto/payment"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type GrpcClient struct {
	PaymentServiceClient payment.PaymentServiceClient
	ClickServiceClient   click.ClickServiceClient // YANGI
}

func NewGrpcClient(paymeAddr string, clickAddr string) (*GrpcClient, error) {
	// 1. Payme Service ga ulanish
	connPayme, err := grpc.NewClient(paymeAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("Payme servisiga ulanishda xatolik: %v", err)
		return nil, err
	}

	// 2. Click Service ga ulanish (YANGI)
	connClick, err := grpc.NewClient(clickAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("Click servisiga ulanishda xatolik: %v", err)
		return nil, err
	}

	return &GrpcClient{
		PaymentServiceClient: payment.NewPaymentServiceClient(connPayme),
		ClickServiceClient:   click.NewClickServiceClient(connClick),
	}, nil
}
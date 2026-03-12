package grpc

import (
	"click-service/genproto/click"
	"click-service/internal/service"
	"context"
)

type GRPCServer struct {
	click.UnimplementedClickServiceServer
	service service.ClickService
}

func NewGRPCServer(service service.ClickService) *GRPCServer {
	return &GRPCServer{service: service}
}

// --- MAVJUD METODLAR ---

func (s *GRPCServer) Prepare(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error) {
	return s.service.Prepare(ctx, req)
}

func (s *GRPCServer) Complete(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error) {
	return s.service.Complete(ctx, req)
}

// --- YANGI QO'SHILGAN METODLAR ---

func (s *GRPCServer) GetInfo(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error) {
	return s.service.GetInfo(ctx, req)
}

func (s *GRPCServer) Check(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error) {
	return s.service.Check(ctx, req)
}

func (s *GRPCServer) Compare(ctx context.Context, req *click.ClickRequest) (*click.ClickResponse, error) {
	return s.service.Compare(ctx, req)
}
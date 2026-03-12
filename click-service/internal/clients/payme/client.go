package payme
import (
	"click-service/genproto/payment"
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type PaymeClient struct {
	client payment.ManagementServiceClient
}

func NewPaymeClient(addr string) (*PaymeClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &PaymeClient{
		client: payment.NewManagementServiceClient(conn),
	}, nil
}

// O'quvchi ma'lumotlarini olish
func (c *PaymeClient) GetStudentInfo(ctx context.Context, accountID string) (*payment.StudentPaymentInfo, error) {
	req := &payment.ByAccountIdRequest{AccountId: accountID}
	return c.client.GetStudentForPayment(ctx, req)
}

// To'lovni Payme Service ga o'tkazish (Balansni to'ldirish)
func (c *PaymeClient) AddPayment(ctx context.Context, studentID string, amount int64, clickTransID int64) error {
req := &payment.ExternalPaymentRequest{
StudentId: studentID,
Amount: amount,
Source: "click",
TransactionTime: time.Now().UnixMilli(),
ExternalId: clickTransID,
}
_, err := c.client.AddExternalPayment(ctx, req)
return err
}
package payme

import (
	"context"
	"time"

	"nbu-service/genproto/payment"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	client payment.ManagementServiceClient
}

func New(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{client: payment.NewManagementServiceClient(conn)}, nil
}

func (c *Client) GetStudentInfo(ctx context.Context, accountID string) (*payment.StudentPaymentInfo, error) {
	return c.client.GetStudentForPayment(ctx, &payment.ByAccountIdRequest{AccountId: accountID})
}

func (c *Client) AddPayment(ctx context.Context, studentID string, amount int64, externalID int64, transactionTime time.Time) error {
	_, err := c.client.AddExternalPayment(ctx, &payment.ExternalPaymentRequest{
		StudentId:       studentID,
		Amount:          amount,
		Source:          "nbu",
		TransactionTime: transactionTime.UnixMilli(),
		ExternalId:      externalID,
	})
	return err
}

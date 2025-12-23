package client

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "tui-client/pkg/pb/accelbyte-asyncapi/iam/account/v1"
)

type EventHandlerClient struct {
	conn   *grpc.ClientConn
	client pb.UserAuthenticationUserLoggedInServiceClient
}

func NewEventHandlerClient(url string) (*EventHandlerClient, error) {
	conn, err := grpc.NewClient(url, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to event handler: %w", err)
	}

	client := pb.NewUserAuthenticationUserLoggedInServiceClient(conn)

	return &EventHandlerClient{
		conn:   conn,
		client: client,
	}, nil
}

func (c *EventHandlerClient) SendUserLoggedIn(ctx context.Context, userID, namespace, clientID string) error {
	event := &pb.UserLoggedIn{
		Payload: &pb.AnonymousSchema19{
			UserAccount: &pb.UserAccount{
				UserId:    userID,
				Namespace: namespace,
			},
			UserAuthentication: &pb.UserAuthentication{
				PlatformId: "device",
				Refresh:    false,
			},
		},
		Id:        uuid.New().String(),
		Version:   1,
		Name:      "userLoggedIn",
		Namespace: namespace,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		ClientId:  clientID,
		UserId:    userID,
		TraceId:   uuid.New().String(),
		SessionId: uuid.New().String(),
	}

	_, err := c.client.OnMessage(ctx, event)
	if err != nil {
		return fmt.Errorf("failed to send event: %w", err)
	}

	return nil
}

func (c *EventHandlerClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

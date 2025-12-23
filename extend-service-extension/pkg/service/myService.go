// Copyright (c) 2023 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package service

import (
	"context"
	"extend-custom-guild-service/pkg/common"
	pb "extend-custom-guild-service/pkg/pb"
	"time"

	"google.golang.org/grpc/metadata"
)

type MyServiceServerImpl struct {
	pb.UnimplementedServiceServer
}

func NewMyServiceServer() *MyServiceServerImpl {
	return &MyServiceServerImpl{}
}

func (s MyServiceServerImpl) Hello(
	ctx context.Context, req *pb.HelloRequest,
) (*pb.HelloResponse, error) {
	userID := extractUserID(ctx)

	return &pb.HelloResponse{
		Message:   "Hello from Extend!",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		UserId:    userID,
	}, nil
}

func extractUserID(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "unknown"
	}

	if userIDs := md.Get(common.MetadataKeyUserID); len(userIDs) > 0 {
		return userIDs[0]
	}

	return "unknown"
}

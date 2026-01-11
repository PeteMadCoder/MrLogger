package forwarder

import (
	"context"
	"time"

	pb "github.com/PeteMadCoder/mr-logger/api/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	upstream pb.LogServiceClient
}

func New(address string) *Client {
	conn, _ := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	return &Client{
		upstream: pb.NewLogServiceClient(conn),
	}
}

func (c *Client) Send(batch *pb.LogBatchRequest) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)

	defer cancel()

	// Relay the exact same batch we received
	_, err := c.upstream.SendLogBatch(ctx, batch)
	return err
}

package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"

	"github.com/gin-gonic/gin" // Great for the HTTP Retrieval API
	"google.golang.org/grpc"

	pb "github.com/PeteMadCoder/mr-logger/api/v1"
	"github.com/PeteMadCoder/mr-logger/internal/forwarder"
	"github.com/PeteMadCoder/mr-logger/internal/storage"
)

// The Unified Node
type MrLoggerNode struct {
	pb.UnimplementedLogServiceServer
	store     *storage.ClickHouseStore
	forwarder *forwarder.Client
}

// gRPC Handler: Receives a batch of logs
func (n *MrLoggerNode) SendLogBatch(ctx context.Context, req *pb.LogBatchRequest) (*pb.LogResponse, error) {
	fmt.Printf("Node received %d logs from %s\n", len(req.Entries), req.ServiceName)

	// 1. Write to Local Storage (if enabled)
	if n.store != nil {
		go func() {
			if err := n.store.WriteBatch(req); err != nil {
				fmt.Printf("Storage Error: %v\n", err)
			}
		}()
	}

	// 2. Forward to Upstream Node (if enabled)
	// This enables the "Chain"
	if n.forwarder != nil {
		go func() {
			if err := n.forwarder.Send(req); err != nil {
				fmt.Printf("Forward Error: %v\n", err)
			}
		}()
	}

	return &pb.LogResponse{Success: true, Message: "Processed"}, nil
}

func main() {
	// --- SETUP PHASE ---
	// In a real app, load this from config.yaml/Env Vars
	upstream := "" // Set to "localhost:50052" to test chaining!

	// 1. Initialize Storage (ClickHouse)
	store, err := storage.New("localhost:9000")
	if err != nil {
		log.Printf("Warning: Local storage disabled (DB connection failed): %v", err)
		store = nil
	} else {
		// Run Auto-Migration
		store.InitSchema()
	}

	// 2. Initialize Forwarder (Relay)
	var fwd *forwarder.Client
	if upstream != "" {
		fwd = forwarder.New(upstream)
		fmt.Printf("Forwarding enabled -> %s\n", upstream)
	}

	node := &MrLoggerNode{
		store:     store,
		forwarder: fwd,
	}

	var wg sync.WaitGroup
	wg.Add(2)

	// --- RUNTIME PHASE ---

	// 3. Start gRPC Server (Ingestion)
	go func() {
		defer wg.Done()
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			log.Fatalf("failed to listen: %v", err)
		}
		grpcServer := grpc.NewServer()
		pb.RegisterLogServiceServer(grpcServer, node)
		fmt.Println("gRPC Ingestion running on :50051")
		grpcServer.Serve(lis)
	}()

	// 4. Start HTTP Server (Retrieval API)
	// This allows users to query logs: GET /logs?limit=10
	go func() {
		defer wg.Done()
		r := gin.Default()

		// Retrieval Endpoint
		r.GET("/logs", func(c *gin.Context) {
			if node.store == nil {
				c.JSON(503, gin.H{"error": "Local storage not available"})
				return
			}
			// Fetch from DB
			logs, err := node.store.QueryLogs(10) // Limit 10 for demo
			if err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			c.JSON(200, logs)
		})

		fmt.Println("HTTP API running on :8080")
		r.Run(":8080")
	}()

	wg.Wait()
}

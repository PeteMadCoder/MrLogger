# Project Brief: Mr. Logger – High-Throughput Distributed Telemetry System

## 1\. Executive Summary

**Mr. Logger** is a general-purpose, high-performance logging ecosystem written in **Go (Golang)**. It is designed to solve the scalability gap between simple local logging (text files) and complex enterprise stacks (like ELK or Splunk).

The system operates on a **"Zero-Blocking" philosophy**: logging operations in the host application are decoupled from storage operations, ensuring that heavy log volume never degrades application performance. It supports a **Hybrid Architecture**, allowing users to log strictly locally, or stream logs asynchronously to a centralized **Mr. Logger Receiver** for real-time fleet monitoring.

## 2\. Technical Stack (Scalability Focused)

| Component | Technology | Justification |
| :--- | :--- | :--- |
| **Core Language** | **Go (Golang)** | Chosen for its native concurrency model (Goroutines/Channels) and raw speed suitable for infrastructure tools. |
| **Communication** | **gRPC (Protobuf)** | Uses binary serialization instead of JSON for network transport. 10x smaller payloads and faster parsing than REST/HTTP. |
| **Ingestion API** | **Fiber** (Go Framework) | A high-performance web framework based on `fasthttp`. Capable of handling significantly more requests per second than standard libraries. |
| **Storage Engine** | **ClickHouse** | A column-oriented OLAP database designed specifically for immutable log data. capable of ingesting millions of rows per second and compressing them efficiently. |
| **Agent Library** | **Zerolog** | A "zero-allocation" JSON logger for Go. It minimizes memory usage and Garbage Collector pressure in the host application. |

## 3\. System Architecture

The project consists of two distinct components following the **Shipper-Receiver** pattern.

### A. The Agent (The Library)

  * **Integration:** Imported as a library into any Go application (e.g., `import "github.com/user/mrlogger"`).
  * **Ring Buffer Design:** When the app calls `logger.Info()`, the data is pushed to a **Buffered Channel** (memory queue) and control returns immediately.
  * **Background Worker:** A separate Goroutine reads from the channel, batches logs (e.g., every 50 logs or 1 second), and transmits them via gRPC.
  * **Circuit Breaker:** If the remote server is down, the Agent drops logs or falls back to disk to prevent memory leaks, ensuring the host app never crashes.

### B. The Receiver (The Server)

  * **Stateless Ingestor:** A compiled binary running on a server.
  * **Worker Pools:** Uses Go worker pools to handle thousands of concurrent incoming connections.
  * **Batch Write:** Aggregates incoming logs from multiple agents and performs "Bulk Inserts" into ClickHouse for maximum I/O efficiency.

## 4\. Key Features

### 1\. Dual-Mode Configuration

The behavior of the logger is dictated entirely by a configuration file, granting the user full control over data flow.

  * **Local Mode:** Logs are human-readable, colored, and saved to rotating files (e.g., `server.log`, `server.log.1`).
  * **Remote Mode:** Logs are structured as binary Protobuf messages and streamed to the configured Receiver URL.

### 2\. Intelligent Sanitization (PII Protection)

Privacy is built-in. Before any log leaves the memory buffer, it passes through a **Sanitizer Middleware**.

  * **Regex Masking:** Automatically detects patterns like Email Addresses, Credit Card numbers, or API Tokens in the log message and replaces them with `*****`.
  * **Configurable:** Users can add custom regex rules to the config.

### 3\. Structured Context

Mr. Logger automatically enriches logs with metadata to make debugging easier:

  * `service_name`: The name of the app sending the log.
  * `host_name`: The machine ID/IP.
  * `timestamp`: Nanosecond precision.
  * `correlation_id`: A unique ID to trace a request across multiple services.

## 5\. Configuration Strategy (`mrlogger.yaml`)

The system prioritizes transparency. Remote logging is **opt-in**.

```yaml
# Global Settings
service_name: "MyPaymentApp"
environment: "production"

# Local Output (Human Readable)
console:
  enabled: true
  colorize: true

# Remote Output (Machine Readable)
remote:
  enabled: true  # Must be set to true manually
  transport: "grpc" # or "http"
  endpoint: "logger.company-internal.com:50051"
  auth_token: "${ENV_LOGGER_TOKEN}" # Never hardcoded
  
  # Performance Tuning
  buffer_size: 1000   # Max logs in memory
  flush_interval: "2s" # Send batch every 2 seconds
```

## 6\. Development Roadmap

### Phase 1: The Core (Local)

  * Set up Go project structure (`/cmd`, `/pkg`, `/internal`).
  * Implement `Zerolog` wrapper.
  * Build the PII Sanitizer logic.
  * *Output:* A library that writes secure, structured logs to the console.

### Phase 2: The Network (Transport)

  * Define the `.proto` file (Protocol Buffers definition).
  * Implement the **Go Channel** buffer logic (Producer-Consumer pattern).
  * Create a basic HTTP/gRPC server that accepts logs and prints them.

### Phase 3: The Scale (Storage)

  * Spin up **ClickHouse** in a Docker container.
  * Implement bulk insertion logic in the Receiver.
  * Benchmark the system (aim for 10,000 logs/sec).

## 7\. Educational Value

This project demonstrates mastery of:

  * **Concurrency Patterns:** Fan-in/Fan-out, Buffered Channels, Worker Pools.
  * **Microservices Communication:** gRPC and Protobufs.
  * **Database Optimization:** OLAP storage vs. standard SQL.
  * **DevOps:** Dockerization and Configuration Management.

package config

type Config struct {
	NodeID string // Unique id for this node

	// Ingestion: How the logs are accepted
	Server struct {
		GRPCPort int
		HTTPPort int
	}

	// Storage: Local persistence
	Storage struct {
		Enabled     bool
		DatabaseDSN string // ClickHouse address
	}

	// Forwarding: Chaining to another node(s)
	Forwarder struct {
		Enabled       bool
		UpstreamNodes []string
		// List of parent Mr. Logger addresses. This allows for distributed networks
	}
}

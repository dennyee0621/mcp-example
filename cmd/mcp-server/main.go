package main

import (
	"net/http"
	"time"

	"github.com/dennydu0621/aegis-mcp/internal/mcp/server/infra"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	log "github.com/sirupsen/logrus"
)

func main() {
	server, err := infra.NewMCPServer()
	if err != nil {
		log.Fatalf("create MCP server: %v", err)
	}
	mcpHandler := mcp.NewStreamableHTTPHandler(
		func(r *http.Request) *mcp.Server {
			return server
		},
		&mcp.StreamableHTTPOptions{
			Stateless: true,
		},
	)

	mux := http.NewServeMux()

	mux.Handle("/mcp", mcpHandler)

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	httpServer := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Println("Aegis Infrastructure MCP API listening on :8080")
	log.Println("MCP endpoint:    http://localhost:8080/mcp")
	log.Println("Health endpoint: http://localhost:8080/healthz")

	if err := httpServer.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	pb "github.com/dshearer/modelhawk/gen/go/v0"
	"github.com/dylan/modelhawk-analyzer/analyzer/mainhelpers"
	"github.com/dylan/modelhawk-analyzer/analyzer/protoserver"
	"github.com/dylan/modelhawk-analyzer/analyzer/webapp"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"riverqueue.com/riverui"
)

type App struct {
	DB *sql.DB
}

type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Time     string `json:"time"`
	Error    string `json:"error,omitempty"`
}

func (a *App) Initialize() error {
	db, err := mainhelpers.ConnectToDB(log.Default())
	if err != nil {
		return fmt.Errorf("database not available: %w", err)
	}
	a.DB = db
	log.Println("Successfully connected to database")
	return nil
}

func writeHealthJSON(w http.ResponseWriter, code int, status, dbStatus, errMsg string) {
	response := HealthResponse{
		Status:   status,
		Database: dbStatus,
		Time:     time.Now().Format(time.RFC3339),
		Error:    errMsg,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("failed to encode health response: %v", err)
	}
}

// liveHandler is a lightweight liveness probe for process health.
func (a *App) liveHandler(w http.ResponseWriter, r *http.Request) {
	writeHealthJSON(w, http.StatusOK, "ok", "unknown", "")
}

// readyHandler validates DB connectivity and returns 503 when dependencies are unavailable.
func (a *App) readyHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := a.DB.PingContext(ctx); err != nil {
		log.Printf("Database readiness check failed: %v", err)
		writeHealthJSON(w, http.StatusServiceUnavailable, "degraded", "disconnected", err.Error())
		return
	}

	writeHealthJSON(w, http.StatusOK, "ok", "connected", "")
}

func (a *App) Run() {
	httpPort := getEnv("PORT", "80")
	grpcPort := getEnv("GRPC_PORT", "9090")

	// river client
	riverClient, err := river.NewClient(riverdatabasesql.New(a.DB), &river.Config{})
	if err != nil {
		log.Fatal(fmt.Errorf("failed to create River client: %w", err))
	}

	// --- HTTP server ---
	httpMux := http.NewServeMux()
	httpMux.HandleFunc("/live", a.liveHandler)
	httpMux.HandleFunc("/ready", a.readyHandler)
	httpMux.HandleFunc("/health", a.readyHandler)
	httpMux.Handle("/", webapp.Handler(a.DB, log.Default(), riverClient))
	httpServer := &http.Server{Handler: httpMux}

	httpLis, err := net.Listen("tcp", ":"+httpPort)
	if err != nil {
		log.Fatalf("Failed to listen on HTTP port %s: %v", httpPort, err)
	}

	// --- River UI ----
	riverEndpoints := riverui.NewEndpoints(riverClient, nil)
	riverOpts := &riverui.HandlerOpts{
		Endpoints: riverEndpoints,
		Prefix:    "/riverui",
		Logger:    slog.Default(),
	}
	riverHandler, err := riverui.NewHandler(riverOpts)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to make RiverUI handler"))
	}
	// Start the handler to initialize background processes for caching and periodic queries:
	riverHandler.Start(context.Background())
	httpMux.Handle("/riverui/", riverHandler)

	// --- gRPC server ---
	grpcServer := grpc.NewServer()
	pb.RegisterNotifyServiceServer(grpcServer, protoserver.NewServer(log.Default(), a.DB))
	healthServer := health.NewServer()
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	reflection.Register(grpcServer)

	grpcLis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("Failed to listen on gRPC port %s: %v", grpcPort, err)
	}

	// Start both servers
	go func() {
		log.Printf("HTTP server listening on port %s", httpPort)
		if err := httpServer.Serve(httpLis); err != nil {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	log.Printf("gRPC server listening on port %s", grpcPort)
	if err := grpcServer.Serve(grpcLis); err != nil {
		log.Fatalf("gRPC server error: %v", err)
	}
}

func main() {
	log.Println("Hello from ModelHawk Analyzer!")

	app := &App{}

	if err := app.Initialize(); err != nil {
		log.Fatalf("Failed to initialize app: %v", err)
	}

	defer app.DB.Close()

	app.Run()
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

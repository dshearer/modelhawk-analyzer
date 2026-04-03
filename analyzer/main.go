package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	pb "github.com/dshearer/modelhawk/gen/go/v0"
	"github.com/dylan/modelhawk-analyzer/analyzer/protoserver"
	"github.com/dylan/modelhawk-analyzer/analyzer/webapp"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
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
	dbHost := getRequiredEnv("DB_HOST")
	dbPort := getRequiredEnv("DB_PORT")
	dbUser := getRequiredEnv("DB_USER")
	dbPassword := getRequiredEnv("DB_PASSWORD")
	dbName := getRequiredEnv("DB_NAME")
	dbSSLMode := getEnv("DB_SSLMODE", "disable")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		dbHost, dbPort, dbUser, dbPassword, dbName, dbSSLMode)

	var err error
	a.DB, err = sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("error opening database: %w", err)
	}

	// Set connection pool settings
	a.DB.SetMaxOpenConns(25)
	a.DB.SetMaxIdleConns(5)
	a.DB.SetConnMaxLifetime(5 * time.Minute)

	// Wait for database to be ready
	for i := range 30 {
		err = a.DB.Ping()
		if err == nil {
			break
		}
		log.Printf("Waiting for database... (%d/30)", i+1)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		return fmt.Errorf("database not available: %w", err)
	}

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

	// --- HTTP server ---
	httpMux := http.NewServeMux()
	httpMux.HandleFunc("/live", a.liveHandler)
	httpMux.HandleFunc("/ready", a.readyHandler)
	httpMux.HandleFunc("/health", a.readyHandler)
	httpMux.Handle("/", webapp.Handler(a.DB, log.Default()))
	httpServer := &http.Server{Handler: httpMux}

	httpLis, err := net.Listen("tcp", ":"+httpPort)
	if err != nil {
		log.Fatalf("Failed to listen on HTTP port %s: %v", httpPort, err)
	}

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

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getRequiredEnv(key string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	log.Fatalf("Required environment variable %s is not set", key)
	return ""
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

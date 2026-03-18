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
	"strings"
	"time"

	pb "github.com/dshearer/modelhawk/gen/go/v0"
	"github.com/dylan/modelhawk-analyzer/protoserver"
	"github.com/dylan/modelhawk-analyzer/webapp"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

type App struct {
	DB *sql.DB
}

type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Time     string `json:"time"`
}

func (a *App) Initialize() error {
	dbHost := getRequiredEnv("DB_HOST")
	dbPort := getRequiredEnv("DB_PORT")
	dbUser := getRequiredEnv("DB_USER")
	dbPassword := getRequiredEnv("DB_PASSWORD")
	dbName := getRequiredEnv("DB_NAME")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=require",
		dbHost, dbPort, dbUser, dbPassword, dbName)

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

	// Run database migrations
	initSQL, err := os.ReadFile("db/init.sql")
	if err != nil {
		return fmt.Errorf("failed to read init.sql: %w", err)
	}
	if _, err := a.DB.Exec(string(initSQL)); err != nil {
		return fmt.Errorf("failed to run database migrations: %w", err)
	}
	log.Println("Database migrations completed")

	return nil
}

func (a *App) healthHandler(w http.ResponseWriter, r *http.Request) {
	dbStatus := "connected"
	if err := a.DB.Ping(); err != nil {
		dbStatus = "disconnected"
		log.Printf("Database ping failed: %v", err)
	}

	response := HealthResponse{
		Status:   "ok",
		Database: dbStatus,
		Time:     time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// grpcAuthInterceptor validates API key in gRPC metadata
func grpcAuthInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// Skip auth for health checks
	if strings.HasPrefix(info.FullMethod, "/grpc.health.v1.Health/") {
		return handler(ctx, req)
	}

	expectedKey := os.Getenv("API_KEY")
	if expectedKey == "" {
		log.Println("Warning: API_KEY not set, skipping gRPC authentication")
		return handler(ctx, req)
	}

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Errorf(codes.Unauthenticated, "missing metadata")
	}

	apiKeys := md["x-api-key"]
	if len(apiKeys) == 0 {
		// Also check authorization header as fallback
		apiKeys = md["authorization"]
		if len(apiKeys) > 0 {
			// Strip "Bearer " prefix if present
			apiKeys[0] = strings.TrimPrefix(apiKeys[0], "Bearer ")
		}
	}

	if len(apiKeys) == 0 || apiKeys[0] != expectedKey {
		log.Printf("Unauthorized gRPC request: %s", info.FullMethod)
		return nil, status.Errorf(codes.Unauthenticated, "invalid or missing API key")
	}

	return handler(ctx, req)
}

func (a *App) Run() {
	httpPort := getEnv("PORT", "8080")
	grpcPort := getEnv("GRPC_PORT", "9090")

	// --- HTTP server ---
	httpMux := http.NewServeMux()
	httpMux.HandleFunc("/health", a.healthHandler)
	httpMux.Handle("/", webapp.Handler(a.DB, log.Default()))
	httpServer := &http.Server{Handler: httpMux}

	httpLis, err := net.Listen("tcp", ":"+httpPort)
	if err != nil {
		log.Fatalf("Failed to listen on HTTP port %s: %v", httpPort, err)
	}

	// --- gRPC server ---
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(grpcAuthInterceptor),
	)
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

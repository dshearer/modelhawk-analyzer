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
	_ "github.com/lib/pq"
	"github.com/soheilhy/cmux"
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

func (a *App) rootHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Welcome to ModelHawk Analyzer",
		"version": "1.0.0",
	})
}

// apiKeyMiddleware checks for valid API key in X-API-Key header
func apiKeyMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		expectedKey := os.Getenv("API_KEY")

		if expectedKey == "" {
			log.Println("Warning: API_KEY not set, skipping authentication")
			next.ServeHTTP(w, r)
			return
		}

		if apiKey == "" || apiKey != expectedKey {
			log.Printf("Unauthorized request from %s", r.RemoteAddr)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Unauthorized - valid X-API-Key header required",
			})
			return
		}

		next.ServeHTTP(w, r)
	}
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
	port := getEnv("PORT", "8080")

	// Create listener
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", port, err)
	}

	log.Printf("Server starting on port %s (HTTP and gRPC)", port)

	// Create a cmux to multiplex HTTP and gRPC on the same port
	m := cmux.New(lis)

	// Match HTTP/1.x connections first
	httpListener := m.Match(cmux.HTTP1Fast())

	// Everything else is gRPC/HTTP2 (arrives as h2c after NLB TLS termination)
	grpcListener := m.Match(cmux.Any())

	// Setup HTTP server with API key middleware
	http.HandleFunc("/", apiKeyMiddleware(a.rootHandler))
	http.HandleFunc("/health", a.healthHandler) // Health check doesn't require auth
	httpServer := &http.Server{}

	// Setup gRPC server with auth interceptor
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(grpcAuthInterceptor),
	)

	// Register the protoserver service
	pb.RegisterNotifyServiceServer(grpcServer, protoserver.NewServer(log.Default(), a.DB))

	// Register health check service for gRPC
	healthServer := health.NewServer()
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(grpcServer, healthServer)

	// Enable reflection for grpcurl and other tools
	reflection.Register(grpcServer)

	// Start servers in goroutines
	go func() {
		log.Printf("Starting gRPC server on port %s", port)
		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	go func() {
		log.Printf("Starting HTTP server on port %s", port)
		if err := httpServer.Serve(httpListener); err != nil {
			log.Fatalf("Failed to serve HTTP: %v", err)
		}
	}()

	// Start multiplexer
	if err := m.Serve(); err != nil {
		log.Fatalf("Failed to serve: %v", err)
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

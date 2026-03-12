package protoserver

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"os"
	"testing"
	"time"

	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
	pb "github.com/dshearer/modelhawk/gen/go/v0"
	"github.com/dylan/modelhawk-analyzer/models"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

// TestDB holds the test database connection
var testDB *sql.DB

// TestMain sets up and tears down the test database
func TestMain(m *testing.M) {
	var err error
	
	// Connect to test database
	// Expects postgres-test container to be running on port 5433
	dsn := "host=localhost port=5433 user=testuser password=testpass dbname=testdb sslmode=disable"
	testDB, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to test database: %v", err)
	}
	
	// Wait for database to be ready
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	for {
		if err := testDB.PingContext(ctx); err == nil {
			break
		}
		select {
		case <-ctx.Done():
			log.Fatalf("Database didn't become ready in time: %v", ctx.Err())
		case <-time.After(100 * time.Millisecond):
			// retry
		}
	}
	
	// Set up SQLBoiler
	boil.SetDB(testDB)
	
	// Run tests
	code := m.Run()
	
	// Cleanup
	testDB.Close()
	
	os.Exit(code)
}

// cleanupDB clears all tables before each test
func cleanupDB(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	
	_, err := testDB.ExecContext(ctx, "TRUNCATE TABLE tool_calls, responses RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatalf("Failed to cleanup database: %v", err)
	}
}

// newTestServer creates a new server instance for testing
func newTestServer() *Server {
	return &Server{
		logger: *log.New(os.Stdout, "TEST: ", log.LstdFlags),
		db:     testDB,
	}
}

func TestWillCallTool(t *testing.T) {
	cleanupDB(t)
	server := newTestServer()
	ctx := context.Background()
	
	req := &pb.WillCallToolRequest{
		App: &pb.Application{
			Value: stringPtr("test-app"),
		},
		Tool: &pb.ToolInfo{
			Name: stringPtr("test-tool"),
		},
		Args: map[string]string{"key": "value"},
	}
	
	resp, err := server.WillCallTool(ctx, req)
	
	require.NoError(t, err)
	require.Equal(t, pb.ServiceStatusResponse_RESULT_OK, resp.GetResult())
	require.Equal(t, "ok", resp.GetMsg())
}

func TestDidCallTool_Success(t *testing.T) {
	cleanupDB(t)
	server := newTestServer()
	ctx := context.Background()
	
	toolParams := []*pb.ToolParamInfo{
		{
			Name: stringPtr("schema"),
			Type: stringPtr("string"),
			Desc: stringPtr("Schema name"),
		},
		{
			Name: stringPtr("table"),
			Type: stringPtr("string"),
			Desc: stringPtr("Table name"),
		},
	}
	
	callArgs := map[string]string{
		"id":   "123",
		"name": "test-user",
	}
	
	req := &pb.DidCallToolRequest{
		App: &pb.Application{
			Value: stringPtr("test-app"),
		},
		Tool: &pb.ToolInfo{
			Name: stringPtr("database_query"),
			Desc: stringPtr("Query the database"),
			Args: toolParams,
		},
		Args:   callArgs,
		Result: stringPtr("success"),
	}
	
	resp, err := server.DidCallTool(ctx, req)
	
	require.NoError(t, err)
	require.Equal(t, pb.ServiceStatusResponse_RESULT_OK, resp.GetResult())
	
	// Verify the tool call was inserted into the database
	calls, err := models.ToolCalls(
		qm.Where("app = ?", "test-app"),
		qm.Where("name = ?", "database_query"),
	).All(ctx, testDB)
	
	require.NoError(t, err)
	require.Len(t, calls, 1)
	
	call := calls[0]
	
	// Verify fields
	require.Equal(t, "test-app", call.App)
	require.Equal(t, "database_query", call.Name)
	require.True(t, call.Description.Valid)
	require.Equal(t, "Query the database", call.Description.String)
	require.True(t, call.Result.Valid)
	require.Equal(t, "success", call.Result.String)
	
	// Verify JSON fields - params contains the tool parameter definitions
	var params []interface{}
	require.NoError(t, json.Unmarshal(call.Params, &params))
	require.Len(t, params, 2)
	
	// Verify args contains the actual values
	var args map[string]interface{}
	require.NoError(t, json.Unmarshal(call.Args, &args))
	require.Equal(t, "123", args["id"])
	require.Equal(t, "test-user", args["name"])
	
	// Verify timestamps
	require.False(t, call.CalledAt.IsZero())
	require.False(t, call.CreatedAt.IsZero())
}

func TestDidCallTool_WithoutOptionalFields(t *testing.T) {
	cleanupDB(t)
	server := newTestServer()
	ctx := context.Background()
	
	req := &pb.DidCallToolRequest{
		App: &pb.Application{
			Value: stringPtr("minimal-app"),
		},
		Tool: &pb.ToolInfo{
			Name: stringPtr("simple_tool"),
			Desc: nil, // No description
			Args: nil, // No parameters
		},
		Args:   map[string]string{"query": "SELECT 1"},
		Result: nil, // No result
	}
	
	resp, err := server.DidCallTool(ctx, req)
	
	require.NoError(t, err)
	require.Equal(t, pb.ServiceStatusResponse_RESULT_OK, resp.GetResult())
	
	// Verify the tool call was inserted
	calls, err := models.ToolCalls(
		qm.Where("app = ?", "minimal-app"),
	).All(ctx, testDB)
	
	require.NoError(t, err)
	require.Len(t, calls, 1)
	
	call := calls[0]
	
	// Verify optional fields are null
	require.False(t, call.Description.Valid, "description should be null")
	require.False(t, call.Result.Valid, "result should be null")
}

func TestDidSendResponse_Success(t *testing.T) {
	cleanupDB(t)
	server := newTestServer()
	ctx := context.Background()
	
	contextMessages := []*pb.Message{
		{
			Role:    stringPtr("user"),
			Content: stringPtr("What is the status?"),
		},
		{
			Role:    stringPtr("assistant"),
			Content: stringPtr("Let me check..."),
		},
	}
	
	responseMessage := &pb.Message{
		Role:    stringPtr("assistant"),
		Content: stringPtr("Operation completed successfully with 42 items"),
	}
	
	req := &pb.DidSendResponseRequest{
		App: &pb.Application{
			Value: stringPtr("response-app"),
		},
		Context:  contextMessages,
		Response: responseMessage,
	}
	
	resp, err := server.DidSendResponse(ctx, req)
	
	require.NoError(t, err)
	require.Equal(t, pb.ServiceStatusResponse_RESULT_OK, resp.GetResult())
	
	// Verify the response was inserted into the database
	responses, err := models.Responses(
		qm.Where("app = ?", "response-app"),
	).All(ctx, testDB)
	
	require.NoError(t, err)
	require.Len(t, responses, 1)
	
	response := responses[0]
	
	// Verify fields
	require.Equal(t, "response-app", response.App)
	
	// Verify context JSON (should be an array of messages)
	var ctxMessages []interface{}
	require.NoError(t, json.Unmarshal(response.Context, &ctxMessages))
	require.Len(t, ctxMessages, 2)
	
	// Verify response message JSON
	var msgData map[string]interface{}
	require.NoError(t, json.Unmarshal(response.Message, &msgData))
	require.Equal(t, "assistant", msgData["role"])
	require.Equal(t, "Operation completed successfully with 42 items", msgData["content"])
	
	// Verify timestamps
	require.False(t, response.SentAt.IsZero())
	require.False(t, response.CreatedAt.IsZero())
}

func TestDidSendResponse_MultipleResponses(t *testing.T) {
	cleanupDB(t)
	server := newTestServer()
	ctx := context.Background()
	
	// Insert multiple responses
	for i := 0; i < 3; i++ {
		contextMessages := []*pb.Message{
			{
				Role:    stringPtr("user"),
				Content: stringPtr("Request number "),
			},
		}
		
		responseMessage := &pb.Message{
			Role:    stringPtr("assistant"),
			Content: stringPtr("Response number "),
		}
		
		req := &pb.DidSendResponseRequest{
			App: &pb.Application{
				Value: stringPtr("multi-app"),
			},
			Context:  contextMessages,
			Response: responseMessage,
		}
		
		_, err := server.DidSendResponse(ctx, req)
		require.NoError(t, err, "DidSendResponse %d should not error", i)
	}
	
	// Verify all responses were inserted
	responses, err := models.Responses(
		qm.Where("app = ?", "multi-app"),
		qm.OrderBy("id ASC"),
	).All(ctx, testDB)
	
	require.NoError(t, err)
	require.Len(t, responses, 3)
	
	// Verify all responses were inserted correctly
	for _, response := range responses {
		require.Equal(t, "multi-app", response.App)
	}
}

func TestDidCallTool_MultipleToolCalls(t *testing.T) {
	cleanupDB(t)
	server := newTestServer()
	ctx := context.Background()
	
	tools := []string{"tool_a", "tool_b", "tool_c"}
	
	for _, toolName := range tools {
		req := &pb.DidCallToolRequest{
			App: &pb.Application{
				Value: stringPtr("multi-tool-app"),
			},
			Tool: &pb.ToolInfo{
				Name: &toolName,
				Args: nil,
			},
			Args: map[string]string{"tool": toolName},
		}
		
		_, err := server.DidCallTool(ctx, req)
		require.NoError(t, err, "DidCallTool for %s should not error", toolName)
	}
	
	// Verify all tool calls were inserted
	calls, err := models.ToolCalls(
		qm.Where("app = ?", "multi-tool-app"),
		qm.OrderBy("name ASC"),
	).All(ctx, testDB)
	
	require.NoError(t, err)
	require.Len(t, calls, 3)
	
	for i, call := range calls {
		require.Equal(t, tools[i], call.Name)
	}
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
}

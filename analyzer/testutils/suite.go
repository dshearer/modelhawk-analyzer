package testutils

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/suite"
)

const (
	testDBHostConnStr = "postgres://testuser:testpass@localhost:5433/postgres?sslmode=disable"
	testDBContainer   = "modelhawk-test-db"
)

type DBSuite struct {
	suite.Suite
	DB               *sql.DB
	dbName           string
	dbConnStr        string
	composeCommand   []string
	startedContainer bool
}

func (s *DBSuite) SetupSuite() {
	repoRoot := s.repoRoot()
	s.startDockerPostgres(repoRoot)
	s.dbName = fmt.Sprintf("testdb_%d_%d", os.Getpid(), time.Now().UnixNano())
	s.createTestDatabase(s.dbName)
	s.applyMigrations(repoRoot, s.dbName)
	s.dbConnStr = fmt.Sprintf("postgres://testuser:testpass@localhost:5433/%s?sslmode=disable", s.dbName)

	db, err := sql.Open("postgres", s.dbConnStr)
	s.NoError(err, "failed to open postgres connection")
	s.T().Cleanup(func() { _ = db.Close() })

	deadline := time.Now().Add(30 * time.Second)
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		err = db.PingContext(ctx)
		cancel()
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			s.FailNowf("postgres did not become ready in time", "%v", err)
		}
		time.Sleep(500 * time.Millisecond)
	}
	s.DB = db
}

func (s *DBSuite) TearDownSuite() {
	if s.DB != nil {
		s.NoError(s.DB.Close(), "failed to close test database")
	}
	if s.dbName != "" {
		s.dropTestDatabase(s.dbName)
	}
}

func (s *DBSuite) repoRoot() string {
	_, thisFile, _, ok := runtime.Caller(0)
	s.Require().True(ok, "failed to resolve source path")
	return filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
}

func (s *DBSuite) detectComposeCommand(repoRoot string) []string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := s.runCommand(ctx, repoRoot, "docker", "compose", "version"); err == nil {
		return []string{"docker", "compose"}
	}
	if _, err := s.runCommand(ctx, repoRoot, "docker-compose", "version"); err == nil {
		return []string{"docker-compose"}
	}
	s.FailNow("docker compose is not available; install Docker and Compose to run DB-backed tests")
	return nil
}

func (s *DBSuite) startDockerPostgres(repoRoot string) {
	s.composeCommand = s.detectComposeCommand(repoRoot)

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	_, err := s.runCompose(ctx, repoRoot, "-f", filepath.Join(repoRoot, "docker-compose.test.yml"), "up", "-d")
	if err != nil && !strings.Contains(err.Error(), "container name \"/modelhawk-test-db\" is already in use") {
		s.Require().NoError(err, "failed to start test database container")
	}
	s.startedContainer = true

	deadline := time.Now().Add(30 * time.Second)
	for {
		checkCtx, checkCancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, err := s.runCommand(
			checkCtx,
			repoRoot,
			"docker",
			"exec",
			testDBContainer,
			"pg_isready",
			"-U",
			"testuser",
			"-d",
			"testdb",
		)
		checkCancel()
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			s.FailNowf("postgres did not become ready in time", "%v", err)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func (s *DBSuite) applyMigrations(repoRoot string, dbName string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	networkName, err := s.runCommand(
		ctx,
		repoRoot,
		"docker",
		"inspect",
		"-f",
		"{{range $k, $v := .NetworkSettings.Networks}}{{$k}}{{end}}",
		testDBContainer,
	)
	s.Require().NoError(err, "failed to get test DB network")

	migrateCtx, migrateCancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer migrateCancel()
	_, err = s.runCommand(
		migrateCtx,
		repoRoot,
		"docker",
		"run",
		"--rm",
		"--network",
		networkName,
		"-v",
		fmt.Sprintf("%s:/workspace", repoRoot),
		"migrate/migrate:v4.18.3",
		"-path",
		"/workspace/db/migrations",
		"-database",
		fmt.Sprintf("postgres://testuser:testpass@modelhawk-test-db:5432/%s?sslmode=disable", dbName),
		"up",
	)
	s.Require().NoError(err, "failed to apply test database migrations")
}

func (s *DBSuite) createTestDatabase(dbName string) {
	adminDB, err := sql.Open("postgres", testDBHostConnStr)
	s.Require().NoError(err, "failed to open postgres admin connection")
	defer func() { _ = adminDB.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err = adminDB.ExecContext(ctx, fmt.Sprintf("CREATE DATABASE %q", dbName))
	s.Require().NoError(err, "failed to create test database %q", dbName)
}

func (s *DBSuite) dropTestDatabase(dbName string) {
	adminDB, err := sql.Open("postgres", testDBHostConnStr)
	s.Require().NoError(err, "failed to open postgres admin connection")
	defer func() { _ = adminDB.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, err = adminDB.ExecContext(ctx,
		`SELECT pg_terminate_backend(pid)
		 FROM pg_stat_activity
		 WHERE datname = $1 AND pid <> pg_backend_pid()`,
		dbName,
	)
	s.Require().NoError(err, "failed to terminate connections for test database %q", dbName)

	_, err = adminDB.ExecContext(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %q", dbName))
	s.Require().NoError(err, "failed to drop test database %q", dbName)
}

func (s *DBSuite) runCommand(ctx context.Context, dir string, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	trimmed := strings.TrimSpace(string(output))
	if err != nil {
		if trimmed == "" {
			return "", fmt.Errorf("%s %s failed: %w", name, strings.Join(args, " "), err)
		}
		return "", fmt.Errorf("%s %s failed: %w: %s", name, strings.Join(args, " "), err, trimmed)
	}
	return trimmed, nil
}

func (s *DBSuite) runCompose(ctx context.Context, dir string, args ...string) (string, error) {
	fullArgs := append(append([]string{}, s.composeCommand[1:]...), args...)
	return s.runCommand(ctx, dir, s.composeCommand[0], fullArgs...)
}

func (s *DBSuite) SetupTest() {
	_, err := s.DB.Exec(`
		TRUNCATE TABLE
			conversations,
			messages,
			responses,
			tool_calls,
			webauthn_credentials,
			users
		RESTART IDENTITY CASCADE
	`)
	s.Require().NoError(err, "failed to clear test tables")
}

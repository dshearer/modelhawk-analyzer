package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	_ "github.com/lib/pq"
	"github.com/spf13/cobra"
)

// Config holds database connection settings loaded from the config file.
type Config struct {
	Host     string `toml:"host"`
	Port     string `toml:"port"`
	User     string `toml:"user"`
	Password string `toml:"password"`
	DBName   string `toml:"dbname"`
	SSLMode  string `toml:"sslmode"`
}

// merge overlays non-empty environment variables onto the config.
func (c *Config) merge(env dbEnv) {
	if env.host != "" {
		c.Host = env.host
	}
	if env.port != "" {
		c.Port = env.port
	}
	if env.user != "" {
		c.User = env.user
	}
	if env.password != "" {
		c.Password = env.password
	}
	if env.dbname != "" {
		c.DBName = env.dbname
	}
	if env.sslmode != "" {
		c.SSLMode = env.sslmode
	}
}

func (c Config) validate() error {
	missing := []string{}
	if c.Host == "" {
		missing = append(missing, "host")
	}
	if c.Port == "" {
		missing = append(missing, "port")
	}
	if c.User == "" {
		missing = append(missing, "user")
	}
	if c.Password == "" {
		missing = append(missing, "password")
	}
	if c.DBName == "" {
		missing = append(missing, "dbname")
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required config fields: %v", missing)
	}
	return nil
}

// dbEnv holds raw environment variable values for DB connection.
type dbEnv struct {
	host, port, user, password, dbname, sslmode string
}

func envFromOS() dbEnv {
	return dbEnv{
		host:     os.Getenv("DB_HOST"),
		port:     os.Getenv("DB_PORT"),
		user:     os.Getenv("DB_USER"),
		password: os.Getenv("DB_PASSWORD"),
		dbname:   os.Getenv("DB_NAME"),
		sslmode:  os.Getenv("DB_SSLMODE"),
	}
}

func main() {
	log.SetFlags(0)

	root := &cobra.Command{
		Use:   "modelhawk-cli",
		Short: "ModelHawk Analyzer administration tool",
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}

	openDB := func(cmd *cobra.Command) (*sql.DB, error) {
		cfg, err := loadConfig()
		if err != nil {
			return nil, err
		}
		cfg.merge(envFromOS())
		if err := cfg.validate(); err != nil {
			return nil, err
		}
		return connectDB(cfg)
	}

	root.AddCommand(usersCmd(openDB))
	root.AddCommand(remakeConvsCmd(openDB))
	root.AddCommand(copilotCmd(openDB))
	root.AddCommand(dbCmd(openDB))

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

// loadConfig reads ~/.config/modelhawk/cli.toml.
// If the file doesn't exist, an empty config is returned (env vars can fill it in).
func loadConfig() (Config, error) {
	path, err := configFilePath()
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return Config{SSLMode: "disable"}, nil
	}

	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return Config{}, fmt.Errorf("failed to parse config file %s: %w", path, err)
	}

	if cfg.SSLMode == "" {
		cfg.SSLMode = "disable"
	}
	return cfg, nil
}

func configFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not determine home directory: %w", err)
	}
	return filepath.Join(home, ".config", "modelhawk", "cli.toml"), nil
}

func connectDB(c Config) (*sql.DB, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	return db, nil
}

// usersCmd returns the "users" subcommand.
func usersCmd(openDB func(*cobra.Command) (*sql.DB, error)) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "users",
		Short: "Manage users",
	}
	cmd.AddCommand(usersListCmd(openDB))
	return cmd
}

// usersListCmd returns the "users list" subcommand.
func usersListCmd(openDB func(*cobra.Command) (*sql.DB, error)) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all users",
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := openDB(cmd)
			if err != nil {
				return err
			}
			defer db.Close()

			rows, err := db.QueryContext(cmd.Context(),
				`SELECT id, name, created_at FROM users ORDER BY created_at`)
			if err != nil {
				return fmt.Errorf("query failed: %w", err)
			}
			defer rows.Close()

			fmt.Printf("%-36s  %-30s  %s\n", "ID", "NAME", "CREATED AT")
			fmt.Printf("%-36s  %-30s  %s\n", "----", "----", "----------")
			for rows.Next() {
				var id, name, createdAt string
				if err := rows.Scan(&id, &name, &createdAt); err != nil {
					return fmt.Errorf("scan failed: %w", err)
				}
				fmt.Printf("%-36s  %-30s  %s\n", id, name, createdAt)
			}
			return rows.Err()
		},
	}
}

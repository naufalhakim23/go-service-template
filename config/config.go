package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type (
	Config struct {
		Application Application
		Database    Database
	}

	Application struct {
		Name string
		Env  string
		Port string
	}

	Database struct {
		DSN             string
		MaxOpenConns    int
		MaxIdleConns    int
		ConnMaxLifetime time.Duration
	}
)

// LoadConfiguration reads fileName when it exists, then the process environment.
// A missing file is not an error: in a container the values come from the
// environment and there is no .env to read.
func LoadConfiguration(fileName string) (*Config, error) {
	if _, err := os.Stat(fileName); err == nil {
		if err := godotenv.Load(fileName); err != nil {
			return nil, err
		}
	}

	return &Config{
		Application: Application{
			Name: GetEnv("APP_NAME", "go-service"),
			Env:  GetEnv("APP_ENV", "development"),
			Port: GetEnv("APP_PORT", "8080"),
		},
		Database: Database{
			DSN:             GetEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"),
			MaxOpenConns:    getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvAsInt("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: getEnvAsDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute),
		},
	}, nil
}

func GetEnv(key string, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return defaultVal
}

func getEnvAsInt(name string, defaultVal int) int {
	if value, err := strconv.Atoi(GetEnv(name, "")); err == nil {
		return value
	}

	return defaultVal
}

func getEnvAsDuration(name string, defaultVal time.Duration) time.Duration {
	if value, err := time.ParseDuration(GetEnv(name, "")); err == nil {
		return value
	}

	return defaultVal
}

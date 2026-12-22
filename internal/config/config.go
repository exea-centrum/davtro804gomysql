package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type MySQLConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	TLS_CA   string
}

type ServerConfig struct {
	Address string
}

type Config struct {
	MySQL  MySQLConfig
	Server ServerConfig
}

func Load() (*Config, error) {
	password, err := getSecret("MYSQL_PASSWORD", "MYSQL_PASSWORD_FILE")
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		MySQL: MySQLConfig{
			Host:     getEnv("MYSQL_HOST", "localhost"),
			Port:     getEnv("MYSQL_PORT", "3306"),
			User:     getEnv("MYSQL_USER", "davtro"),
			Password: password,
			DBName:   getEnv("MYSQL_DB", "davtro"),
			SSLMode:  getEnv("MYSQL_SSLMODE", "false"),
			TLS_CA:   getEnv("MYSQL_TLS_CA", ""),
		},
		Server: ServerConfig{
			Address: getEnv("SERVER_ADDRESS", ":8080"),
		},
	}
	return cfg, nil
}

func getSecret(envKey, fileEnvKey string) (string, error) {
	value, hasValue := os.LookupEnv(envKey)
	file := os.Getenv(fileEnvKey)
	if hasValue && file != "" {
		return "", fmt.Errorf("%s and %s cannot both be set", envKey, fileEnvKey)
	}
	if hasValue {
		if value == "" {
			return "", fmt.Errorf("%s must not be empty", envKey)
		}
		return value, nil
	}
	if file == "" {
		return "", fmt.Errorf("either %s or %s must be set", envKey, fileEnvKey)
	}

	data, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", fileEnvKey, err)
	}
	password := strings.TrimRight(string(data), "\r\n")
	if password == "" {
		return "", fmt.Errorf("%s contains an empty value", fileEnvKey)
	}
	return password, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func (c *Config) DSN() string {
	tlsMode := c.MySQL.SSLMode
	if c.MySQL.TLS_CA != "" {
		tlsMode = "custom"
	}
	return c.MySQL.User + ":" + c.MySQL.Password + "@tcp(" + c.MySQL.Host + ":" + c.MySQL.Port + ")/" + c.MySQL.DBName + "?parseTime=true&tls=" + tlsMode
}

var AppStartTime = time.Now()

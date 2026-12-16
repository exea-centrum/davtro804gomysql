package config

import (
	"os"
	"time"
)

type MySQLConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type ServerConfig struct {
	Address string
}

type Config struct {
	MySQL  MySQLConfig
	Server ServerConfig
}

func Load() (*Config, error) {
	cfg := &Config{
		MySQL: MySQLConfig{
			Host:     getEnv("MYSQL_HOST", "localhost"),
			Port:     getEnv("MYSQL_PORT", "3306"),
			User:     getEnv("MYSQL_USER", "winpro"),
			Password: getEnv("MYSQL_PASSWORD", "winpro"),
			DBName:   getEnv("MYSQL_DB", "winpro"),
			SSLMode:  getEnv("MYSQL_SSLMODE", "disable"),
		},
		Server: ServerConfig{
			Address: getEnv("SERVER_ADDRESS", ":8080"),
		},
	}
	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// DSN returns MySQL data source name for go-sql-driver/mysql
func (c *Config) DSN() string {
	return c.MySQL.User + ":" + c.MySQL.Password + "@tcp(" + c.MySQL.Host + ":" + c.MySQL.Port + ")/" + c.MySQL.DBName + "?parseTime=true&tls=" + c.MySQL.SSLMode
}

// AppStartTime records when the application started (ported from WinPro InfoUsr / system init)
var AppStartTime = time.Now()
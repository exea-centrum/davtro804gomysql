package database

import (
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

type DB struct {
	*sqlx.DB
}

type MySQLConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	TLS_CA   string
}

func New(cfg MySQLConfig) (*DB, error) {
	if cfg.TLS_CA != "" {
		if err := registerTLSCustom(cfg.TLS_CA, cfg.Host); err != nil {
			return nil, fmt.Errorf("register tls: %w", err)
		}
	}

	tlsMode := cfg.SSLMode
	if cfg.TLS_CA != "" {
		tlsMode = "custom"
	}

	dsn := cfg.User + ":" + cfg.Password + "@tcp(" + cfg.Host + ":" + cfg.Port + ")/" + cfg.DBName + "?parseTime=true&tls=" + tlsMode

	sqlDB, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("sql open: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("sql ping: %w", err)
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)

	log.Println("Connected to MySQL database:", cfg.DBName)
	return &DB{sqlx.NewDb(sqlDB, "mysql")}, nil
}

func registerTLSCustom(caFile, serverName string) error {
	pem, err := os.ReadFile(caFile)
	if err != nil {
		return fmt.Errorf("read ca file %s: %w", caFile, err)
	}

	rootCertPool := x509.NewCertPool()
	if !rootCertPool.AppendCertsFromPEM(pem) {
		return fmt.Errorf("failed to append CA cert from %s", caFile)
	}

	mysql.RegisterTLSConfig("custom", &tls.Config{
		RootCAs:    rootCertPool,
		ServerName: serverName,
	})
	return nil
}

package db

import (
	"database/sql"
	"fmt"
	"time"

	"crud-golang/config"

	_ "github.com/microsoft/go-mssqldb"
)

// Connect abre la conexión a SQL Server utilizando la configuración indicada.
func Connect(cfg config.DBConfig) (*sql.DB, error) {
	connStr := cfg.ConnectionString()
	sqlDB, err := sql.Open("sqlserver", connStr)
	if err != nil {
		return nil, fmt.Errorf("no se pudo abrir la conexión: %w", err)
	}

	// Ajustamos un timeout razonable para verificar la conexión real.
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("no se pudo conectar a SQL Server: %w", err)
	}

	return sqlDB, nil
}

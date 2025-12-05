package config

import (
	"fmt"
	"os"
)

// DBConfig representa los valores necesarios para abrir la conexión a SQL Server.
type DBConfig struct {
	Server   string
	Port     string
	User     string
	Password string
	Database string
}

// LoadDBConfig lee variables de entorno y si no existen aplica valores por defecto.
func LoadDBConfig() DBConfig {

	cfg := DBConfig{
		Server:   getEnvOrDefault("SQLSERVER_HOST", "localhost"),
		Port:     getEnvOrDefault("SQLSERVER_PORT", "1433"),
		User:     getEnvOrDefault("SQLSERVER_USER", "sa"),
		Password: getEnvOrDefault("SQLSERVER_PASSWORD", "Yourpassword"),
		Database: getEnvOrDefault("SQLSERVER_DATABASE", "EscuelaDB"),
	}

	return cfg
}

// ConnectionString construye un string de conexión para el driver oficial.
func (c DBConfig) ConnectionString() string {
	return fmt.Sprintf("sqlserver://%s:%s@%s:%s?database=%s&encrypt=disable",
		c.User, c.Password, c.Server, c.Port, c.Database)
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return defaultValue
}

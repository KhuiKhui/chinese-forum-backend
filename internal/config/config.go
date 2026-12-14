package config

import (
	"os"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

// Load loads the config with the appropriate env vars
func Load() (*mysql.Config, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	cfg := mysql.NewConfig()
	cfg.User = os.Getenv("DBUSER")
	cfg.Passwd = os.Getenv("DBPASS")
	cfg.Net = "tcp"
	cfg.DBName = os.Getenv("DBNAME")

	return cfg, nil
}

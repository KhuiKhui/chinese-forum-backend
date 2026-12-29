// Package database provides methods relating to setting up/manipulating the database
package database

import (
	"database/sql"
	"fmt"

	"github.com/KhuiKhui/chinese-forum-backend/internal/config"
)

// Database defines the database struct
type Database struct {
	Records *sql.DB
}

// GetDB attempts to connect to the DB
func GetDB() (*Database, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	pingErr := db.Ping()
	if pingErr != nil {
		return nil, pingErr
	}

	db.SetMaxOpenConns(2)

	fmt.Println("Connection secured!")

	return &Database{Records: db}, nil
}

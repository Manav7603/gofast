package main

import (
	"database/sql"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func initDB() error {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "root@tcp(localhost:3306)/__PROJECT_NAME__"
	}
	var err error
	DB, err = sql.Open("mysql", connStr)
	if err != nil {
		return err
	}
	return DB.Ping()
}

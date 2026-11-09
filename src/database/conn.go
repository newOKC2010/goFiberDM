package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() *sql.DB {
	if DB != nil {
		return DB
	}

	dbURL := os.Getenv("DB_URL_DM")
	if dbURL == "" {
		log.Fatal("DB_URL_DM is not set")
	}

	var err error
	DB, err = sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("connect database DM failed: %v", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatalf("connect database DM failed (ping): %v", err)
	}

	log.Println("connect database DM success")

	createModel := os.Getenv("CREATE_MODEL_DM")
	if createModel == "true" {
		log.Println("Creating DM tables...")
		if err := CreateTables(DB); err != nil {
			log.Fatalf("Failed to create DM tables: %v", err)
		}
		log.Println("DM tables created successfully")
	} else {
		log.Println("DM model creation skipped (CREATE_MODEL_DM=false)")
	}

	return DB
}

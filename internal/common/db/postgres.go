package db

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(host, port, user, pass, name string) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, pass, name,
	)

	var db *gorm.DB
	var err error

	for i := 1; i <= 10; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			log.Println("PostgreSQL connected")
			return db
		}

		log.Printf("DB not ready (attempt %d), retrying...\n", i)
		time.Sleep(3 * time.Second)
	}

	log.Fatal("Failed to connect to DB after retries:", err)
	return nil
}

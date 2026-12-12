package config

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Jakarta",
		App.DBHost, App.DBPort, App.DBUser, App.DBPassword, App.DBName,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatalf("[database] gagal connect: %v", err)
	}

	// Cap the pool well below Postgres's own max_connections so a burst of
	// concurrent requests queues here instead of getting hard-rejected by
	// Postgres ("sorry, too many clients already") — that rejection was
	// previously surfacing as a flood of 500s under load (confirmed via a
	// JMeter run: 1000 concurrent /api/auth/login hits against a
	// never-capped pool produced ~70% failures once Postgres's
	// max_connections=100 was exceeded).
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("[database] gagal mengambil *sql.DB: %v", err)
	}
	sqlDB.SetMaxOpenConns(int(App.DBMaxOpenConns))
	sqlDB.SetMaxIdleConns(int(App.DBMaxIdleConns))
	sqlDB.SetConnMaxLifetime(time.Duration(App.DBConnMaxLifetimeMinutes) * time.Minute)
	sqlDB.SetConnMaxIdleTime(time.Duration(App.DBConnMaxIdleMinutes) * time.Minute)

	DB = db
	log.Printf("[database] terkoneksi ke postgres (pool: max_open=%d max_idle=%d)", App.DBMaxOpenConns, App.DBMaxIdleConns)
}

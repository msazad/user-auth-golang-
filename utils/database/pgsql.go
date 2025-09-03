// utils/database/postgres.go
package database

import (
	"fmt"
	"log"
	"sync"

	"github.com/spf13/viper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	pgOnce  sync.Once
	PgSQLDB *gorm.DB
	
)

func GetInstancePostgres() *gorm.DB {
	pgOnce.Do(func() {
		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
			viper.GetString("database.host"),
			viper.GetString("database.user"),
			viper.GetString("database.password"),
			viper.GetString("database.dbname"),
			viper.GetString("database.port"))

		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			log.Printf("Failed to connect to database: %v", err)
			return
		}

		sqlDB, err := db.DB()
		if err != nil {
			log.Printf("Failed to get database instance: %v", err)
			return
		}

		// Configure connection pool
		sqlDB.SetMaxIdleConns(2)
		sqlDB.SetMaxOpenConns(10)

	
		PgSQLDB = db
	})

	return PgSQLDB
}

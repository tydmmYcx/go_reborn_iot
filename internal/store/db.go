package store

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

type DBConfig struct {
	Type     string //"postgres", "sqlite"
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

func InitDB(cfg DBConfig) error {
	var (
		dialector gorm.Dialector
		err       error
	)

	switch cfg.Type {
	case "postgres":
		dsn := fmt.Sprintf(
			"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Shanghai",
			cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName,
		)
		dialector = postgres.Open(dsn)

	case "sqlite":
		dsn := fmt.Sprintf("%s.db", cfg.DBName)
		dialector = sqlite.Open(dsn)

	default:
		return fmt.Errorf("unsupported database type: %s", cfg.Type)
	}

	DB, err = gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect database: %w", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	//设置连接池
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(10 * time.Minute)

	log.Println("[OK] Database connected successfully: ", cfg.Type)
	return nil
}

func CloseDB() {
	if DB == nil {
		return
	}
	sqlDB, err := DB.DB()
	if err == nil {
		sqlDB.Close()
	}
	log.Println("[OK] Database connection closed.")
}

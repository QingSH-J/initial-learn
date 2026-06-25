package database

import (
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	_ "github.com/go-sql-driver/mysql"
	"myapp/internal/config"
)

func New(cfg *config.DatabaseConfig) (*sqlx.DB, error) {
	// 拼DSN
	// DSN格式: username:password@protocol(address)/dbname?param=value
	mysqlConfig := mysql.Config{
		User:            cfg.User,
		Passwd: 		 cfg.Password,
		Net:            "tcp",
		Addr:           fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		DBName:        cfg.Name,
		AllowNativePasswords: true,
		ParseTime:     true,
		Collation:    "utf8mb4_general_ci",
	}

	dsn := mysqlConfig.FormatDSN()

	// 連接數據庫
	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 設置連接池參數
	db.SetMaxOpenConns(25)                  // 最大打開的連接數
	db.SetMaxIdleConns(25)                  // 最大空閒的連接數
	db.SetConnMaxLifetime(5 * time.Minute)  // 連接最大存活時間

	return db, nil
}
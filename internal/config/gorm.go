package config

import (
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDatabase(v *viper.Viper, log *logrus.Logger) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=Asia/Jakarta",
		v.GetString("database.host"),
		v.GetInt("database.port"),
		v.GetString("database.username"),
		v.GetString("database.password"),
		v.GetString("database.name"),
		v.GetString("database.sslmode"),
	)

	lvl := logger.Silent
	if v.GetBool("app.debug") {
		lvl = logger.Info
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(lvl),
	})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get sql.DB: %v", err)
	}

	sqlDB.SetMaxOpenConns(v.GetInt("database.pool.max_open"))
	sqlDB.SetMaxIdleConns(v.GetInt("database.pool.max_idle"))
	sqlDB.SetConnMaxLifetime(time.Duration(v.GetInt("database.pool.max_lifetime_minutes")) * time.Minute)

	log.Info("database connected")
	return db
}

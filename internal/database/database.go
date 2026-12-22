package database

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"health-manegment/internal/model"
)

// Init 打开 SQLite 本地文件数据库并自动迁移表结构
func Init(dbPath string, initAccountUsername, initAccountPassword string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	// SQLite 单文件数据库只保留一个连接，避免并发写入锁库
	sqlDB.SetMaxOpenConns(1)

	if err := db.AutoMigrate(
		&model.Member{},
		&model.MedicalRecord{},
		&model.Attachment{},
		&model.HealthMetric{},
		&model.Account{},
		&model.Session{},
		&model.CheckupExam{},
		&model.CheckupIndicator{},
		&model.CheckupResult{},
		&model.CheckupAttachment{},
	); err != nil {
		return nil, err
	}
	if err := ensureDefaultAccount(db, initAccountUsername, initAccountPassword); err != nil {
		return nil, err
	}
	if err := ensureCheckupIndicators(db); err != nil {
		return nil, err
	}
	return db, nil
}

package database

import (
	"database/sql"
	"log"
	"todo-api/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

var DB *gorm.DB

func InitDatabase() {
	var err error
	// 使用modernc.org/sqlite纯Go驱动
	sqlDB, err := sql.Open("sqlite", "test.db")
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}

	// 使用GORM包装
	DB, err = gorm.Open(sqlite.Dialector{
		Conn: sqlDB,
	}, &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 自动迁移模型，创建或更新表结构
	err = DB.AutoMigrate(&models.User{}, &models.Todo{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	log.Println("Database connection established and migrated.")
}

package database

import (
	"library_system/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 创建数据库
func Init() (*gorm.DB, error) {
	dsn := "root:123456@tcp(127.0.0.1:3307)/library_system?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		TranslateError: true,
	})
	if err != nil {
		panic(err)
	}

	// 自动迁移，创建/更新表结构（不会删除列）
	if err := db.AutoMigrate(&model.User{}, &model.Book{}, &model.BorrowRecord{}); err != nil {
		panic(err)
	}

	if err := seedAdmin(db); err != nil {
		return nil, err
	}

	return db, nil
}

// 初始化默认管理员
func seedAdmin(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.User{}).Where("role = ?", model.RoleAdmin).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin := model.User{
		Username:     "admin",
		PasswordHash: string(hash),
		Role:         model.RoleAdmin,
	}
	return db.Create(&admin).Error
}

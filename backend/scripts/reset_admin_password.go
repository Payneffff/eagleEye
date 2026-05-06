package main

import (
	"eagleeye/internal/config"
	"eagleeye/internal/dao/postgres"
	"eagleeye/internal/model/entity"
	"eagleeye/internal/pkg/logger"
	"fmt"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	godotenv.Load()

	logger.Init()
	defer logger.Sync()

	logger.Info("Resetting admin password...")

	cfg := config.Load()

	db, err := postgres.NewDB(&cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect database", zap.Error(err))
	}
	defer db.Close()

	// 生成新密码哈希
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		logger.Fatal("Failed to hash password", zap.Error(err))
	}

	// 更新 admin 用户密码
	result := db.Model(&entity.User{}).Where("username = ?", "admin").Update("password", string(hashedPassword))
	if result.Error != nil {
		logger.Fatal("Failed to update password", zap.Error(result.Error))
	}

	if result.RowsAffected == 0 {
		// 如果没有找到 admin 用户，创建一个
		logger.Info("Admin user not found, creating new admin user...")
		
		// 先创建部门
		var dept entity.Dept
		if err := db.FirstOrCreate(&dept, entity.Dept{DeptName: "技术部"}).Error; err != nil {
			logger.Fatal("Failed to create dept", zap.Error(err))
		}

		admin := &entity.User{
			Username: "admin",
			Password: string(hashedPassword),
			Nickname: "管理员",
			Email:    "admin@eagleeye.com",
			Phone:    "13800138000",
			DeptID:   dept.ID,
			Status:   1,
		}
		if err := db.Create(admin).Error; err != nil {
			logger.Fatal("Failed to create admin", zap.Error(err))
		}
		logger.Info("Admin user created successfully", zap.Uint64("id", admin.ID))
	} else {
		logger.Info("Admin password reset successfully!")
	}

	fmt.Println("\n========================================")
	fmt.Println("账号: admin")
	fmt.Println("密码: admin123")
	fmt.Println("========================================")
}

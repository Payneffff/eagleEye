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

	logger.Info("Initializing database...")

	cfg := config.Load()

	db, err := postgres.NewDB(&cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect database", zap.Error(err))
	}
	defer db.Close()

	logger.Info("Migrating database schema...")
	if err := db.AutoMigrate(); err != nil {
		logger.Fatal("Failed to migrate database", zap.Error(err))
	}

	logger.Info("Seeding initial data...")
	if err := seedData(db); err != nil {
		logger.Fatal("Failed to seed data", zap.Error(err))
	}

	logger.Info("Database initialization completed!")
}

func seedData(db *postgres.DB) error {
	var count int64
	db.Model(&entity.User{}).Count(&count)
	if count > 0 {
		logger.Info("Data already exists, skipping seed")
		return nil
	}

	dept := &entity.Dept{
		DeptName: "技术部",
		Sort:     1,
		Status:   1,
	}
	if err := db.Create(dept).Error; err != nil {
		return fmt.Errorf("failed to create dept: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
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
		return fmt.Errorf("failed to create admin: %w", err)
	}

	role := &entity.Role{
		RoleName:    "超级管理员",
		RoleCode:    "super_admin",
		Description: "系统超级管理员",
		DataScope:   1,
		Status:      1,
	}
	if err := db.Create(role).Error; err != nil {
		return fmt.Errorf("failed to create role: %w", err)
	}

	userRole := &entity.UserRole{
		UserID: admin.ID,
		RoleID: role.ID,
	}
	if err := db.Create(userRole).Error; err != nil {
		return fmt.Errorf("failed to create user role: %w", err)
	}

	menus := []entity.Menu{
		{MenuName: "系统管理", MenuType: 1, Icon: "Settings", Path: "/system", Sort: 1, Status: 1},
		{ParentID: 1, MenuName: "用户管理", MenuType: 2, Icon: "Users", Path: "/users", Component: "views/users/index", Permission: "system:user:list", Sort: 1, Status: 1},
		{ParentID: 1, MenuName: "角色管理", MenuType: 2, Icon: "Shield", Path: "/roles", Component: "views/roles/index", Permission: "system:role:list", Sort: 2, Status: 1},
		{ParentID: 1, MenuName: "部门管理", MenuType: 2, Icon: "Building2", Path: "/depts", Component: "views/depts/index", Permission: "system:dept:list", Sort: 3, Status: 1},
		{ParentID: 1, MenuName: "操作日志", MenuType: 2, Icon: "ScrollText", Path: "/operation-log", Component: "views/operation-log/index", Permission: "system:log:list", Sort: 4, Status: 1},
		{ParentID: 1, MenuName: "系统设置", MenuType: 2, Icon: "Settings", Path: "/settings", Component: "views/settings/index", Permission: "system:config:list", Sort: 5, Status: 1},
		{MenuName: "设备管理", MenuType: 1, Icon: "Video", Path: "/device", Sort: 2, Status: 1},
		{ParentID: 7, MenuName: "设备列表", MenuType: 2, Icon: "Monitor", Path: "/devices", Component: "views/devices/index", Permission: "device:list", Sort: 1, Status: 1},
		{ParentID: 7, MenuName: "通道管理", MenuType: 2, Icon: "Camera", Path: "/channels", Component: "views/channels/index", Permission: "channel:list", Sort: 2, Status: 1},
		{MenuName: "告警中心", MenuType: 1, Icon: "Bell", Path: "/alert", Sort: 3, Status: 1},
		{ParentID: 10, MenuName: "告警记录", MenuType: 2, Icon: "AlertCircle", Path: "/alerts", Component: "views/alerts/index", Permission: "alert:list", Sort: 1, Status: 1},
		{ParentID: 10, MenuName: "告警规则", MenuType: 2, Icon: "Rule", Path: "/alert-rules", Component: "views/alert-rules/index", Permission: "alert:rule:list", Sort: 2, Status: 1},
	}

	for i := range menus {
		if err := db.Create(&menus[i]).Error; err != nil {
			return fmt.Errorf("failed to create menu: %w", err)
		}
		roleMenu := &entity.RoleMenu{
			RoleID: role.ID,
			MenuID: menus[i].ID,
		}
		if err := db.Create(roleMenu).Error; err != nil {
			return fmt.Errorf("failed to create role menu: %w", err)
		}
	}

	device := &entity.Device{
		DeviceCode:   "DEV001",
		DeviceName:   "示例摄像头",
		DeviceType:   1,
		Protocol:     "RTSP",
		Manufacturer: "海康威视",
		Model:        "DS-2CD3T25",
		IPAddress:    "192.168.1.100",
		Port:         554,
		Username:     "admin",
		Password:     "admin123",
		ChannelCount: 1,
		OnlineStatus: 1,
		PTZEnabled:   1,
		VoiceEnabled: 1,
		DeptID:       dept.ID,
		Location:     "大门入口",
		Status:       1,
	}
	if err := db.Create(device).Error; err != nil {
		return fmt.Errorf("failed to create device: %w", err)
	}

	channel := &entity.Channel{
		DeviceID:     device.ID,
		ChannelNo:    1,
		ChannelName:  "主通道",
		StreamURL:    "rtsp://192.168.1.100:554/live",
		OnlineStatus: 1,
		AIEnabled:    0,
		PTZEnabled:   1,
		Status:       1,
	}
	if err := db.Create(channel).Error; err != nil {
		return fmt.Errorf("failed to create channel: %w", err)
	}

	logger.Info("Seed data created successfully",
		zap.Uint64("admin_id", admin.ID),
		zap.Uint64("device_id", device.ID),
		zap.Uint64("channel_id", channel.ID),
	)

	return nil
}

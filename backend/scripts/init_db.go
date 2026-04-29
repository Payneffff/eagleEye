package main

import (
	"eagleeye/internal/config"
	"eagleeye/internal/dao/postgres"
	"eagleeye/internal/model/entity"
	"eagleeye/internal/pkg/logger"
	"fmt"
	"time"
)

func main() {
	// 初始化日志
	logger.Init()
	defer logger.Sync()

	logger.Info("Initializing database...")

	// 加载配置
	cfg := config.Load()

	// 连接数据库
	db, err := postgres.NewDB(&cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect database", "error", err)
	}
	defer db.Close()

	// 自动迁移表结构
	logger.Info("Migrating database schema...")
	if err := db.AutoMigrate(); err != nil {
		logger.Fatal("Failed to migrate database", "error", err)
	}

	// 初始化基础数据
	logger.Info("Seeding initial data...")
	if err := seedData(db); err != nil {
		logger.Fatal("Failed to seed data", "error", err)
	}

	logger.Info("Database initialization completed!")
}

func seedData(db *postgres.DB) error {
	// 检查是否已有数据
	var count int64
	db.Model(&entity.User{}).Count(&count)
	if count > 0 {
		logger.Info("Data already exists, skipping seed")
		return nil
	}

	// 创建部门
	dept := &entity.Dept{
		DeptName: "技术部",
		Sort:     1,
		Status:   1,
	}
	if err := db.Create(dept).Error; err != nil {
		return fmt.Errorf("failed to create dept: %w", err)
	}

	// 创建管理员用户
	admin := &entity.User{
		Username: "admin",
		Password: "e10adc3949ba59abbe56e057f20f883e", // 123456
		Nickname: "管理员",
		Email:    "admin@eagleeye.com",
		Phone:    "13800138000",
		DeptID:   dept.ID,
		Status:   1,
	}
	if err := db.Create(admin).Error; err != nil {
		return fmt.Errorf("failed to create admin: %w", err)
	}

	// 创建角色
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

	// 关联用户角色
	userRole := &entity.UserRole{
		UserID: admin.ID,
		RoleID: role.ID,
	}
	if err := db.Create(userRole).Error; err != nil {
		return fmt.Errorf("failed to create user role: %w", err)
	}

	// 创建菜单
	menus := []entity.Menu{
		{MenuName: "系统管理", MenuType: 1, Icon: "Settings", Path: "/system", Sort: 1, Status: 1},
		{ParentID: 1, MenuName: "用户管理", MenuType: 2, Icon: "Users", Path: "/users", Component: "views/users/index", Permission: "system:user:list", Sort: 1, Status: 1},
		{ParentID: 1, MenuName: "角色管理", MenuType: 2, Icon: "Shield", Path: "/roles", Component: "views/roles/index", Permission: "system:role:list", Sort: 2, Status: 1},
		{ParentID: 1, MenuName: "菜单管理", MenuType: 2, Icon: "Menu", Path: "/menus", Component: "views/menus/index", Permission: "system:menu:list", Sort: 3, Status: 1},
		{MenuName: "设备管理", MenuType: 1, Icon: "Video", Path: "/device", Sort: 2, Status: 1},
		{ParentID: 5, MenuName: "设备列表", MenuType: 2, Icon: "Monitor", Path: "/devices", Component: "views/devices/index", Permission: "device:list", Sort: 1, Status: 1},
		{ParentID: 5, MenuName: "通道管理", MenuType: 2, Icon: "Camera", Path: "/channels", Component: "views/channels/index", Permission: "channel:list", Sort: 2, Status: 1},
		{MenuName: "告警中心", MenuType: 1, Icon: "Bell", Path: "/alert", Sort: 3, Status: 1},
		{ParentID: 8, MenuName: "告警记录", MenuType: 2, Icon: "AlertCircle", Path: "/alerts", Component: "views/alerts/index", Permission: "alert:list", Sort: 1, Status: 1},
		{ParentID: 8, MenuName: "告警规则", MenuType: 2, Icon: "Rule", Path: "/alert-rules", Component: "views/alert-rules/index", Permission: "alert:rule:list", Sort: 2, Status: 1},
	}

	for i := range menus {
		if err := db.Create(&menus[i]).Error; err != nil {
			return fmt.Errorf("failed to create menu: %w", err)
		}
		// 关联角色菜单
		roleMenu := &entity.RoleMenu{
			RoleID: role.ID,
			MenuID: menus[i].ID,
		}
		if err := db.Create(roleMenu).Error; err != nil {
			return fmt.Errorf("failed to create role menu: %w", err)
		}
	}

	// 创建设备
	device := &entity.Device{
		DeviceCode:   "DEV001",
		DeviceName:   "示例摄像头",
		DeviceType:   1,
		Protocol:     "RTSP",
		Manufacturer: "海康威视",
		Model:        "DS-2CD3T25",
		IPAddr:       "192.168.1.100",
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

	// 创建通道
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
		"admin_id", admin.ID,
		"device_id", device.ID,
		"channel_id", channel.ID,
	)

	return nil
}

package main

import (
	"eagleeye/internal/config"
	"eagleeye/internal/dao/postgres"
	"eagleeye/internal/model/entity"
	"eagleeye/internal/pkg/logger"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	godotenv.Load()

	logger.Init()
	defer logger.Sync()

	logger.Info("Adding missing menus...")

	cfg := config.Load()

	db, err := postgres.NewDB(&cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect database", zap.Error(err))
	}
	defer db.Close()

	// 获取超级管理员角色
	var role entity.Role
	if err := db.Where("role_code = ?", "super_admin").First(&role).Error; err != nil {
		logger.Fatal("Super admin role not found", zap.Error(err))
	}

	// 需要添加的菜单
	menusToAdd := []entity.Menu{
		{MenuName: "部门管理", MenuType: 2, Icon: "Building2", Path: "/depts", Component: "views/depts/index", Permission: "system:dept:list", Sort: 3, Status: 1},
		{MenuName: "操作日志", MenuType: 2, Icon: "ScrollText", Path: "/operation-log", Component: "views/operation-log/index", Permission: "system:log:list", Sort: 4, Status: 1},
		{MenuName: "系统设置", MenuType: 2, Icon: "Settings", Path: "/settings", Component: "views/settings/index", Permission: "system:config:list", Sort: 5, Status: 1},
	}

	for _, menu := range menusToAdd {
		// 检查菜单是否已存在
		var existing entity.Menu
		result := db.Where("permission = ?", menu.Permission).First(&existing)
		
		if result.Error != nil {
			// 菜单不存在，创建它
			// 查找系统管理菜单作为父菜单
			var parentMenu entity.Menu
			if err := db.Where("menu_name = ? AND menu_type = 1", "系统管理").First(&parentMenu).Error; err != nil {
				logger.Warn("Parent menu not found, creating without parent", zap.String("menu", menu.MenuName))
			} else {
				menu.ParentID = parentMenu.ID
			}
			
			if err := db.Create(&menu).Error; err != nil {
				logger.Error("Failed to create menu", zap.String("menu", menu.MenuName), zap.Error(err))
				continue
			}
			
			// 关联角色
			roleMenu := &entity.RoleMenu{
				RoleID: role.ID,
				MenuID: menu.ID,
			}
			if err := db.Create(roleMenu).Error; err != nil {
				logger.Error("Failed to create role menu", zap.String("menu", menu.MenuName), zap.Error(err))
			} else {
				logger.Info("Menu created successfully", zap.String("menu", menu.MenuName))
			}
		} else {
			logger.Info("Menu already exists", zap.String("menu", existing.MenuName))
			
			// 确保角色菜单关联存在
			var roleMenu entity.RoleMenu
			if err := db.Where("role_id = ? AND menu_id = ?", role.ID, existing.ID).First(&roleMenu).Error; err != nil {
				// 关联不存在，创建它
				newRoleMenu := &entity.RoleMenu{
					RoleID: role.ID,
					MenuID: existing.ID,
				}
				if err := db.Create(newRoleMenu).Error; err != nil {
					logger.Error("Failed to create role menu association", zap.String("menu", existing.MenuName), zap.Error(err))
				} else {
					logger.Info("Role menu association created", zap.String("menu", existing.MenuName))
				}
			}
		}
	}

	logger.Info("Menu update completed!")
}

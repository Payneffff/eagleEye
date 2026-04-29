package entity

import (
	"time"

	"gorm.io/gorm"
)

// User 用户实体
type User struct {
	ID           uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string         `gorm:"size:64;not null;uniqueIndex" json:"username"`
	Password     string         `gorm:"size:128;not null" json:"-"`
	Nickname     string         `gorm:"size:64" json:"nickname"`
	Email        string         `gorm:"size:128" json:"email"`
	Phone        string         `gorm:"size:20" json:"phone"`
	Avatar       string         `gorm:"size:256" json:"avatar"`
	DeptID       uint64         `gorm:"index" json:"dept_id"`
	Status       int            `gorm:"default:1;comment:0-禁用,1-启用" json:"status"`
	LastLoginAt  *time.Time     `json:"last_login_at"`
	LastLoginIP  string         `gorm:"size:64" json:"last_login_ip"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 表名
func (User) TableName() string {
	return "sys_user"
}

// Role 角色实体
type Role struct {
	ID          uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleName    string         `gorm:"size:64;not null" json:"role_name"`
	RoleCode    string         `gorm:"size:64;not null;uniqueIndex" json:"role_code"`
	Description string         `gorm:"size:256" json:"description"`
	DataScope   int            `gorm:"default:1;comment:1-全部,2-本部门,3-本部门及下级,4-仅本人" json:"data_scope"`
	Status      int            `gorm:"default:1" json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 表名
func (Role) TableName() string {
	return "sys_role"
}

// UserRole 用户角色关联
type UserRole struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `gorm:"uniqueIndex:idx_user_role;not null" json:"user_id"`
	RoleID    uint64    `gorm:"uniqueIndex:idx_user_role;not null" json:"role_id"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName 表名
func (UserRole) TableName() string {
	return "sys_user_role"
}

// Menu 菜单实体
type Menu struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ParentID  uint64         `gorm:"default:0;index" json:"parent_id"`
	MenuName  string         `gorm:"size:64;not null" json:"menu_name"`
	MenuType  int            `gorm:"comment:1-目录,2-菜单,3-按钮" json:"menu_type"`
	Icon      string         `gorm:"size:64" json:"icon"`
	Path      string         `gorm:"size:128" json:"path"`
	Component string         `gorm:"size:128" json:"component"`
	Permission string        `gorm:"size:128" json:"permission"`
	Sort      int            `gorm:"default:0" json:"sort"`
	Status    int            `gorm:"default:1" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 表名
func (Menu) TableName() string {
	return "sys_menu"
}

// RoleMenu 角色菜单关联
type RoleMenu struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleID    uint64    `gorm:"uniqueIndex:idx_role_menu;not null" json:"role_id"`
	MenuID    uint64    `gorm:"uniqueIndex:idx_role_menu;not null" json:"menu_id"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName 表名
func (RoleMenu) TableName() string {
	return "sys_role_menu"
}

// Dept 部门实体
type Dept struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ParentID  uint64         `gorm:"default:0;index" json:"parent_id"`
	DeptName  string         `gorm:"size:64;not null" json:"dept_name"`
	Sort      int            `gorm:"default:0" json:"sort"`
	Leader    string         `gorm:"size:64" json:"leader"`
	Phone     string         `gorm:"size:32" json:"phone"`
	Email     string         `gorm:"size:128" json:"email"`
	Status    int            `gorm:"default:1" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 表名
func (Dept) TableName() string {
	return "sys_dept"
}

package dao

import (
	"context"
	"eagleeye/internal/dao/postgres"
	"eagleeye/internal/model/entity"

	"gorm.io/gorm"
)

// RoleDAO 角色数据访问接口
type RoleDAO interface {
	Create(ctx context.Context, role *entity.Role) error
	Update(ctx context.Context, role *entity.Role) error
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*entity.Role, error)
	GetByCode(ctx context.Context, code string) (*entity.Role, error)
	List(ctx context.Context, page, pageSize int, keyword string) ([]*entity.Role, int64, error)
	GetUserRoles(ctx context.Context, userID uint64) ([]*entity.Role, error)
	AssignUserRole(ctx context.Context, userID, roleID uint64) error
	RemoveUserRole(ctx context.Context, userID, roleID uint64) error
	AssignRoleMenu(ctx context.Context, roleID, menuID uint64) error
	DeleteRoleMenus(ctx context.Context, roleID uint64) error
}

// roleDAO 角色数据访问实现
type roleDAO struct {
	db *postgres.DB
}

// NewRoleDAO 创建角色DAO
func NewRoleDAO(db *postgres.DB) RoleDAO {
	return &roleDAO{db: db}
}

func (d *roleDAO) Create(ctx context.Context, role *entity.Role) error {
	return d.db.WithContext(ctx).Create(role).Error
}

func (d *roleDAO) Update(ctx context.Context, role *entity.Role) error {
	return d.db.WithContext(ctx).Save(role).Error
}

func (d *roleDAO) Delete(ctx context.Context, id uint64) error {
	return d.db.WithContext(ctx).Delete(&entity.Role{}, id).Error
}

func (d *roleDAO) GetByID(ctx context.Context, id uint64) (*entity.Role, error) {
	var role entity.Role
	err := d.db.WithContext(ctx).First(&role, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &role, err
}

func (d *roleDAO) GetByCode(ctx context.Context, code string) (*entity.Role, error) {
	var role entity.Role
	err := d.db.WithContext(ctx).Where("role_code = ?", code).First(&role).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &role, err
}

func (d *roleDAO) List(ctx context.Context, page, pageSize int, keyword string) ([]*entity.Role, int64, error) {
	var roles []*entity.Role
	var total int64

	db := d.db.WithContext(ctx).Model(&entity.Role{})

	if keyword != "" {
		db = db.Where("role_name LIKE ? OR role_code LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = db.Offset(offset).Limit(pageSize).Order("id DESC").Find(&roles).Error

	return roles, total, err
}

func (d *roleDAO) GetUserRoles(ctx context.Context, userID uint64) ([]*entity.Role, error) {
	var roles []*entity.Role
	err := d.db.WithContext(ctx).
		Joins("JOIN sys_user_role ON sys_user_role.role_id = sys_role.id").
		Where("sys_user_role.user_id = ?", userID).
		Find(&roles).Error
	return roles, err
}

func (d *roleDAO) AssignUserRole(ctx context.Context, userID, roleID uint64) error {
	userRole := &entity.UserRole{
		UserID: userID,
		RoleID: roleID,
	}
	return d.db.WithContext(ctx).Create(userRole).Error
}

func (d *roleDAO) RemoveUserRole(ctx context.Context, userID, roleID uint64) error {
	return d.db.WithContext(ctx).
		Where("user_id = ? AND role_id = ?", userID, roleID).
		Delete(&entity.UserRole{}).Error
}

func (d *roleDAO) AssignRoleMenu(ctx context.Context, roleID, menuID uint64) error {
	roleMenu := &entity.RoleMenu{
		RoleID: roleID,
		MenuID: menuID,
	}
	return d.db.WithContext(ctx).Create(roleMenu).Error
}

func (d *roleDAO) DeleteRoleMenus(ctx context.Context, roleID uint64) error {
	return d.db.WithContext(ctx).Where("role_id = ?", roleID).Delete(&entity.RoleMenu{}).Error
}

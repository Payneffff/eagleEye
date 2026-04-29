package dao

import (
	"context"
	"eagleeye/internal/dao/postgres"
	"eagleeye/internal/model/entity"

	"gorm.io/gorm"
)

// MenuDAO 菜单数据访问接口
type MenuDAO interface {
	Create(ctx context.Context, menu *entity.Menu) error
	Update(ctx context.Context, menu *entity.Menu) error
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*entity.Menu, error)
	List(ctx context.Context) ([]*entity.Menu, error)
	GetRoleMenus(ctx context.Context, roleID uint64) ([]*entity.Menu, error)
}

// menuDAO 菜单数据访问实现
type menuDAO struct {
	db *postgres.DB
}

// NewMenuDAO 创建菜单DAO
func NewMenuDAO(db *postgres.DB) MenuDAO {
	return &menuDAO{db: db}
}

func (d *menuDAO) Create(ctx context.Context, menu *entity.Menu) error {
	return d.db.WithContext(ctx).Create(menu).Error
}

func (d *menuDAO) Update(ctx context.Context, menu *entity.Menu) error {
	return d.db.WithContext(ctx).Save(menu).Error
}

func (d *menuDAO) Delete(ctx context.Context, id uint64) error {
	return d.db.WithContext(ctx).Delete(&entity.Menu{}, id).Error
}

func (d *menuDAO) GetByID(ctx context.Context, id uint64) (*entity.Menu, error) {
	var menu entity.Menu
	err := d.db.WithContext(ctx).First(&menu, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &menu, err
}

func (d *menuDAO) List(ctx context.Context) ([]*entity.Menu, error) {
	var menus []*entity.Menu
	err := d.db.WithContext(ctx).Order("sort ASC, id ASC").Find(&menus).Error
	return menus, err
}

func (d *menuDAO) GetRoleMenus(ctx context.Context, roleID uint64) ([]*entity.Menu, error) {
	var menus []*entity.Menu
	err := d.db.WithContext(ctx).
		Joins("JOIN sys_role_menu ON sys_role_menu.menu_id = sys_menu.id").
		Where("sys_role_menu.role_id = ?", roleID).
		Order("sys_menu.sort ASC").
		Find(&menus).Error
	return menus, err
}

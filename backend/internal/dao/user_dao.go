package dao

import (
	"context"
	"eagleeye/internal/model/entity"
	"eagleeye/internal/dao/postgres"
	"time"

	"gorm.io/gorm"
)

// UserDAO 用户数据访问接口
type UserDAO interface {
	Create(ctx context.Context, user *entity.User) error
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*entity.User, error)
	GetByUsername(ctx context.Context, username string) (*entity.User, error)
	List(ctx context.Context, page, pageSize int, keyword string, deptID uint64, status int) ([]*entity.User, int64, error)
	UpdateLoginInfo(ctx context.Context, id uint64, ip string) error
}

// userDAO 用户数据访问实现
type userDAO struct {
	db *postgres.DB
}

// NewUserDAO 创建用户DAO
func NewUserDAO(db *postgres.DB) UserDAO {
	return &userDAO{db: db}
}

func (d *userDAO) Create(ctx context.Context, user *entity.User) error {
	return d.db.WithContext(ctx).Create(user).Error
}

func (d *userDAO) Update(ctx context.Context, user *entity.User) error {
	return d.db.WithContext(ctx).Save(user).Error
}

func (d *userDAO) Delete(ctx context.Context, id uint64) error {
	return d.db.WithContext(ctx).Delete(&entity.User{}, id).Error
}

func (d *userDAO) GetByID(ctx context.Context, id uint64) (*entity.User, error) {
	var user entity.User
	err := d.db.WithContext(ctx).First(&user, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &user, err
}

func (d *userDAO) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	var user entity.User
	err := d.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &user, err
}

func (d *userDAO) List(ctx context.Context, page, pageSize int, keyword string, deptID uint64, status int) ([]*entity.User, int64, error) {
	var users []*entity.User
	var total int64

	db := d.db.WithContext(ctx).Model(&entity.User{})

	if keyword != "" {
		db = db.Where("username LIKE ? OR nickname LIKE ? OR phone LIKE ?", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	if deptID > 0 {
		db = db.Where("dept_id = ?", deptID)
	}
	if status >= 0 {
		db = db.Where("status = ?", status)
	}

	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = db.Offset(offset).Limit(pageSize).Order("id DESC").Find(&users).Error

	return users, total, err
}

func (d *userDAO) UpdateLoginInfo(ctx context.Context, id uint64, ip string) error {
	return d.db.WithContext(ctx).Model(&entity.User{}).Where("id = ?", id).Updates(map[string]interface{}{
		"last_login_ip":  ip,
		"last_login_at":  time.Now(),
	}).Error
}

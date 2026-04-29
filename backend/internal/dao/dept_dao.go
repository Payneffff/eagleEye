package dao

import (
	"context"
	"eagleeye/internal/dao/postgres"
	"eagleeye/internal/model/entity"

	"gorm.io/gorm"
)

// DeptDAO 部门数据访问接口
type DeptDAO interface {
	Create(ctx context.Context, dept *entity.Dept) error
	Update(ctx context.Context, dept *entity.Dept) error
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*entity.Dept, error)
	List(ctx context.Context) ([]*entity.Dept, error)
	GetChildren(ctx context.Context, parentID uint64) ([]*entity.Dept, error)
}

// deptDAO 部门数据访问实现
type deptDAO struct {
	db *postgres.DB
}

// NewDeptDAO 创建部门DAO
func NewDeptDAO(db *postgres.DB) DeptDAO {
	return &deptDAO{db: db}
}

func (d *deptDAO) Create(ctx context.Context, dept *entity.Dept) error {
	return d.db.WithContext(ctx).Create(dept).Error
}

func (d *deptDAO) Update(ctx context.Context, dept *entity.Dept) error {
	return d.db.WithContext(ctx).Save(dept).Error
}

func (d *deptDAO) Delete(ctx context.Context, id uint64) error {
	return d.db.WithContext(ctx).Delete(&entity.Dept{}, id).Error
}

func (d *deptDAO) GetByID(ctx context.Context, id uint64) (*entity.Dept, error) {
	var dept entity.Dept
	err := d.db.WithContext(ctx).First(&dept, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &dept, err
}

func (d *deptDAO) List(ctx context.Context) ([]*entity.Dept, error) {
	var depts []*entity.Dept
	err := d.db.WithContext(ctx).Order("sort ASC, id ASC").Find(&depts).Error
	return depts, err
}

func (d *deptDAO) GetChildren(ctx context.Context, parentID uint64) ([]*entity.Dept, error) {
	var depts []*entity.Dept
	err := d.db.WithContext(ctx).Where("parent_id = ?", parentID).Order("sort ASC").Find(&depts).Error
	return depts, err
}

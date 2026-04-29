package dao

import (
	"context"
	"eagleeye/internal/dao/postgres"
	"eagleeye/internal/model/entity"

	"gorm.io/gorm"
)

// SysConfigDAO 系统配置数据访问接口
type SysConfigDAO interface {
	GetByKey(ctx context.Context, key string) (*entity.SysConfig, error)
	List(ctx context.Context) ([]*entity.SysConfig, error)
	Create(ctx context.Context, config *entity.SysConfig) error
	Update(ctx context.Context, config *entity.SysConfig) error
	Delete(ctx context.Context, id uint64) error
	BatchCreate(ctx context.Context, configs []*entity.SysConfig) error
}

type sysConfigDAO struct {
	db *postgres.DB
}

func NewSysConfigDAO(db *postgres.DB) SysConfigDAO {
	return &sysConfigDAO{db: db}
}

func (d *sysConfigDAO) GetByKey(ctx context.Context, key string) (*entity.SysConfig, error) {
	var config entity.SysConfig
	err := d.db.WithContext(ctx).Where("config_key = ?", key).First(&config).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &config, err
}

func (d *sysConfigDAO) List(ctx context.Context) ([]*entity.SysConfig, error) {
	var configs []*entity.SysConfig
	err := d.db.WithContext(ctx).Order("id ASC").Find(&configs).Error
	return configs, err
}

func (d *sysConfigDAO) Create(ctx context.Context, config *entity.SysConfig) error {
	return d.db.WithContext(ctx).Create(config).Error
}

func (d *sysConfigDAO) Update(ctx context.Context, config *entity.SysConfig) error {
	return d.db.WithContext(ctx).Save(config).Error
}

func (d *sysConfigDAO) Delete(ctx context.Context, id uint64) error {
	return d.db.WithContext(ctx).Delete(&entity.SysConfig{}, id).Error
}

func (d *sysConfigDAO) BatchCreate(ctx context.Context, configs []*entity.SysConfig) error {
	return d.db.WithContext(ctx).CreateInBatches(configs, 100).Error
}

// SysDictDAO 字典数据访问接口
type SysDictDAO interface {
	ListByType(ctx context.Context, dictType string) ([]*entity.SysDict, error)
	ListAll(ctx context.Context) ([]*entity.SysDict, error)
	Create(ctx context.Context, dict *entity.SysDict) error
	Update(ctx context.Context, dict *entity.SysDict) error
	Delete(ctx context.Context, id uint64) error
	BatchCreate(ctx context.Context, dicts []*entity.SysDict) error
}

type sysDictDAO struct {
	db *postgres.DB
}

func NewSysDictDAO(db *postgres.DB) SysDictDAO {
	return &sysDictDAO{db: db}
}

func (d *sysDictDAO) ListByType(ctx context.Context, dictType string) ([]*entity.SysDict, error) {
	var dicts []*entity.SysDict
	err := d.db.WithContext(ctx).Where("dict_type = ? AND status = 1", dictType).Order("sort_order ASC").Find(&dicts).Error
	return dicts, err
}

func (d *sysDictDAO) ListAll(ctx context.Context) ([]*entity.SysDict, error) {
	var dicts []*entity.SysDict
	err := d.db.WithContext(ctx).Where("status = 1").Order("dict_type ASC, sort_order ASC").Find(&dicts).Error
	return dicts, err
}

func (d *sysDictDAO) Create(ctx context.Context, dict *entity.SysDict) error {
	return d.db.WithContext(ctx).Create(dict).Error
}

func (d *sysDictDAO) Update(ctx context.Context, dict *entity.SysDict) error {
	return d.db.WithContext(ctx).Save(dict).Error
}

func (d *sysDictDAO) Delete(ctx context.Context, id uint64) error {
	return d.db.WithContext(ctx).Delete(&entity.SysDict{}, id).Error
}

func (d *sysDictDAO) BatchCreate(ctx context.Context, dicts []*entity.SysDict) error {
	return d.db.WithContext(ctx).CreateInBatches(dicts, 100).Error
}

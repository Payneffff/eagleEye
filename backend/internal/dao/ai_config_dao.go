package dao

import (
	"context"
	"eagleeye/internal/dao/postgres"
	"eagleeye/internal/model/entity"

	"gorm.io/gorm"
)

// AIConfigDAO AI配置数据访问接口
type AIConfigDAO interface {
	Create(ctx context.Context, config *entity.AIConfig) error
	Update(ctx context.Context, config *entity.AIConfig) error
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*entity.AIConfig, error)
	GetByChannelID(ctx context.Context, channelID uint64) (*entity.AIConfig, error)
	List(ctx context.Context, page, pageSize int) ([]*entity.AIConfig, int64, error)
	CreateROI(ctx context.Context, roi *entity.ROIConfig) error
	DeleteROIByConfigID(ctx context.Context, configID uint64) error
	GetROIByConfigID(ctx context.Context, configID uint64) ([]*entity.ROIConfig, error)
}

// aiConfigDAO AI配置数据访问实现
type aiConfigDAO struct {
	db *postgres.DB
}

// NewAIConfigDAO 创建AI配置DAO
func NewAIConfigDAO(db *postgres.DB) AIConfigDAO {
	return &aiConfigDAO{db: db}
}

func (d *aiConfigDAO) Create(ctx context.Context, config *entity.AIConfig) error {
	return d.db.WithContext(ctx).Create(config).Error
}

func (d *aiConfigDAO) Update(ctx context.Context, config *entity.AIConfig) error {
	return d.db.WithContext(ctx).Save(config).Error
}

func (d *aiConfigDAO) Delete(ctx context.Context, id uint64) error {
	return d.db.WithContext(ctx).Delete(&entity.AIConfig{}, id).Error
}

func (d *aiConfigDAO) GetByID(ctx context.Context, id uint64) (*entity.AIConfig, error) {
	var config entity.AIConfig
	err := d.db.WithContext(ctx).First(&config, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &config, err
}

func (d *aiConfigDAO) GetByChannelID(ctx context.Context, channelID uint64) (*entity.AIConfig, error) {
	var config entity.AIConfig
	err := d.db.WithContext(ctx).Where("channel_id = ?", channelID).First(&config).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &config, err
}

func (d *aiConfigDAO) List(ctx context.Context, page, pageSize int) ([]*entity.AIConfig, int64, error) {
	var configs []*entity.AIConfig
	var total int64

	err := d.db.WithContext(ctx).Model(&entity.AIConfig{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = d.db.WithContext(ctx).Offset(offset).Limit(pageSize).Order("id DESC").Find(&configs).Error

	return configs, total, err
}

func (d *aiConfigDAO) CreateROI(ctx context.Context, roi *entity.ROIConfig) error {
	return d.db.WithContext(ctx).Create(roi).Error
}

func (d *aiConfigDAO) DeleteROIByConfigID(ctx context.Context, configID uint64) error {
	return d.db.WithContext(ctx).Where("config_id = ?", configID).Delete(&entity.ROIConfig{}).Error
}

func (d *aiConfigDAO) GetROIByConfigID(ctx context.Context, configID uint64) ([]*entity.ROIConfig, error) {
	var rois []*entity.ROIConfig
	err := d.db.WithContext(ctx).Where("config_id = ?", configID).Find(&rois).Error
	return rois, err
}

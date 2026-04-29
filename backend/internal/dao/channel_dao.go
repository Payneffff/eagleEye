package dao

import (
	"context"
	"eagleeye/internal/dao/postgres"
	"eagleeye/internal/model/entity"

	"gorm.io/gorm"
)

// ChannelDAO 通道数据访问接口
type ChannelDAO interface {
	Create(ctx context.Context, channel *entity.Channel) error
	Update(ctx context.Context, channel *entity.Channel) error
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*entity.Channel, error)
	ListByDeviceID(ctx context.Context, deviceID uint64) ([]*entity.Channel, error)
	List(ctx context.Context, page, pageSize int, deviceID uint64, onlineStatus int) ([]*entity.Channel, int64, error)
	UpdateAIConfig(ctx context.Context, id uint64, aiEnabled int, aiConfigID uint64) error
}

// channelDAO 通道数据访问实现
type channelDAO struct {
	db *postgres.DB
}

// NewChannelDAO 创建通道DAO
func NewChannelDAO(db *postgres.DB) ChannelDAO {
	return &channelDAO{db: db}
}

func (d *channelDAO) Create(ctx context.Context, channel *entity.Channel) error {
	return d.db.WithContext(ctx).Create(channel).Error
}

func (d *channelDAO) Update(ctx context.Context, channel *entity.Channel) error {
	return d.db.WithContext(ctx).Save(channel).Error
}

func (d *channelDAO) Delete(ctx context.Context, id uint64) error {
	return d.db.WithContext(ctx).Delete(&entity.Channel{}, id).Error
}

func (d *channelDAO) GetByID(ctx context.Context, id uint64) (*entity.Channel, error) {
	var channel entity.Channel
	err := d.db.WithContext(ctx).First(&channel, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &channel, err
}

func (d *channelDAO) ListByDeviceID(ctx context.Context, deviceID uint64) ([]*entity.Channel, error) {
	var channels []*entity.Channel
	err := d.db.WithContext(ctx).Where("device_id = ?", deviceID).Order("channel_no ASC").Find(&channels).Error
	return channels, err
}

func (d *channelDAO) List(ctx context.Context, page, pageSize int, deviceID uint64, onlineStatus int) ([]*entity.Channel, int64, error) {
	var channels []*entity.Channel
	var total int64

	db := d.db.WithContext(ctx).Model(&entity.Channel{})

	if deviceID > 0 {
		db = db.Where("device_id = ?", deviceID)
	}
	if onlineStatus >= 0 {
		db = db.Where("online_status = ?", onlineStatus)
	}

	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = db.Offset(offset).Limit(pageSize).Order("id DESC").Find(&channels).Error

	return channels, total, err
}

func (d *channelDAO) UpdateAIConfig(ctx context.Context, id uint64, aiEnabled int, aiConfigID uint64) error {
	return d.db.WithContext(ctx).Model(&entity.Channel{}).Where("id = ?", id).Updates(map[string]interface{}{
		"ai_enabled":   aiEnabled,
		"ai_config_id": aiConfigID,
	}).Error
}

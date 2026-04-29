package dao

import (
	"context"
	"eagleeye/internal/dao/postgres"
	"eagleeye/internal/model/entity"
	"time"

	"gorm.io/gorm"
)

// AlertDAO 告警数据访问接口
type AlertDAO interface {
	Create(ctx context.Context, alert *entity.AlertRecord) error
	Update(ctx context.Context, alert *entity.AlertRecord) error
	GetByID(ctx context.Context, id uint64) (*entity.AlertRecord, error)
	List(ctx context.Context, page, pageSize int, channelID uint64, alertType string, alertLevel, status int, startTime, endTime *time.Time) ([]*entity.AlertRecord, int64, error)
	GetStatistics(ctx context.Context, startDate, endDate string) (map[string]interface{}, error)
}

// alertDAO 告警数据访问实现
type alertDAO struct {
	db *postgres.DB
}

// NewAlertDAO 创建告警DAO
func NewAlertDAO(db *postgres.DB) AlertDAO {
	return &alertDAO{db: db}
}

func (d *alertDAO) Create(ctx context.Context, alert *entity.AlertRecord) error {
	return d.db.WithContext(ctx).Create(alert).Error
}

func (d *alertDAO) Update(ctx context.Context, alert *entity.AlertRecord) error {
	return d.db.WithContext(ctx).Save(alert).Error
}

func (d *alertDAO) GetByID(ctx context.Context, id uint64) (*entity.AlertRecord, error) {
	var alert entity.AlertRecord
	err := d.db.WithContext(ctx).First(&alert, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &alert, err
}

func (d *alertDAO) List(ctx context.Context, page, pageSize int, channelID uint64, alertType string, alertLevel, status int, startTime, endTime *time.Time) ([]*entity.AlertRecord, int64, error) {
	var alerts []*entity.AlertRecord
	var total int64

	db := d.db.WithContext(ctx).Model(&entity.AlertRecord{})

	if channelID > 0 {
		db = db.Where("channel_id = ?", channelID)
	}
	if alertType != "" {
		db = db.Where("alert_type = ?", alertType)
	}
	if alertLevel > 0 {
		db = db.Where("alert_level = ?", alertLevel)
	}
	if status >= 0 {
		db = db.Where("status = ?", status)
	}
	if startTime != nil {
		db = db.Where("alert_time >= ?", startTime)
	}
	if endTime != nil {
		db = db.Where("alert_time <= ?", endTime)
	}

	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = db.Offset(offset).Limit(pageSize).Order("alert_time DESC").Find(&alerts).Error

	return alerts, total, err
}

func (d *alertDAO) GetStatistics(ctx context.Context, startDate, endDate string) (map[string]interface{}, error) {
	var total, today, pending int64

	// 总告警数
	d.db.WithContext(ctx).Model(&entity.AlertRecord{}).Count(&total)

	// 今日告警数
	todayStart := time.Now().Format("2006-01-02") + " 00:00:00"
	todayEnd := time.Now().Format("2006-01-02") + " 23:59:59"
	d.db.WithContext(ctx).Model(&entity.AlertRecord{}).Where("alert_time BETWEEN ? AND ?", todayStart, todayEnd).Count(&today)

	// 待处理告警数
	d.db.WithContext(ctx).Model(&entity.AlertRecord{}).Where("status = ?", 0).Count(&pending)

	return map[string]interface{}{
		"total":   total,
		"today":   today,
		"pending": pending,
	}, nil
}

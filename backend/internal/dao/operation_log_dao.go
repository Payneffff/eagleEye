package dao

import (
	"context"
	"eagleeye/internal/dao/postgres"
	"eagleeye/internal/model/entity"

	"gorm.io/gorm"
)

// OperationLogDAO 操作日志数据访问接口
type OperationLogDAO interface {
	Create(ctx context.Context, log *entity.OperationLog) error
	List(ctx context.Context, page, pageSize int, username, module, operationType string, startTime, endTime string) ([]*entity.OperationLog, int64, error)
	GetByID(ctx context.Context, id uint64) (*entity.OperationLog, error)
}

type operationLogDAO struct {
	db *postgres.DB
}

func NewOperationLogDAO(db *postgres.DB) OperationLogDAO {
	return &operationLogDAO{db: db}
}

func (d *operationLogDAO) Create(ctx context.Context, log *entity.OperationLog) error {
	return d.db.WithContext(ctx).Create(log).Error
}

func (d *operationLogDAO) List(ctx context.Context, page, pageSize int, username, module, operationType string, startTime, endTime string) ([]*entity.OperationLog, int64, error) {
	var logs []*entity.OperationLog
	var total int64

	db := d.db.WithContext(ctx).Model(&entity.OperationLog{})

	if username != "" {
		db = db.Where("username LIKE ?", "%"+username+"%")
	}
	if module != "" {
		db = db.Where("module = ?", module)
	}
	if operationType != "" {
		db = db.Where("operation = ?", operationType)
	}
	if startTime != "" {
		db = db.Where("created_at >= ?", startTime)
	}
	if endTime != "" {
		db = db.Where("created_at <= ?", endTime)
	}

	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = db.Offset(offset).Limit(pageSize).Order("id DESC").Find(&logs).Error

	return logs, total, err
}

func (d *operationLogDAO) GetByID(ctx context.Context, id uint64) (*entity.OperationLog, error) {
	var log entity.OperationLog
	err := d.db.WithContext(ctx).First(&log, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &log, err
}

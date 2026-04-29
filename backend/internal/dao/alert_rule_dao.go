package dao

import (
	"context"
	"eagleeye/internal/dao/postgres"
	"eagleeye/internal/model/entity"

	"gorm.io/gorm"
)

// AlertRuleDAO 告警规则数据访问接口
type AlertRuleDAO interface {
	Create(ctx context.Context, rule *entity.AlertRule) error
	Update(ctx context.Context, rule *entity.AlertRule) error
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*entity.AlertRule, error)
	List(ctx context.Context, page, pageSize int) ([]*entity.AlertRule, int64, error)
	GetActiveRules(ctx context.Context) ([]*entity.AlertRule, error)
}

// alertRuleDAO 告警规则数据访问实现
type alertRuleDAO struct {
	db *postgres.DB
}

// NewAlertRuleDAO 创建告警规则DAO
func NewAlertRuleDAO(db *postgres.DB) AlertRuleDAO {
	return &alertRuleDAO{db: db}
}

func (d *alertRuleDAO) Create(ctx context.Context, rule *entity.AlertRule) error {
	return d.db.WithContext(ctx).Create(rule).Error
}

func (d *alertRuleDAO) Update(ctx context.Context, rule *entity.AlertRule) error {
	return d.db.WithContext(ctx).Save(rule).Error
}

func (d *alertRuleDAO) Delete(ctx context.Context, id uint64) error {
	return d.db.WithContext(ctx).Delete(&entity.AlertRule{}, id).Error
}

func (d *alertRuleDAO) GetByID(ctx context.Context, id uint64) (*entity.AlertRule, error) {
	var rule entity.AlertRule
	err := d.db.WithContext(ctx).First(&rule, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &rule, err
}

func (d *alertRuleDAO) List(ctx context.Context, page, pageSize int) ([]*entity.AlertRule, int64, error) {
	var rules []*entity.AlertRule
	var total int64

	err := d.db.WithContext(ctx).Model(&entity.AlertRule{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = d.db.WithContext(ctx).Offset(offset).Limit(pageSize).Order("id DESC").Find(&rules).Error

	return rules, total, err
}

func (d *alertRuleDAO) GetActiveRules(ctx context.Context) ([]*entity.AlertRule, error) {
	var rules []*entity.AlertRule
	err := d.db.WithContext(ctx).Where("status = ?", 1).Find(&rules).Error
	return rules, err
}

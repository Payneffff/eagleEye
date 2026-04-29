package entity

import (
	"time"

	"gorm.io/gorm"
)

// SysConfig 系统配置实体
type SysConfig struct {
	ID          uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ConfigKey   string         `gorm:"size:128;not null;uniqueIndex" json:"config_key"`
	ConfigValue string         `gorm:"type:text" json:"config_value"`
	ValueType   string         `gorm:"size:32;default:'string'" json:"value_type"`
	Description string         `gorm:"size:256" json:"description"`
	IsSystem    int            `gorm:"default:0;comment:0-自定义,1-系统" json:"is_system"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (SysConfig) TableName() string {
	return "sys_config"
}

// SysDict 字典实体
type SysDict struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	DictType  string    `gorm:"size:64;not null;uniqueIndex:idx_dict_type_code" json:"dict_type"`
	DictCode  string    `gorm:"size:64;not null;uniqueIndex:idx_dict_type_code" json:"dict_code"`
	DictValue string    `gorm:"size:128;not null" json:"dict_value"`
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	Status    int       `gorm:"default:1" json:"status"`
	Remark    string    `gorm:"size:256" json:"remark"`
	CreatedAt time.Time `json:"created_at"`
}

func (SysDict) TableName() string {
	return "sys_dict"
}

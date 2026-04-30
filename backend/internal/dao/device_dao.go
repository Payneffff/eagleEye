package dao

import (
	"context"
	"eagleeye/internal/dao/postgres"
	"eagleeye/internal/model/entity"

	"gorm.io/gorm"
)

// DeviceDAO 设备数据访问接口
type DeviceDAO interface {
	Create(ctx context.Context, device *entity.Device) error
	Update(ctx context.Context, device *entity.Device) error
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*entity.Device, error)
	GetByCode(ctx context.Context, code string) (*entity.Device, error)
	List(ctx context.Context, page, pageSize int, keyword, protocol string, onlineStatus, deptID int) ([]*entity.Device, int64, error)
	UpdateOnlineStatus(ctx context.Context, id uint64, status int) error
}

// deviceDAO 设备数据访问实现
type deviceDAO struct {
	db *postgres.DB
}

// NewDeviceDAO 创建设备DAO
func NewDeviceDAO(db *postgres.DB) DeviceDAO {
	return &deviceDAO{db: db}
}

func (d *deviceDAO) Create(ctx context.Context, device *entity.Device) error {
	return d.db.WithContext(ctx).Create(device).Error
}

func (d *deviceDAO) Update(ctx context.Context, device *entity.Device) error {
	return d.db.WithContext(ctx).Save(device).Error
}

func (d *deviceDAO) Delete(ctx context.Context, id uint64) error {
	return d.db.WithContext(ctx).Delete(&entity.Device{}, id).Error
}

func (d *deviceDAO) GetByID(ctx context.Context, id uint64) (*entity.Device, error) {
	var device entity.Device
	err := d.db.WithContext(ctx).First(&device, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &device, err
}

func (d *deviceDAO) GetByCode(ctx context.Context, code string) (*entity.Device, error) {
	var device entity.Device
	err := d.db.WithContext(ctx).Where("device_code = ?", code).First(&device).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &device, err
}

func (d *deviceDAO) List(ctx context.Context, page, pageSize int, keyword, protocol string, onlineStatus, deptID int) ([]*entity.Device, int64, error) {
	var devices []*entity.Device
	var total int64

	db := d.db.WithContext(ctx).Model(&entity.Device{})

	if keyword != "" {
		db = db.Where("device_name LIKE ? OR device_code LIKE ? OR ip_address LIKE ?", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	if protocol != "" {
		db = db.Where("protocol = ?", protocol)
	}
	if onlineStatus >= 0 {
		db = db.Where("online_status = ?", onlineStatus)
	}
	if deptID > 0 {
		db = db.Where("dept_id = ?", deptID)
	}

	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = db.Offset(offset).Limit(pageSize).Order("id DESC").Find(&devices).Error

	return devices, total, err
}

func (d *deviceDAO) UpdateOnlineStatus(ctx context.Context, id uint64, status int) error {
	return d.db.WithContext(ctx).Model(&entity.Device{}).Where("id = ?", id).UpdateColumn("online_status", status).Error
}

package dao

import (
	"eagleeye/internal/dao/postgres"

	"gorm.io/gorm"
)

// DAOProvider DAO提供者接口
type DAOProvider interface {
	DB() *gorm.DB
	UserDAO() UserDAO
	RoleDAO() RoleDAO
	MenuDAO() MenuDAO
	DeptDAO() DeptDAO
	DeviceDAO() DeviceDAO
	ChannelDAO() ChannelDAO
	AIConfigDAO() AIConfigDAO
	AlertDAO() AlertDAO
	AlertRuleDAO() AlertRuleDAO
	SysConfigDAO() SysConfigDAO
	SysDictDAO() SysDictDAO
	OperationLogDAO() OperationLogDAO
}

// daoProvider DAO提供者实现
type daoProvider struct {
	db *postgres.DB
}

// NewDAOProvider 创建DAO提供者
func NewDAOProvider(db *postgres.DB) DAOProvider {
	return &daoProvider{db: db}
}

func (p *daoProvider) DB() *gorm.DB {
	return p.db.DB
}

func (p *daoProvider) UserDAO() UserDAO {
	return NewUserDAO(p.db)
}

func (p *daoProvider) RoleDAO() RoleDAO {
	return NewRoleDAO(p.db)
}

func (p *daoProvider) MenuDAO() MenuDAO {
	return NewMenuDAO(p.db)
}

func (p *daoProvider) DeptDAO() DeptDAO {
	return NewDeptDAO(p.db)
}

func (p *daoProvider) DeviceDAO() DeviceDAO {
	return NewDeviceDAO(p.db)
}

func (p *daoProvider) ChannelDAO() ChannelDAO {
	return NewChannelDAO(p.db)
}

func (p *daoProvider) AIConfigDAO() AIConfigDAO {
	return NewAIConfigDAO(p.db)
}

func (p *daoProvider) AlertDAO() AlertDAO {
	return NewAlertDAO(p.db)
}

func (p *daoProvider) AlertRuleDAO() AlertRuleDAO {
	return NewAlertRuleDAO(p.db)
}

func (p *daoProvider) SysConfigDAO() SysConfigDAO {
	return NewSysConfigDAO(p.db)
}

func (p *daoProvider) SysDictDAO() SysDictDAO {
	return NewSysDictDAO(p.db)
}

func (p *daoProvider) OperationLogDAO() OperationLogDAO {
	return NewOperationLogDAO(p.db)
}

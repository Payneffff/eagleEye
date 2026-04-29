package service

import (
	"eagleeye/internal/config"
	"eagleeye/internal/dao"
)

// ServiceProvider 服务提供者接口
type ServiceProvider interface {
	UserService() UserService
	DeviceService() DeviceService
}

// serviceProvider 服务提供者实现
type serviceProvider struct {
	daoProvider dao.DAOProvider
	cfg         *config.Config
	userService UserService
	deviceService DeviceService
}

// NewServiceProvider 创建服务提供者
func NewServiceProvider(daoProvider dao.DAOProvider, cfg *config.Config) ServiceProvider {
	return &serviceProvider{
		daoProvider: daoProvider,
		cfg:         cfg,
	}
}

func (p *serviceProvider) UserService() UserService {
	if p.userService == nil {
		p.userService = NewUserService(p.daoProvider, p.cfg.JWT.Secret, p.cfg.JWT.AccessExpire)
	}
	return p.userService
}

func (p *serviceProvider) DeviceService() DeviceService {
	if p.deviceService == nil {
		p.deviceService = NewDeviceService(p.daoProvider)
	}
	return p.deviceService
}

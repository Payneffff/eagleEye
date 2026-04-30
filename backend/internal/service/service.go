package service

import (
	"eagleeye/internal/config"
	"eagleeye/internal/dao"
	"sync"
)

type ServiceProvider interface {
	UserService() UserService
	RoleService() RoleService
	DeviceService() DeviceService
	ChannelService() ChannelService
	AIConfigService() AIConfigService
	AlertService() AlertService
	AlertRuleService() AlertRuleService
	PTZService() PTZService
	StreamService() StreamService
	StatisticsService() StatisticsService
	SystemService() SystemService
	DeptService() DeptService
}

type serviceProvider struct {
	daoProvider dao.DAOProvider
	cfg         *config.Config

	userService       UserService
	roleService       RoleService
	deviceService     DeviceService
	channelService    ChannelService
	aiConfigService   AIConfigService
	alertService      AlertService
	alertRuleService  AlertRuleService
	ptzService        PTZService
	streamService     StreamService
	statisticsService StatisticsService
	systemService     SystemService
	deptService       DeptService

	userOnce       sync.Once
	roleOnce       sync.Once
	deviceOnce     sync.Once
	channelOnce    sync.Once
	aiConfigOnce   sync.Once
	alertOnce      sync.Once
	alertRuleOnce  sync.Once
	ptzOnce        sync.Once
	streamOnce     sync.Once
	statisticsOnce sync.Once
	systemOnce     sync.Once
	deptOnce       sync.Once
}

func NewServiceProvider(daoProvider dao.DAOProvider, cfg *config.Config) ServiceProvider {
	return &serviceProvider{
		daoProvider: daoProvider,
		cfg:         cfg,
	}
}

func (p *serviceProvider) UserService() UserService {
	p.userOnce.Do(func() {
		p.userService = NewUserService(p.daoProvider, p.cfg.JWT.Secret, p.cfg.JWT.AccessExpire)
	})
	return p.userService
}

func (p *serviceProvider) RoleService() RoleService {
	p.roleOnce.Do(func() {
		p.roleService = NewRoleService(p.daoProvider)
	})
	return p.roleService
}

func (p *serviceProvider) DeviceService() DeviceService {
	p.deviceOnce.Do(func() {
		p.deviceService = NewDeviceService(p.daoProvider)
	})
	return p.deviceService
}

func (p *serviceProvider) ChannelService() ChannelService {
	p.channelOnce.Do(func() {
		p.channelService = NewChannelService(p.daoProvider)
	})
	return p.channelService
}

func (p *serviceProvider) AIConfigService() AIConfigService {
	p.aiConfigOnce.Do(func() {
		p.aiConfigService = NewAIConfigService(p.daoProvider)
	})
	return p.aiConfigService
}

func (p *serviceProvider) AlertService() AlertService {
	p.alertOnce.Do(func() {
		p.alertService = NewAlertService(p.daoProvider)
	})
	return p.alertService
}

func (p *serviceProvider) AlertRuleService() AlertRuleService {
	p.alertRuleOnce.Do(func() {
		p.alertRuleService = NewAlertRuleService(p.daoProvider)
	})
	return p.alertRuleService
}

func (p *serviceProvider) PTZService() PTZService {
	p.ptzOnce.Do(func() {
		p.ptzService = NewPTZService(p.daoProvider)
	})
	return p.ptzService
}

func (p *serviceProvider) StreamService() StreamService {
	p.streamOnce.Do(func() {
		p.streamService = NewStreamService(p.daoProvider)
	})
	return p.streamService
}

func (p *serviceProvider) StatisticsService() StatisticsService {
	p.statisticsOnce.Do(func() {
		p.statisticsService = NewStatisticsService(p.daoProvider)
	})
	return p.statisticsService
}

func (p *serviceProvider) SystemService() SystemService {
	p.systemOnce.Do(func() {
		p.systemService = NewSystemService(p.daoProvider)
	})
	return p.systemService
}

func (p *serviceProvider) DeptService() DeptService {
	p.deptOnce.Do(func() {
		p.deptService = NewDeptService(p.daoProvider)
	})
	return p.deptService
}

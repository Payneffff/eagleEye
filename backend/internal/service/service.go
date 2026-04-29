package service

import (
	"eagleeye/internal/config"
	"eagleeye/internal/dao"
)

// ServiceProvider 服务提供者接口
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

// serviceProvider 服务提供者实现
type serviceProvider struct {
	daoProvider dao.DAOProvider
	cfg         *config.Config

	userService      UserService
	roleService      RoleService
	deviceService    DeviceService
	channelService   ChannelService
	aiConfigService  AIConfigService
	alertService     AlertService
	alertRuleService AlertRuleService
	ptzService       PTZService
	streamService    StreamService
	statisticsService StatisticsService
	systemService    SystemService
	deptService      DeptService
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

func (p *serviceProvider) RoleService() RoleService {
	if p.roleService == nil {
		p.roleService = NewRoleService(p.daoProvider)
	}
	return p.roleService
}

func (p *serviceProvider) DeviceService() DeviceService {
	if p.deviceService == nil {
		p.deviceService = NewDeviceService(p.daoProvider)
	}
	return p.deviceService
}

func (p *serviceProvider) ChannelService() ChannelService {
	if p.channelService == nil {
		p.channelService = NewChannelService(p.daoProvider)
	}
	return p.channelService
}

func (p *serviceProvider) AIConfigService() AIConfigService {
	if p.aiConfigService == nil {
		p.aiConfigService = NewAIConfigService(p.daoProvider)
	}
	return p.aiConfigService
}

func (p *serviceProvider) AlertService() AlertService {
	if p.alertService == nil {
		p.alertService = NewAlertService(p.daoProvider)
	}
	return p.alertService
}

func (p *serviceProvider) AlertRuleService() AlertRuleService {
	if p.alertRuleService == nil {
		p.alertRuleService = NewAlertRuleService(p.daoProvider)
	}
	return p.alertRuleService
}

func (p *serviceProvider) PTZService() PTZService {
	if p.ptzService == nil {
		p.ptzService = NewPTZService(p.daoProvider)
	}
	return p.ptzService
}

func (p *serviceProvider) StreamService() StreamService {
	if p.streamService == nil {
		p.streamService = NewStreamService(p.daoProvider)
	}
	return p.streamService
}

func (p *serviceProvider) StatisticsService() StatisticsService {
	if p.statisticsService == nil {
		p.statisticsService = NewStatisticsService(p.daoProvider)
	}
	return p.statisticsService
}

func (p *serviceProvider) SystemService() SystemService {
	if p.systemService == nil {
		p.systemService = NewSystemService(p.daoProvider)
	}
	return p.systemService
}

func (p *serviceProvider) DeptService() DeptService {
	if p.deptService == nil {
		p.deptService = NewDeptService(p.daoProvider)
	}
	return p.deptService
}

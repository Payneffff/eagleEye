package service

import (
	"context"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/model/entity"
	"eagleeye/internal/model/request"
	"eagleeye/internal/pkg/errorx"
	"fmt"
	"time"
)

// AlertService 告警服务接口
type AlertService interface {
	List(ctx context.Context, req request.AlertListRequest) (*dto.AlertListResponse, error)
	GetByID(ctx context.Context, id uint64) (*dto.AlertDetailResponse, error)
	Acknowledge(ctx context.Context, id uint64) error
	Handle(ctx context.Context, id uint64, req *dto.HandleAlertRequest) error
	BatchHandle(ctx context.Context, ids []uint64, status int, remark string) error
	GetStatistics(ctx context.Context, startDate, endDate string) (map[string]interface{}, error)
}

// AlertRuleService 告警规则服务接口
type AlertRuleService interface {
	List(ctx context.Context, page, pageSize int) ([]*entity.AlertRule, int64, error)
	Create(ctx context.Context, req *dto.CreateAlertRuleRequest) (*entity.AlertRule, error)
	Update(ctx context.Context, id uint64, req *dto.UpdateAlertRuleRequest) (*entity.AlertRule, error)
	Delete(ctx context.Context, id uint64) error
	GetActiveRules(ctx context.Context) ([]*entity.AlertRule, error)
	ToggleStatus(ctx context.Context, id uint64, status int) error
}

// alertService 告警服务实现
type alertService struct {
	daoProvider dao.DAOProvider
}

// NewAlertService 创建告警服务
func NewAlertService(daoProvider dao.DAOProvider) AlertService {
	return &alertService{daoProvider: daoProvider}
}

func (s *alertService) List(ctx context.Context, req request.AlertListRequest) (*dto.AlertListResponse, error) {
	var startTime, endTime *time.Time
	if req.StartTime != "" {
		t, _ := time.Parse("2006-01-02 15:04:05", req.StartTime)
		startTime = &t
	}
	if req.EndTime != "" {
		t, _ := time.Parse("2006-01-02 15:04:05", req.EndTime)
		endTime = &t
	}

	alerts, total, err := s.daoProvider.AlertDAO().List(ctx, req.Page, req.PageSize, req.ChannelID, req.AlertType, req.AlertLevel, req.Status, startTime, endTime)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	var list []*dto.AlertItemResponse
	for _, alert := range alerts {
		list = append(list, &dto.AlertItemResponse{
			ID:           alert.ID,
			AlertNo:      alert.AlertNo,
			ChannelID:    alert.ChannelID,
			ChannelName:  fmt.Sprintf("通道%d", alert.ChannelID),
			DeviceName:   "设备",
			AlertType:    alert.AlertType,
			AlertLevel:   alert.AlertLevel,
			AlertTitle:   alert.AlertTitle,
			AlertContent: alert.AlertContent,
			Confidence:   alert.Confidence,
			SnapshotURL:  alert.SnapshotURL,
			Status:       alert.Status,
			Location:     alert.Location,
			AlertTime:    alert.AlertTime.Format("2006-01-02T15:04:05Z"),
		})
	}

	stats, _ := s.daoProvider.AlertDAO().GetStatistics(ctx, "", "")

	return &dto.AlertListResponse{
		List:      list,
		Total:     total,
		Page:      req.Page,
		PageSize:  req.PageSize,
		Stats:     stats,
	}, nil
}

func (s *alertService) GetByID(ctx context.Context, id uint64) (*dto.AlertDetailResponse, error) {
	alert, err := s.daoProvider.AlertDAO().GetByID(ctx, id)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	if alert == nil {
		return nil, errorx.New(errorx.ErrAlertNotFound)
	}

	return &dto.AlertDetailResponse{
		ID:           alert.ID,
		AlertNo:      alert.AlertNo,
		ChannelID:    alert.ChannelID,
		ChannelName:  fmt.Sprintf("通道%d", alert.ChannelID),
		DeviceName:   "设备",
		AlertType:    alert.AlertType,
		AlertLevel:   alert.AlertLevel,
		AlertTitle:   alert.AlertTitle,
		AlertContent: alert.AlertContent,
		Confidence:   alert.Confidence,
		SnapshotURL:  alert.SnapshotURL,
		VideoURL:     alert.VideoURL,
		Status:       alert.Status,
		HandlerName:  alert.HandlerName,
		HandleRemark: alert.HandleRemark,
		HandledAt:    func() string { if alert.HandledAt != nil { return alert.HandledAt.Format("2006-01-02T15:04:05Z") }; return "" }(),
		Location:     alert.Location,
		AlertTime:    alert.AlertTime.Format("2006-01-02T15:04:05Z"),
		CreatedAt:    alert.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *alertService) Acknowledge(ctx context.Context, id uint64) error {
	alert, err := s.daoProvider.AlertDAO().GetByID(ctx, id)
	if err != nil || alert == nil {
		return errorx.New(errorx.ErrAlertNotFound)
	}
	if alert.Status != 0 {
		return errorx.NewWithMsg(400, "告警已确认或处理")
	}

	now := time.Now()
	alert.Status = 1
	alert.HandledAt = &now
	return s.daoProvider.AlertDAO().Update(ctx, alert)
}

func (s *alertService) Handle(ctx context.Context, id uint64, req *dto.HandleAlertRequest) error {
	alert, err := s.daoProvider.AlertDAO().GetByID(ctx, id)
	if err != nil || alert == nil {
		return errorx.New(errorx.ErrAlertNotFound)
	}

	now := time.Now()
	alert.Status = req.Status
	alert.HandleRemark = req.Remark
	alert.HandledAt = &now
	return s.daoProvider.AlertDAO().Update(ctx, alert)
}

func (s *alertService) BatchHandle(ctx context.Context, ids []uint64, status int, remark string) error {
	for _, id := range ids {
		s.Handle(ctx, id, &dto.HandleAlertRequest{Status: status, Remark: remark})
	}
	return nil
}

func (s *alertService) GetStatistics(ctx context.Context, startDate, endDate string) (map[string]interface{}, error) {
	stats, err := s.daoProvider.AlertDAO().GetStatistics(ctx, startDate, endDate)
	if err != nil {
		return nil, errorx.Wrap(errorx.ErrInternal, err)
	}
	return stats, nil
}

// alertRuleService 告警规则服务实现
type alertRuleService struct {
	daoProvider dao.DAOProvider
}

// NewAlertRuleService 创建告警规则服务
func NewAlertRuleService(daoProvider dao.DAOProvider) AlertRuleService {
	return &alertRuleService{daoProvider: daoProvider}
}

func (s *alertRuleService) List(ctx context.Context, page, pageSize int) ([]*entity.AlertRule, int64, error) {
	return s.daoProvider.AlertRuleDAO().List(ctx, page, pageSize)
}

func (s *alertRuleService) Create(ctx context.Context, req *dto.CreateAlertRuleRequest) (*entity.AlertRule, error) {
	rule := &entity.AlertRule{
		RuleName:        req.RuleName,
		DetectTypes:     req.DetectTypesStr,
		ChannelIDs:      req.ChannelIDsStr,
		ConfidenceMin:   req.ConfidenceMin,
		TimeStart:       req.TimeStart,
		TimeEnd:         req.TimeEnd,
		AlertLevel:      req.AlertLevel,
		SuppressEnabled: req.SuppressEnabled,
		SuppressDuration: req.SuppressDuration,
		SuppressScope:   req.SuppressScope,
		NotifyInternal:  req.NotifyInternal,
		NotifyWebsocket: req.NotifyWebsocket,
		NotifyWebhook:   req.NotifyWebhook,
		WebhookURL:      req.WebhookURL,
		NotifyEmail:     req.NotifyEmail,
		EmailRecipients: req.EmailRecipients,
		NotifySMS:       req.NotifySMS,
		SMSRecipients:   req.SMSRecipients,
		Status:          1,
	}

	if err := s.daoProvider.AlertRuleDAO().Create(ctx, rule); err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return rule, nil
}

func (s *alertRuleService) Update(ctx context.Context, id uint64, req *dto.UpdateAlertRuleRequest) (*entity.AlertRule, error) {
	rule, err := s.daoProvider.AlertRuleDAO().GetByID(ctx, id)
	if err != nil || rule == nil {
		return nil, errorx.New(errorx.ErrAlertRuleNotFound)
	}

	rule.RuleName = req.RuleName
	rule.DetectTypes = req.DetectTypesStr
	rule.ChannelIDs = req.ChannelIDsStr
	rule.ConfidenceMin = req.ConfidenceMin
	rule.TimeStart = req.TimeStart
	rule.TimeEnd = req.TimeEnd
	rule.AlertLevel = req.AlertLevel
	rule.SuppressEnabled = req.SuppressEnabled
	rule.SuppressDuration = req.SuppressDuration
	rule.SuppressScope = req.SuppressScope
	rule.NotifyInternal = req.NotifyInternal
	rule.NotifyWebsocket = req.NotifyWebsocket
	rule.NotifyWebhook = req.NotifyWebhook
	rule.WebhookURL = req.WebhookURL
	rule.NotifyEmail = req.NotifyEmail
	rule.EmailRecipients = req.EmailRecipients
	rule.NotifySMS = req.NotifySMS
	rule.SMSRecipients = req.SMSRecipients

	if err := s.daoProvider.AlertRuleDAO().Update(ctx, rule); err != nil {
		return nil, errorx.Wrap(errorx.ErrDatabaseError, err)
	}

	return rule, nil
}

func (s *alertRuleService) Delete(ctx context.Context, id uint64) error {
	return s.daoProvider.AlertRuleDAO().Delete(ctx, id)
}

func (s *alertRuleService) GetActiveRules(ctx context.Context) ([]*entity.AlertRule, error) {
	return s.daoProvider.AlertRuleDAO().GetActiveRules(ctx)
}

func (s *alertRuleService) ToggleStatus(ctx context.Context, id uint64, status int) error {
	rule, err := s.daoProvider.AlertRuleDAO().GetByID(ctx, id)
	if err != nil || rule == nil {
		return errorx.New(errorx.ErrAlertRuleNotFound)
	}
	rule.Status = status
	return s.daoProvider.AlertRuleDAO().Update(ctx, rule)
}

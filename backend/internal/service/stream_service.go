package service

import (
	"context"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"time"
)

// StreamService 视频流服务接口
type StreamService interface {
	GetStreamURL(ctx context.Context, channelID uint64, protocol string) (*dto.StreamURLResponse, error)
	StartRecord(ctx context.Context, channelID uint64) error
	StopRecord(ctx context.Context, channelID uint64) error
	Snapshot(ctx context.Context, channelID uint64) (*dto.SnapshotResponse, error)
	GetRecordings(ctx context.Context, channelID uint64, startTime, endTime string) ([]map[string]interface{}, error)
}

// streamService 视频流服务实现
type streamService struct {
	daoProvider dao.DAOProvider
}

// NewStreamService 创建视频流服务
func NewStreamService(daoProvider dao.DAOProvider) StreamService {
	return &streamService{daoProvider: daoProvider}
}

func (s *streamService) GetStreamURL(ctx context.Context, channelID uint64, protocol string) (*dto.StreamURLResponse, error) {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil || channel == nil {
		return nil, errorx.New(errorx.ErrChannelNotFound)
	}

	var playURL string
	switch protocol {
	case "webrtc":
		playURL = "wss://localhost:8002/live/" + string(channelID)
	case "hls":
		playURL = "http://localhost:8002/live/" + string(channelID) + "/index.m3u8"
	case "flv":
		playURL = "http://localhost:8002/live/" + string(channelID) + ".flv"
	default:
		playURL = channel.StreamURL
	}

	return &dto.StreamURLResponse{
		ChannelID: channelID,
		Protocol:  protocol,
		PlayURL:   playURL,
		ExpiresAt: time.Now().Add(24 * time.Hour).Unix(),
	}, nil
}

func (s *streamService) StartRecord(ctx context.Context, channelID uint64) error {
	_, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil {
		return errorx.New(errorx.ErrChannelNotFound)
	}
	return nil
}

func (s *streamService) StopRecord(ctx context.Context, channelID uint64) error {
	_, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil {
		return errorx.New(errorx.ErrChannelNotFound)
	}
	return nil
}

func (s *streamService) Snapshot(ctx context.Context, channelID uint64) (*dto.SnapshotResponse, error) {
	_, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil {
		return nil, errorx.New(errorx.ErrChannelNotFound)
	}

	return &dto.SnapshotResponse{
		SnapshotURL: "https://minio/snapshots/channel_" + string(channelID) + "_" + time.Now().Format("20060102150405") + ".jpg",
		Timestamp:   time.Now().Format(time.RFC3339),
	}, nil
}

func (s *streamService) GetRecordings(ctx context.Context, channelID uint64, startTime, endTime string) ([]map[string]interface{}, error) {
	_, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil {
		return nil, errorx.New(errorx.ErrChannelNotFound)
	}

	return []map[string]interface{}{
		{"id": 1, "channel_id": channelID, "start_time": startTime, "end_time": endTime, "duration": 3600, "file_size": "100MB", "url": "https://minio/recordings/1.mp4"},
	}, nil
}

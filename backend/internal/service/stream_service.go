package service

import (
	"context"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/pkg/errorx"
	"fmt"
	"os"
	"time"
)

type StreamService interface {
	GetStreamURL(ctx context.Context, channelID uint64, protocol string) (*dto.StreamURLResponse, error)
	StartRecord(ctx context.Context, channelID uint64) error
	StopRecord(ctx context.Context, channelID uint64) error
	Snapshot(ctx context.Context, channelID uint64) (*dto.SnapshotResponse, error)
	GetRecordings(ctx context.Context, channelID uint64, startTime, endTime string) ([]map[string]interface{}, error)
}

type streamService struct {
	daoProvider dao.DAOProvider
}

func NewStreamService(daoProvider dao.DAOProvider) StreamService {
	return &streamService{daoProvider: daoProvider}
}

func getStreamBaseURL() string {
	return os.Getenv("STREAM_BASE_URL")
}

func getMinioEndpoint() string {
	return os.Getenv("MINIO_ENDPOINT")
}

func (s *streamService) GetStreamURL(ctx context.Context, channelID uint64, protocol string) (*dto.StreamURLResponse, error) {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil || channel == nil {
		return nil, errorx.New(errorx.ErrChannelNotFound)
	}

	var playURL string
	baseURL := getStreamBaseURL()
	idStr := fmt.Sprintf("%d", channelID)

	switch protocol {
	case "webrtc":
		playURL = fmt.Sprintf("wss://%s/live/%s", baseURL, idStr)
	case "hls":
		playURL = fmt.Sprintf("http://%s/live/%s/index.m3u8", baseURL, idStr)
	case "flv":
		playURL = fmt.Sprintf("http://%s/live/%s.flv", baseURL, idStr)
	case "rtmp":
		playURL = fmt.Sprintf("rtmp://%s/live/%s", baseURL, idStr)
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

	minioEndpoint := getMinioEndpoint()
	idStr := fmt.Sprintf("%d", channelID)
	snapshotURL := fmt.Sprintf("http://%s/eagleeye/snapshots/channel_%s_%s.jpg", minioEndpoint, idStr, time.Now().Format("20060102150405"))

	return &dto.SnapshotResponse{
		SnapshotURL: snapshotURL,
		Timestamp:   time.Now().Format(time.RFC3339),
	}, nil
}

func (s *streamService) GetRecordings(ctx context.Context, channelID uint64, startTime, endTime string) ([]map[string]interface{}, error) {
	_, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil {
		return nil, errorx.New(errorx.ErrChannelNotFound)
	}

	return []map[string]interface{}{}, nil
}

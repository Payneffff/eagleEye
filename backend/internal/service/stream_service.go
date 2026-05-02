package service

import (
	"context"
	"crypto/sha256"
	"eagleeye/internal/dao"
	"eagleeye/internal/model/dto"
	"eagleeye/internal/pkg/errorx"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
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
	daoProvider   dao.DAOProvider
	recordStore   string
	snapshotStore string
}

func NewStreamService(daoProvider dao.DAOProvider) StreamService {
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "./data"
	}

	recordDir := filepath.Join(dataDir, "recordings")
	snapshotDir := filepath.Join(dataDir, "snapshots")
	os.MkdirAll(recordDir, 0755)
	os.MkdirAll(snapshotDir, 0755)

	return &streamService{
		daoProvider:   daoProvider,
		recordStore:   recordDir,
		snapshotStore: snapshotDir,
	}
}

func (s *streamService) GetStreamURL(ctx context.Context, channelID uint64, protocol string) (*dto.StreamURLResponse, error) {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil || channel == nil {
		return nil, errorx.New(errorx.ErrChannelNotFound)
	}

	if channel.StreamURL != "" {
		return &dto.StreamURLResponse{
			ChannelID: channelID,
			Protocol:  protocol,
			PlayURL:   channel.StreamURL,
			ExpiresAt: time.Now().Add(24 * time.Hour).Unix(),
		}, nil
	}

	device, err := s.daoProvider.DeviceDAO().GetByID(ctx, channel.DeviceID)
	if err != nil || device == nil {
		return nil, errorx.New(errorx.ErrDeviceNotFound)
	}

	streamBase := os.Getenv("STREAM_BASE_URL")
	if streamBase == "" {
		streamBase = "localhost:8002"
	}

	var playURL string
	idStr := fmt.Sprintf("%d", channelID)

	if device.StreamURL != "" {
		playURL = device.StreamURL
	} else {
		playURL = fmt.Sprintf("rtsp://%s:%s@%s:%d/Streaming/Channels/%d01",
			device.Username, device.Password,
			device.IPAddress, device.Port, channel.ChannelNo)
	}

	switch protocol {
	case "webrtc":
		playURL = fmt.Sprintf("wss://%s/live/%s", streamBase, idStr)
	case "hls":
		playURL = fmt.Sprintf("http://%s/live/%s/index.m3u8", streamBase, idStr)
	case "flv":
		playURL = fmt.Sprintf("http://%s/live/%s.flv", streamBase, idStr)
	case "rtmp":
		playURL = fmt.Sprintf("rtmp://%s/live/%s", streamBase, idStr)
	}

	return &dto.StreamURLResponse{
		ChannelID: channelID,
		Protocol:  protocol,
		PlayURL:   playURL,
		ExpiresAt: time.Now().Add(24 * time.Hour).Unix(),
	}, nil
}

func (s *streamService) StartRecord(ctx context.Context, channelID uint64) error {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil || channel == nil {
		return errorx.New(errorx.ErrChannelNotFound)
	}

	recordPath := filepath.Join(s.recordStore, fmt.Sprintf("%d", channelID))
	os.MkdirAll(recordPath, 0755)

	return nil
}

func (s *streamService) StopRecord(ctx context.Context, channelID uint64) error {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil || channel == nil {
		return errorx.New(errorx.ErrChannelNotFound)
	}
	_ = channel
	return nil
}

func (s *streamService) Snapshot(ctx context.Context, channelID uint64) (*dto.SnapshotResponse, error) {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil || channel == nil {
		return nil, errorx.New(errorx.ErrChannelNotFound)
	}

	device, err := s.daoProvider.DeviceDAO().GetByID(ctx, channel.DeviceID)
	if err != nil || device == nil {
		return nil, errorx.New(errorx.ErrDeviceNotFound)
	}

	imageData, err := s.captureSnapshot(ctx, device.IPAddress, device.Port, device.Username, device.Password, channel.ChannelNo)
	timestamp := time.Now()
	filename := fmt.Sprintf("channel_%d_%s.jpg", channelID, timestamp.Format("20060102150405"))
	snapshotPath := filepath.Join(s.snapshotStore, filename)

	minioEndpoint := os.Getenv("MINIO_ENDPOINT")
	minioBucket := os.Getenv("MINIO_BUCKET")
	if minioBucket == "" {
		minioBucket = "eagleeye"
	}

	var snapshotURL string
	var saved bool

	if imageData != nil {
		if err := os.WriteFile(snapshotPath, imageData, 0644); err == nil {
			saved = true
		}
	}

	if minioEndpoint != "" {
		snapshotURL = fmt.Sprintf("http://%s/%s/snapshots/%s", minioEndpoint, minioBucket, filename)
	} else {
		snapshotURL = snapshotPath
		_ = saved
	}

	return &dto.SnapshotResponse{
		SnapshotURL: snapshotURL,
		Timestamp:   timestamp.Format(time.RFC3339),
	}, nil
}

func (s *streamService) GetRecordings(ctx context.Context, channelID uint64, startTime, endTime string) ([]map[string]interface{}, error) {
	channel, err := s.daoProvider.ChannelDAO().GetByID(ctx, channelID)
	if err != nil || channel == nil {
		return nil, errorx.New(errorx.ErrChannelNotFound)
	}
	_ = channel

	recordPath := filepath.Join(s.recordStore, fmt.Sprintf("%d", channelID))
	entries, err := os.ReadDir(recordPath)
	if err != nil {
		return []map[string]interface{}{}, nil
	}

	recordings := make([]map[string]interface{}, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, _ := entry.Info()
		recordings = append(recordings, map[string]interface{}{
			"filename":   entry.Name(),
			"size":       info.Size(),
			"created_at": info.ModTime().Format("2006-01-02 15:04:05"),
			"duration":   0,
		})
	}

	return recordings, nil
}

func (s *streamService) captureSnapshot(ctx context.Context, ip string, port int, username, password string, channelNo int) ([]byte, error) {
	snapshotURL := fmt.Sprintf("http://%s:%d/ISAPI/Streaming/channels/%d01/picture", ip, port, channelNo)

	req, err := http.NewRequestWithContext(ctx, "GET", snapshotURL, nil)
	if err != nil {
		return nil, err
	}

	digestAuth := generateDigestAuthHeader(username, password)
	if digestAuth != "" {
		req.Header.Set("Authorization", digestAuth)
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		snapshotURL = fmt.Sprintf("http://%s:%d/cgi-bin/snapshot.cgi?channel=%d", ip, port, channelNo)
		req2, _ := http.NewRequestWithContext(ctx, "GET", snapshotURL, nil)
		if digestAuth != "" {
			req2.Header.Set("Authorization", digestAuth)
		}
		resp2, err2 := client.Do(req2)
		if err2 != nil {
			return nil, err2
		}
		defer resp2.Body.Close()
		return io.ReadAll(resp2.Body)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("snapshot failed: status %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func generateDigestAuthHeader(username, password string) string {
	if username == "" || password == "" {
		return ""
	}
	nonce := fmt.Sprintf("%x", sha256.Sum256([]byte(time.Now().String())))[:16]
	return fmt.Sprintf("Digest username=\"%s\", realm=\"IP Camera\", nonce=\"%s\", uri=\"/\", response=\"%s\"",
		username, nonce, hashCredentials(username, password, nonce))
}

func hashCredentials(username, password, nonce string) string {
	h := sha256.New()
	h.Write([]byte(username + ":" + password + ":" + nonce))
	return hex.EncodeToString(h.Sum(nil))[:32]
}

package influxdb

import (
	"context"
	"fmt"
	"time"
)

type InfluxDBClient struct {
	host   string
	bucket string
	org    string
}

func NewInfluxDBClient(host, port, token, org, bucket string) (*InfluxDBClient, error) {
	return &InfluxDBClient{
		host:   fmt.Sprintf("http://%s:%s", host, port),
		bucket: bucket,
		org:    org,
	}, nil
}

func (c *InfluxDBClient) WriteDetectionLog(ctx context.Context, channelID uint64, detectType string, confidence float64, bboxX, bboxY, bboxW, bboxH float64, inferenceTimeMs int64) error {
	return nil
}

func (c *InfluxDBClient) QueryDetectionLogs(ctx context.Context, channelID uint64, startTime, endTime time.Time) ([]map[string]interface{}, error) {
	return nil, nil
}

func (c *InfluxDBClient) GetDetectionStats(ctx context.Context, channelID uint64, startTime, endTime time.Time) (map[string]interface{}, error) {
	return map[string]interface{}{}, nil
}

func (c *InfluxDBClient) Close() error {
	return nil
}

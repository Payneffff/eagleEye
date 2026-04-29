package influxdb

import (
	"context"
	"fmt"
	"time"

	influxdb3 "github.com/InfluxCommunity/influxdb3-go/v2/client"
)

// InfluxDBClient InfluxDB客户端
type InfluxDBClient struct {
	client *influxdb3.Client
	bucket string
	org    string
}

// NewInfluxDBClient 创建InfluxDB客户端
func NewInfluxDBClient(host, port, token, org, bucket string) (*InfluxDBClient, error) {
	url := fmt.Sprintf("http://%s:%s", host, port)
	
	client, err := influxdb3.New(influxdb3.Config{
		Host:     url,
		Token:    token,
		Database: bucket,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create influxdb client: %w", err)
	}

	return &InfluxDBClient{
		client: client,
		bucket: bucket,
		org:    org,
	}, nil
}

// WriteDetectionLog 写入检测日志
func (c *InfluxDBClient) WriteDetectionLog(ctx context.Context, channelID uint64, detectType string, confidence float64, bboxX, bboxY, bboxW, bboxH float64, inferenceTimeMs int64) error {
	query := fmt.Sprintf(`
		INSERT INTO detection_logs (channel_id, detect_type, confidence, bbox_x, bbox_y, bbox_w, bbox_h, inference_time_ms)
		VALUES (%d, '%s', %f, %f, %f, %f, %f, %d)`,
		channelID, detectType, confidence, bboxX, bboxY, bboxW, bboxH, inferenceTimeMs,
	)

	_, err := c.client.Query(ctx, query)
	return err
}

// QueryDetectionLogs 查询检测日志
func (c *InfluxDBClient) QueryDetectionLogs(ctx context.Context, channelID uint64, startTime, endTime time.Time) ([]map[string]interface{}, error) {
	query := fmt.Sprintf(`
		SELECT * FROM detection_logs
		WHERE channel_id = %d AND time >= '%s' AND time <= '%s'
		ORDER BY time DESC`,
		channelID, startTime.Format(time.RFC3339), endTime.Format(time.RFC3339),
	)

	iter, err := c.client.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	var results []map[string]interface{}
	for iter.Next() {
		row := iter.Value()
		results = append(results, row.Record().AsMap())
	}

	return results, nil
}

// GetDetectionStats 获取检测统计
func (c *InfluxDBClient) GetDetectionStats(ctx context.Context, channelID uint64, startTime, endTime time.Time) (map[string]interface{}, error) {
	query := fmt.Sprintf(`
		SELECT 
			COUNT(*) as total_count,
			detect_type,
			AVG(confidence) as avg_confidence
		FROM detection_logs
		WHERE channel_id = %d AND time >= '%s' AND time <= '%s'
		GROUP BY detect_type`,
		channelID, startTime.Format(time.RFC3339), endTime.Format(time.RFC3339),
	)

	iter, err := c.client.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	stats := make(map[string]float64)
	for iter.Next() {
		row := iter.Value()
		record := row.Record()
		detectType := record.FieldByName("detect_type").Value().(string)
		count := record.FieldByName("total_count").Value().(int64)
		stats[detectType] = float64(count)
	}

	return map[string]interface{}{
		"by_type": stats,
	}, nil
}

// Close 关闭连接
func (c *InfluxDBClient) Close() error {
	c.client.Close()
	return nil
}

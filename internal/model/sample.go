// Sample 领域模型（时序采样点，挂靠指标）。
package model

import (
	"strings"
	"time"
)

type Sample struct {
	ID        string    `json:"id"`
	MetricID  string    `json:"metric_id"`
	Value     float64   `json:"value"`
	Source    string    `json:"source"`
	Timestamp int64     `json:"timestamp"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Sample) Validate() error {
	x.MetricID = strings.TrimSpace(x.MetricID)
	if x.MetricID == "" {
		return NewValidationError("metric_id", "指标ID不能为空")
	}
	if x.Value < 0 {
		return NewValidationError("value", "采样值不能为负数")
	}
	x.Source = strings.TrimSpace(x.Source)
	if x.Timestamp <= 0 {
		return NewValidationError("timestamp", "时间戳必须为正数")
	}
	return nil
}

type SampleFilter struct {
	MetricId string
	Source   string
}

func (f SampleFilter) Match(x *Sample) bool {
	if f.MetricId != "" && x.MetricID != f.MetricId {
		return false
	}
	if f.Source != "" && x.Source != f.Source {
		return false
	}
	return true
}

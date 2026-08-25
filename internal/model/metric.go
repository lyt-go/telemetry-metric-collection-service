// Metric 领域模型（指标定义，登记 counter/gauge/histogram 三类指标）。
package model

import (
	"strings"
	"time"
)

const (
	MetricStatusActive   = "active"
	MetricStatusInactive = "inactive"
	MetricTypeCounter    = "counter"
	MetricTypeGauge      = "gauge"
	MetricTypeHistogram  = "histogram"
)

type Metric struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Unit        string    `json:"unit"`
	Description string    `json:"description"`
	Labels      []string  `json:"labels"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (x *Metric) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "指标名称不能为空")
	}
	x.Type = strings.TrimSpace(x.Type)
	if x.Type == "" {
		return NewValidationError("type", "指标类型不能为空")
	}
	if x.Type != "" {
		switch x.Type {
		case "counter", "gauge", "histogram":
		default:
			return NewValidationError("type", "指标类型不合法")
		}
	}
	x.Unit = strings.TrimSpace(x.Unit)
	x.Description = strings.TrimSpace(x.Description)
	if x.Status == "" {
		x.Status = MetricStatusActive
	}
	if !MetricValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func MetricValidStatus(s string) bool {
	switch s {
	case "active", "inactive":
		return true
	default:
		return false
	}
}

var metricTransitions = map[string]map[string]bool{
	MetricStatusActive:   {"inactive": true},
	MetricStatusInactive: {"active": true},
}

func MetricCanTransition(from, to string) bool {
	if m, ok := metricTransitions[from]; ok {
		return m[to]
	}
	return false
}

type MetricFilter struct {
	Type    string
	Status  string
	Keyword string
}

func (f MetricFilter) Match(x *Metric) bool {
	if f.Type != "" && x.Type != f.Type {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(x.Name), k) {
			return false
		}
	}
	return true
}

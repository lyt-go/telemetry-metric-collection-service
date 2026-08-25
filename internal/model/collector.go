// Collector 领域模型（采集器，从来源拉取指标）。
package model

import (
	"strings"
	"time"
)

const (
	CollectorStatusIdle    = "idle"
	CollectorStatusRunning = "running"
	CollectorStatusPaused  = "paused"
)

type Collector struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Source    string    `json:"source"`
	MetricIDs []string  `json:"metric_ids"`
	Schedule  string    `json:"schedule"`
	Timeout   int       `json:"timeout"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Collector) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "名称不能为空")
	}
	x.Source = strings.TrimSpace(x.Source)
	if x.Source == "" {
		return NewValidationError("source", "采集来源不能为空")
	}
	x.Schedule = strings.TrimSpace(x.Schedule)
	if x.Timeout <= 0 {
		return NewValidationError("timeout", "超时秒数必须为正数")
	}
	if x.Status == "" {
		x.Status = CollectorStatusIdle
	}
	if !CollectorValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func CollectorValidStatus(s string) bool {
	switch s {
	case "idle", "running", "paused":
		return true
	default:
		return false
	}
}

var collectorTransitions = map[string]map[string]bool{
	CollectorStatusIdle:    {"running": true},
	CollectorStatusRunning: {"paused": true},
	CollectorStatusPaused:  {"running": true, "idle": true},
}

func CollectorCanTransition(from, to string) bool {
	if m, ok := collectorTransitions[from]; ok {
		return m[to]
	}
	return false
}

type CollectorFilter struct {
	Source string
	Status string
}

func (f CollectorFilter) Match(x *Collector) bool {
	if f.Source != "" && x.Source != f.Source {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}

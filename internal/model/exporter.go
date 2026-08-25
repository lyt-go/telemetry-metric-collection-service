// Exporter 领域模型（导出目标，周期性推送指标）。
package model

import (
	"strings"
	"time"
)

const (
	ExporterStatusRunning    = "running"
	ExporterStatusStopped    = "stopped"
	ExporterFormatPrometheus = "prometheus"
	ExporterFormatJson       = "json"
)

type Exporter struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Endpoint  string    `json:"endpoint"`
	Format    string    `json:"format"`
	Interval  int       `json:"interval"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Exporter) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "名称不能为空")
	}
	x.Endpoint = strings.TrimSpace(x.Endpoint)
	if x.Endpoint == "" {
		return NewValidationError("endpoint", "目标地址不能为空")
	}
	x.Format = strings.TrimSpace(x.Format)
	if x.Format == "" {
		return NewValidationError("format", "格式不能为空")
	}
	if x.Format != "" {
		switch x.Format {
		case "prometheus", "json":
		default:
			return NewValidationError("format", "格式不合法")
		}
	}
	if x.Interval <= 0 {
		return NewValidationError("interval", "间隔秒数必须为正数")
	}
	if x.Status == "" {
		x.Status = ExporterStatusRunning
	}
	if !ExporterValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func ExporterValidStatus(s string) bool {
	switch s {
	case "running", "stopped":
		return true
	default:
		return false
	}
}

var exporterTransitions = map[string]map[string]bool{
	ExporterStatusRunning: {"stopped": true},
	ExporterStatusStopped: {"running": true},
}

func ExporterCanTransition(from, to string) bool {
	if m, ok := exporterTransitions[from]; ok {
		return m[to]
	}
	return false
}

type ExporterFilter struct {
	Format string
	Status string
}

func (f ExporterFilter) Match(x *Exporter) bool {
	if f.Format != "" && x.Format != f.Format {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}

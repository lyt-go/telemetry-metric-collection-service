// Aggregation 领域模型（聚合规则，按窗口与方法聚合采样）。
package model

import (
	"strings"
	"time"
)

const (
	AggregationStatusEnabled  = "enabled"
	AggregationStatusDisabled = "disabled"
	AggregationMethodSum      = "sum"
	AggregationMethodAvg      = "avg"
	AggregationMethodMax      = "max"
	AggregationMethodMin      = "min"
	AggregationMethodCount    = "count"
)

type Aggregation struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	MetricID  string    `json:"metric_id"`
	Window    int       `json:"window"`
	Method    string    `json:"method"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Aggregation) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "规则名不能为空")
	}
	x.MetricID = strings.TrimSpace(x.MetricID)
	if x.MetricID == "" {
		return NewValidationError("metric_id", "指标ID不能为空")
	}
	if x.Window <= 0 {
		return NewValidationError("window", "窗口秒数必须为正数")
	}
	x.Method = strings.TrimSpace(x.Method)
	if x.Method == "" {
		return NewValidationError("method", "聚合方法不能为空")
	}
	if x.Method != "" {
		switch x.Method {
		case "sum", "avg", "max", "min", "count":
		default:
			return NewValidationError("method", "聚合方法不合法")
		}
	}
	if x.Status == "" {
		x.Status = AggregationStatusEnabled
	}
	if !AggregationValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func AggregationValidStatus(s string) bool {
	switch s {
	case "enabled", "disabled":
		return true
	default:
		return false
	}
}

var aggregationTransitions = map[string]map[string]bool{
	AggregationStatusEnabled:  {"disabled": true},
	AggregationStatusDisabled: {"enabled": true},
}

func AggregationCanTransition(from, to string) bool {
	if m, ok := aggregationTransitions[from]; ok {
		return m[to]
	}
	return false
}

type AggregationFilter struct {
	Method string
	Status string
}

func (f AggregationFilter) Match(x *Aggregation) bool {
	if f.Method != "" && x.Method != f.Method {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}

// AlertRule 领域模型（告警规则，阈值触发分级告警）。
package model

import (
	"strings"
	"time"
)

const (
	AlertRuleStatusEnabled    = "enabled"
	AlertRuleStatusDisabled   = "disabled"
	AlertRuleConditionGt      = "gt"
	AlertRuleConditionLt      = "lt"
	AlertRuleConditionGte     = "gte"
	AlertRuleConditionLte     = "lte"
	AlertRuleConditionEq      = "eq"
	AlertRuleSeverityCritical = "critical"
	AlertRuleSeverityWarning  = "warning"
	AlertRuleSeverityInfo     = "info"
)

type AlertRule struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	MetricID  string    `json:"metric_id"`
	Condition string    `json:"condition"`
	Threshold float64   `json:"threshold"`
	Severity  string    `json:"severity"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *AlertRule) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "规则名不能为空")
	}
	x.MetricID = strings.TrimSpace(x.MetricID)
	if x.MetricID == "" {
		return NewValidationError("metric_id", "指标ID不能为空")
	}
	x.Condition = strings.TrimSpace(x.Condition)
	if x.Condition == "" {
		return NewValidationError("condition", "条件不能为空")
	}
	if x.Condition != "" {
		switch x.Condition {
		case "gt", "lt", "gte", "lte", "eq":
		default:
			return NewValidationError("condition", "条件不合法")
		}
	}
	if x.Threshold < 0 {
		return NewValidationError("threshold", "阈值不能为负数")
	}
	x.Severity = strings.TrimSpace(x.Severity)
	if x.Severity == "" {
		return NewValidationError("severity", "级别不能为空")
	}
	if x.Severity != "" {
		switch x.Severity {
		case "critical", "warning", "info":
		default:
			return NewValidationError("severity", "级别不合法")
		}
	}
	if x.Status == "" {
		x.Status = AlertRuleStatusEnabled
	}
	if !AlertRuleValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func AlertRuleValidStatus(s string) bool {
	switch s {
	case "enabled", "disabled":
		return true
	default:
		return false
	}
}

var alert_ruleTransitions = map[string]map[string]bool{
	AlertRuleStatusEnabled:  {"disabled": true},
	AlertRuleStatusDisabled: {"enabled": true},
}

func AlertRuleCanTransition(from, to string) bool {
	if m, ok := alert_ruleTransitions[from]; ok {
		return m[to]
	}
	return false
}

type AlertRuleFilter struct {
	Severity string
	Status   string
}

func (f AlertRuleFilter) Match(x *AlertRule) bool {
	if f.Severity != "" && x.Severity != f.Severity {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}

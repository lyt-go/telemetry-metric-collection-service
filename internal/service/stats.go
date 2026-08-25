package service

import (
	"metriccollector/internal/model"
)

// Overview 返回全局统计总览：每个实体的总数与按状态分布。
func (s *Service) Overview() map[string]interface{} {
	return map[string]interface{}{
		"metrics":      s.countByStatus("Metric", s.store.ListMetrics()),
		"samples":      s.countByStatus("Sample", s.store.ListSamples()),
		"aggregations": s.countByStatus("Aggregation", s.store.ListAggregations()),
		"alert-rules":  s.countByStatus("AlertRule", s.store.ListAlertRules()),
		"exporters":    s.countByStatus("Exporter", s.store.ListExporters()),
		"collectors":   s.countByStatus("Collector", s.store.ListCollectors()),
	}
}

func (s *Service) countByStatus(kind string, list interface{}) map[string]interface{} {
	switch items := list.(type) {
	case []*model.Metric:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	case []*model.Sample:
		return map[string]interface{}{"total": len(items)}
	case []*model.Aggregation:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	case []*model.AlertRule:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	case []*model.Exporter:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	case []*model.Collector:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	}
	return map[string]interface{}{"total": 0, "by_status": map[string]int{}}
}

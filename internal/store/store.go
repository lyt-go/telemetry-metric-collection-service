// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"metriccollector/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateMetric(x *model.Metric) error
	GetMetric(id string) (*model.Metric, error)
	GetMetricByName(v string) (*model.Metric, error)
	ListMetrics() []*model.Metric
	UpdateMetric(x *model.Metric) error
	DeleteMetric(id string) error
	CreateSample(x *model.Sample) error
	GetSample(id string) (*model.Sample, error)
	ListSamples() []*model.Sample
	DeleteSample(id string) error
	CreateAggregation(x *model.Aggregation) error
	GetAggregation(id string) (*model.Aggregation, error)
	GetAggregationByName(v string) (*model.Aggregation, error)
	ListAggregations() []*model.Aggregation
	UpdateAggregation(x *model.Aggregation) error
	DeleteAggregation(id string) error
	CreateAlertRule(x *model.AlertRule) error
	GetAlertRule(id string) (*model.AlertRule, error)
	GetAlertRuleByName(v string) (*model.AlertRule, error)
	ListAlertRules() []*model.AlertRule
	UpdateAlertRule(x *model.AlertRule) error
	DeleteAlertRule(id string) error
	CreateExporter(x *model.Exporter) error
	GetExporter(id string) (*model.Exporter, error)
	GetExporterByName(v string) (*model.Exporter, error)
	ListExporters() []*model.Exporter
	UpdateExporter(x *model.Exporter) error
	DeleteExporter(id string) error
	CreateCollector(x *model.Collector) error
	GetCollector(id string) (*model.Collector, error)
	GetCollectorByName(v string) (*model.Collector, error)
	ListCollectors() []*model.Collector
	UpdateCollector(x *model.Collector) error
	DeleteCollector(id string) error
}

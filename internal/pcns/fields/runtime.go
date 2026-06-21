// Package fields translates raw PCNS fields into Prometheus metric observations.
package fields

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

const (
	metricNamespace = "pcns"
	sourceIPLabel   = "source_ip"
)

// RawValues contains raw field values for one PCNS source.
type RawValues map[string][]string

// Source emits one logical Prometheus metric family from raw PCNS fields.
type Source interface {
	Describe(ch chan<- *prometheus.Desc)
	Collect(sourceIP string, values RawValues, ch chan<- prometheus.Metric) error
}

// Field emits one metric family keyed by a single PCNS field code.
type Field interface {
	Source
	Code() string
}

// Encoding identifies how a raw PCNS field value is converted to float64.
type Encoding string

const (
	EncodingFloat     Encoding = "float"
	EncodingInt       Encoding = "int"
	EncodingHex       Encoding = "hex"
	EncodingDateEpoch Encoding = "date_epoch"
)

// ScalarDefinition describes a generated scalar field.
type ScalarDefinition struct {
	Code       string
	MetricName string
	Help       string
	ValueType  prometheus.ValueType
	Encoding   Encoding
	Scale      float64
	LabelNames []string
}

// ScalarField converts one raw field to one numeric metric observation.
type ScalarField struct {
	def  ScalarDefinition
	desc *prometheus.Desc
}

// NewScalarField creates a scalar field from def.
func NewScalarField(def ScalarDefinition) *ScalarField {
	if def.Scale == 0 {
		def.Scale = 1
	}
	return &ScalarField{
		def:  def,
		desc: prometheus.NewDesc(metricName(def.MetricName), def.Help, variableLabels(def.LabelNames), nil),
	}
}

// Code returns the PCNS field code.
func (f *ScalarField) Code() string {
	return f.def.Code
}

// Describe sends the field's Prometheus descriptor.
func (f *ScalarField) Describe(ch chan<- *prometheus.Desc) {
	ch <- f.desc
}

// Collect parses and emits the current raw field value.
func (f *ScalarField) Collect(sourceIP string, values RawValues, ch chan<- prometheus.Metric) error {
	raw, ok := latestValue(values[f.def.Code])
	if !ok {
		return nil
	}

	value, err := parseValue(raw, f.def.Encoding)
	if err != nil {
		return fmt.Errorf("field %s: %w", f.def.Code, err)
	}
	value *= f.def.Scale

	ch <- prometheus.MustNewConstMetric(f.desc, f.def.ValueType, value, sourceIP)
	return nil
}

// CustomDefinition describes a generated field with hand-written conversion.
type CustomDefinition struct {
	Code         string
	MetricName   string
	Help         string
	ValueType    prometheus.ValueType
	LabelNames   []string
	Dependencies []string
}

type customField struct {
	def  CustomDefinition
	desc *prometheus.Desc
}

func newCustomField(def CustomDefinition) customField {
	return customField{
		def:  def,
		desc: prometheus.NewDesc(metricName(def.MetricName), def.Help, variableLabels(def.LabelNames), nil),
	}
}

func (f customField) code() string {
	return f.def.Code
}

func (f customField) describe(ch chan<- *prometheus.Desc) {
	ch <- f.desc
}

func (f customField) emit(ch chan<- prometheus.Metric, sourceIP string, observation ValueObservation) {
	labelValues := append([]string{}, observation.LabelValues...)
	labelValues = append(labelValues, sourceIP)
	ch <- prometheus.MustNewConstMetric(f.desc, f.def.ValueType, observation.Value, labelValues...)
}

// ValueObservation is one sample emitted by a custom field.
type ValueObservation struct {
	Value       float64
	LabelValues []string
}

// InfoLabel maps a raw PCNS string field into an info metric label.
type InfoLabel struct {
	Name  string
	Field string
}

// InfoDefinition describes a generated info metric.
type InfoDefinition struct {
	MetricName string
	Help       string
	Labels     []InfoLabel
}

// InfoMetric aggregates string fields into one Prometheus _info-style metric.
type InfoMetric struct {
	def        InfoDefinition
	desc       *prometheus.Desc
	labelNames []string
}

// NewInfoMetric creates an info metric from def.
func NewInfoMetric(def InfoDefinition) *InfoMetric {
	labelNames := make([]string, 0, len(def.Labels))
	for _, label := range def.Labels {
		labelNames = append(labelNames, label.Name)
	}
	return &InfoMetric{
		def:        def,
		desc:       prometheus.NewDesc(metricName(def.MetricName), def.Help, variableLabels(labelNames), nil),
		labelNames: labelNames,
	}
}

// Describe sends the info metric descriptor.
func (m *InfoMetric) Describe(ch chan<- *prometheus.Desc) {
	ch <- m.desc
}

// Collect emits the info metric when at least one configured field is present.
func (m *InfoMetric) Collect(sourceIP string, values RawValues, ch chan<- prometheus.Metric) error {
	labelValues := make([]string, 0, len(m.def.Labels)+1)
	present := false
	for _, label := range m.def.Labels {
		value, ok := latestValue(values[label.Field])
		if ok {
			present = true
		}
		labelValues = append(labelValues, strings.TrimSpace(value))
	}
	if !present {
		return nil
	}

	labelValues = append(labelValues, sourceIP)
	ch <- prometheus.MustNewConstMetric(m.desc, prometheus.GaugeValue, 1, labelValues...)
	return nil
}

func variableLabels(labelNames []string) []string {
	labels := append([]string{}, labelNames...)
	labels = append(labels, sourceIPLabel)
	return labels
}

func metricName(name string) string {
	namespacePrefix := metricNamespace + "_"
	if strings.HasPrefix(name, namespacePrefix) {
		return name
	}
	return prometheus.BuildFQName(metricNamespace, "", name)
}

func latestValue(values []string) (string, bool) {
	if len(values) == 0 {
		return "", false
	}
	for i := len(values) - 1; i >= 0; i-- {
		value := strings.TrimSpace(values[i])
		if value != "" {
			return value, true
		}
	}
	return "", false
}

func parseValue(raw string, encoding Encoding) (float64, error) {
	switch encoding {
	case EncodingFloat:
		return strconv.ParseFloat(raw, 64)
	case EncodingInt:
		value, err := strconv.ParseInt(raw, 10, 64)
		return float64(value), err
	case EncodingHex:
		value, err := strconv.ParseUint(raw, 16, 64)
		return float64(value), err
	case EncodingDateEpoch:
		value, err := time.ParseInLocation("01/02/2006", raw, time.UTC)
		if err != nil {
			return 0, err
		}
		return float64(value.Unix()), nil
	default:
		return 0, fmt.Errorf("unsupported encoding %q", encoding)
	}
}

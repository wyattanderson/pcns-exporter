package fields

import (
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScalarFieldCollectsFloat(t *testing.T) {
	field := NewInputLineVoltsField()
	ch := make(chan prometheus.Metric, 1)

	require.NoError(t, field.Collect("192.0.2.10", RawValues{"4C": {"120.45"}}, ch))

	metric := readMetric(t, <-ch)
	require.InDelta(t, 120.45, metric.GetGauge().GetValue(), 0.001)
	assert.Equal(t, map[string]string{"source_ip": "192.0.2.10"}, metricLabels(metric))
}

func TestScalarFieldCollectsDateEpoch(t *testing.T) {
	field := NewUpsManufactureDateSecondsField()
	ch := make(chan prometheus.Metric, 1)

	require.NoError(t, field.Collect("192.0.2.10", RawValues{"6D": {"07/02/2011"}}, ch))

	metric := readMetric(t, <-ch)
	want := time.Date(2011, 7, 2, 0, 0, 0, 0, time.UTC).Unix()
	assert.Equal(t, float64(want), metric.GetGauge().GetValue())
}

func TestOutputStateCollectsBitStates(t *testing.T) {
	field := NewOutputStateField()
	ch := make(chan prometheus.Metric, len(outputStateBits))

	require.NoError(t, field.Collect("192.0.2.10", RawValues{
		"51": {"10"},
	}, ch))

	got := make(map[string]float64)
	for range outputStateBits {
		metric := readMetric(t, <-ch)
		labels := metricLabels(metric)
		assert.Equal(t, "192.0.2.10", labels["source_ip"])
		got[labels["state"]] = metric.GetGauge().GetValue()
	}

	assert.Equal(t, 0.0, got["runtime_calibration"])
	assert.Equal(t, 0.0, got["online"])
	assert.Equal(t, 1.0, got["on_battery"])
}

func TestTransferCauseCollectsLabeledCause(t *testing.T) {
	field := NewTransferCauseField()
	ch := make(chan prometheus.Metric, len(transferCauses))

	require.NoError(t, field.Collect("192.0.2.10", RawValues{
		"47": {"T"},
	}, ch))

	got := make(map[string]float64)
	for range transferCauses {
		metric := readMetric(t, <-ch)
		labels := metricLabels(metric)
		assert.Equal(t, "192.0.2.10", labels["source_ip"])
		got[labels["cause"]] = metric.GetGauge().GetValue()
	}

	assert.Equal(t, 1.0, got["spike"])
	assert.Equal(t, 0.0, got["no_transfer"])
}

func TestInfoMetricCollectsTrimmedStringLabels(t *testing.T) {
	metricSource := NewUpsInfoMetric()
	ch := make(chan prometheus.Metric, 1)

	require.NoError(t, metricSource.Collect("192.0.2.10", RawValues{
		"01":      {"Smart-UPS 1500   "},
		"6E":      {"AS1127223127  "},
		"62":      {"UPS 06.5 (ID18) "},
		"63":      {"XCESSUPS"},
		"UPS_SKU": {"SMT1500"},
		"NMC_SKU": {"AP9641"},
		"NMC_FW":  {"su v2.5.5.1"},
		"6D":      {"07/02/2011"},
		"78":      {"09/15/2025"},
	}, ch))

	metric := readMetric(t, <-ch)
	assert.Equal(t, 1.0, metric.GetGauge().GetValue())
	assert.Equal(t, map[string]string{
		"model":                         "Smart-UPS 1500",
		"serial_number":                 "AS1127223127",
		"firmware_revision":             "UPS 06.5 (ID18)",
		"ups_id":                        "XCESSUPS",
		"ups_sku":                       "SMT1500",
		"nmc_sku":                       "AP9641",
		"nmc_firmware":                  "su v2.5.5.1",
		"manufacture_date":              "07/02/2011",
		"last_battery_replacement_date": "09/15/2025",
		"source_ip":                     "192.0.2.10",
	}, metricLabels(metric))
}

func readMetric(t *testing.T, metric prometheus.Metric) *dto.Metric {
	t.Helper()

	var dtoMetric dto.Metric
	require.NoError(t, metric.Write(&dtoMetric))
	return &dtoMetric
}

func metricLabels(metric *dto.Metric) map[string]string {
	labels := make(map[string]string, len(metric.GetLabel()))
	for _, label := range metric.GetLabel() {
		labels[label.GetName()] = label.GetValue()
	}
	return labels
}

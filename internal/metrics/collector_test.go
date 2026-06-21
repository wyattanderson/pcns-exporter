package metrics

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pcns-exporter/internal/pcns"
)

func TestCollectorEmitsGeneratedFieldMetricsFromStore(t *testing.T) {
	store := pcns.NewStore(time.Minute)
	store.PutPacket("192.0.2.10", pcns.Packet{Fields: map[string][]string{
		"4C": {"120.45"},
		"6A": {"0034"},
		"51": {"08"},
		"01": {"Smart-UPS 1500"},
		"6E": {"AS1127223127"},
		"62": {"UPS 06.5 (ID18)"},
	}})

	collector := NewCollector(store, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ch := make(chan prometheus.Metric, 16)
	collector.Collect(ch)

	got := make(map[string]float64)
	var infoLabels map[string]string
	for len(ch) > 0 {
		metric := readMetric(t, <-ch)
		labels := metricLabels(metric)
		switch {
		case labels["state"] != "":
			got["output_state:"+labels["state"]] = metric.GetGauge().GetValue()
		case labels["model"] != "":
			infoLabels = labels
		default:
			got[labels["source_ip"]] = metric.GetGauge().GetValue()
		}
	}

	assert.Equal(t, 1.0, got["output_state:online"])
	require.NotNil(t, infoLabels)
	assert.Equal(t, "AS1127223127", infoLabels["serial_number"])
}

func TestCollectorMetricNamesUsePCNSPrefix(t *testing.T) {
	store := pcns.NewStore(time.Minute)
	store.PutPacket("192.0.2.10", pcns.Packet{Fields: map[string][]string{
		"4C": {"120.45"},
	}})

	registry := prometheus.NewRegistry()
	registry.MustRegister(NewCollector(store, slog.New(slog.NewTextHandler(io.Discard, nil))))

	families, err := registry.Gather()
	require.NoError(t, err)

	var names []string
	for _, family := range families {
		names = append(names, family.GetName())
	}
	assert.Contains(t, names, "pcns_input_line_volts")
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

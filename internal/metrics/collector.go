package metrics

import (
	"log/slog"
	"sort"

	"github.com/prometheus/client_golang/prometheus"

	"pcns-exporter/internal/pcns"
	"pcns-exporter/internal/pcns/fields"
)

// Collector translates the raw PCNS store snapshot into Prometheus metrics.
type Collector struct {
	store   *pcns.Store
	sources []fields.Source
	logger  *slog.Logger
}

// NewCollector creates a Prometheus collector over store.
func NewCollector(store *pcns.Store, logger *slog.Logger) *Collector {
	if logger == nil {
		logger = slog.Default()
	}
	return &Collector{
		store:   store,
		sources: fields.NewSources(),
		logger:  logger,
	}
}

// Describe implements prometheus.Collector.
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	for _, source := range c.sources {
		source.Describe(ch)
	}
}

// Collect implements prometheus.Collector.
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	snapshot := c.store.Snapshot()

	sourceIPs := make([]string, 0, len(snapshot))
	for sourceIP := range snapshot {
		sourceIPs = append(sourceIPs, sourceIP)
	}
	sort.Strings(sourceIPs)

	for _, sourceIP := range sourceIPs {
		rawValues := rawValues(snapshot[sourceIP])
		for _, source := range c.sources {
			if err := source.Collect(sourceIP, rawValues, ch); err != nil {
				c.logger.Debug("failed to collect PCNS field metric", "source_ip", sourceIP, "error", err)
			}
		}
	}
}

func rawValues(snapshot map[string]pcns.FieldSnapshot) fields.RawValues {
	values := make(fields.RawValues, len(snapshot))
	for name, field := range snapshot {
		values[name] = field.Values
	}
	return values
}

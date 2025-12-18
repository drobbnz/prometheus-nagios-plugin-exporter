package nagios

import (
	"strconv"

	"github.com/prometheus/client_golang/prometheus"

	"fmt"

	"github.com/UiP9AV6Y/prometheus-nagios-plugin-exporter/config"
	monitoring "github.com/UiP9AV6Y/prometheus-nagios-plugin-exporter/nagios"
)

type PluginMetrics struct {
	probeExitGauge     prometheus.Gauge
	probeSuccessGauge  prometheus.Gauge
	probeDurationGauge prometheus.Gauge
	probeResponseGauge *prometheus.GaugeVec
}

func NewPluginMetrics(module *config.Module, namespace string) *PluginMetrics {
	probeExitGauge := prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: namespace,
		Name:      "probe_exit_code",
		Help:      "Probe command exit code",
	})
	probeSuccessGauge := prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: namespace,
		Name:      "probe_success",
		Help:      "Displays whether or not the probe was a success",
	})
	probeDurationGauge := prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: namespace,
		Name:      "probe_duration_seconds",
		Help:      "Returns how long the probe took to complete in seconds",
	})
	probeResponseGauge := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: namespace,
		Name:      "probe_response",
		Help:      "Returns the probe performance data",
	}, []string{
		"uom",
		"label",
		"warn",
		"crit",
		"min",
		"max",
	},
	)
	result := &PluginMetrics{
		probeExitGauge:     probeExitGauge,
		probeSuccessGauge:  probeSuccessGauge,
		probeDurationGauge: probeDurationGauge,
		probeResponseGauge: probeResponseGauge,
	}

	return result
}

func (m *PluginMetrics) Register(registry *prometheus.Registry) error {
	if err := registry.Register(m.probeExitGauge); err != nil {
		return err
	}

	if err := registry.Register(m.probeSuccessGauge); err != nil {
		return err
	}

	if err := registry.Register(m.probeDurationGauge); err != nil {
		return err
	}

	if err := registry.Register(m.probeResponseGauge); err != nil {
		return err
	}

	return nil
}

func (m *PluginMetrics) Report(output *monitoring.PluginResult, err error, duration float64) {
	m.probeDurationGauge.Set(duration)

	responseStr := output.PerfData[0].Value()
	uom := responseStr[len(responseStr)-1]
	responseVal, err := strconv.ParseFloat(responseStr[:len(responseStr)-1], 64)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	m.probeResponseGauge.With(prometheus.Labels{
		"uom":   string(uom),
		"label": output.PerfData[0].QuotedLabel(),
		"warn":  output.PerfData[0].Warning(),
		"crit":  output.PerfData[0].Critical(),
		"min":   strconv.FormatFloat(output.PerfData[0].Min(), 'f', -1, 64),
		"max":   strconv.FormatFloat(output.PerfData[0].Max(), 'f', -1, 64),
	}).Set(responseVal)

	if err == nil {
		m.probeExitGauge.Set(float64(output.Status))
		m.probeSuccessGauge.Set(1)
	}
}

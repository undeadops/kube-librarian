package metrics

import (
        "github.com/prometheus/client_golang/prometheus"
        "github.com/prometheus/client_golang/prometheus/promauto"
)

type HelmReleaseMetrics struct {
	opsProcessed prometheus.Counter
}

func NewHelmReleaseMetrics(reg prometheus.Registerer) *HelmReleaseMetrics {
	m := &HelmReleaseMetrics{
		opsProcessed: promauto.With(reg).NewCounter(prometheus.CounterOpts{
			Name: "myapp_processed_ops_total",
			Help: "The total number of processed events",
		}),
	}
	return m
}


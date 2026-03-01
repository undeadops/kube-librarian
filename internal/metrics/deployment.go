package metrics

import (
	"time"

        "github.com/prometheus/client_golang/prometheus"
        "github.com/prometheus/client_golang/prometheus/promauto"
)

type DeploymentMetrics struct {
	opsProcessed prometheus.Counter
}

func NewDeploymentMetrics(reg prometheus.Registerer) *DeploymentMetrics {
	d := &DeploymentMetrics{
		opsProcessed: promauto.With(reg).NewCounter(prometheus.CounterOpts{
			Name: "myapp_processed_ops_total",
			Help: "The total number of processed events",
		}),
	}
	return d
}

func WatchDeployments(dm *DeploymentMetrics) {
	go func() {
		for {
			dm.opsProcessed.Inc()
			time.Sleep(2 * time.Second)
		}
	}()
}

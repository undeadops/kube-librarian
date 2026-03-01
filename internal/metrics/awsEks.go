package metrics

import (
        "github.com/prometheus/client_golang/prometheus"
        "github.com/prometheus/client_golang/prometheus/promauto"
)

type AwsEksMetrics struct {
	EksSupportedVersion *prometheus.GaugeVec
	EksDefaultVersion *prometheus.GaugeVec
	EksVersionEol *prometheus.GaugeVec
	EksClusterInfo *prometheus.GaugeVec
	EksAddonInfo *prometheus.GaugeVec
	EksUpgradeInsight *prometheus.GaugeVec
}

/* Prometheus Queries for these metrics
eks_cluster_info{cluster=$cluster} // Current Cluster version

eks_default_cluster_version{} // Latest default cluster version

// is my cluster behind default, if value is > 0, cluster is behind
count(eks_cluster_info{cluster=$cluster}) unless eks_default_cluster_version

// Number of days till cluster is end of standard support
(
  (eks_version_end_of_support_timestamp
    *on(version) group_left(cluster)
    eks_cluster_info{cluster=$cluster}
  )
  - time()
) / 86400
*/

func NewAwsEksMetrics(reg prometheus.Registerer) *AwsEksMetrics {
	e := &AwsEksMetrics{
		EksSupportedVersion: promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
			Name: "eks_supported_version",
			Help: "AWS EKS supported kubernetes versions",
		},
		[]string{"version"},
		),
		EksDefaultVersion: promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
			Name: "eks_default_cluster_version",
			Help: "AWS EKS default kubernetes version",
		},
		[]string{"version"},
		),
		EksVersionEol: promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
			Name: "eks_version_end_of_support_timestamp",
			Help: "AWS EKS kubernetes version end-of-standard support timestamp",
		},
		[]string{"version"},
		),
		EksClusterInfo: promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
			Name: "eks_cluster_info",
			Help: "AWS EKS cluster version info",
		},
		[]string{"cluster","version"},
		),
		EksAddonInfo: promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
			Name: "eks_addon_info",
			Help: "AWS EKS addon info",
		},
		[]string{"addon", "version", "status"},
		),
		EksUpgradeInsight: promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
			Name: "eks_upgrade_insight",
			Help: "AWS EKS upgrade insights",
		},
		[]string{"cluster", "category", "status"},
		),
	}
	return e 
}

// examples for testing

package testdata

import (
	"example.com/promauto"
	"example.com/prometheus"
)

var (
	descDaemonSetLabelsName = "kube_daemonset_labels"
	descDaemonSetLabelsHelp = "Kubernetes labels converted to Prometheus labels."
)

func main() {

	// counter metric should have _total suffix
	_ = promauto.NewCounterVec(
		prometheus.CounterOpts{ //@ diag(re`counter metrics should have`)
			Name: "test_metric_name",
			Help: "test help text",
		},
		[]string{},
	)

	// no help text
	_ = promauto.NewCounterVec(
		prometheus.CounterOpts{ //@ diag(re`no help text`)
			Name: "test_metric_total",
		},
		[]string{},
	)

	// NewCounterFunc, should have _total suffix
	_ = promauto.NewCounterFunc(prometheus.CounterOpts{ //@ diag(re`counter metrics should have`)
		Name: "foo",
		Help: "bar",
	}, func() float64 {
		return 1
	})

	// good
	f := promauto.With(prometheus.NewRegistry())
	_ = f.NewCounterVec(
		prometheus.CounterOpts{
			Name: "test_metric_total",
			Help: "",
		},
		[]string{},
	)

	// good
	_ = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "test_metric_total",
			Help: "",
		},
		[]string{},
	)

	// good
	desc := prometheus.NewDesc(
		"prometheus_operator_spec_replicas",
		"Number of expected replicas for the object.",
		[]string{
			"namespace",
			"name",
		}, nil,
	)

	ch := make(chan<- prometheus.Metric)
	ch <- prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, 1)

	// good: const labels
	var (
		constLabelVal2 = "value2"
	)
	descConstLabel := prometheus.NewDesc(
		"prometheus_operator_spec_replicas",
		"Number of expected replicas for the object.",
		[]string{
			"namespace",
			"name",
		},
		map[string]string{
			"const-label1": "value1",
			"const-label2": constLabelVal2,
		},
	)
	ch <- prometheus.MustNewConstMetric(descConstLabel, prometheus.GaugeValue, 1)

	// support using BuildFQName to generate fqName here.
	// bad metric, gauge shouldn't have _total
	ch <- prometheus.MustNewConstMetric(prometheus.NewDesc( //@ diag(re`non-counter metrics should not have`)
		prometheus.BuildFQName("foo", "bar", "total"),
		"Number of expected replicas for the object.",
		[]string{
			"namespace",
			"name",
		}, nil), prometheus.GaugeValue, 1)

	// We skip linting these case when metric name is not set.
	promauto.With(nil).NewCounter(prometheus.CounterOpts{})
	promauto.With(nil).NewCounterVec(prometheus.CounterOpts{}, nil)
}

func newDesc(subsystem, name, help string) *prometheus.Desc {
	return prometheus.NewDesc(
		prometheus.BuildFQName("foo", subsystem, name),
		help, nil, nil,
	)
}

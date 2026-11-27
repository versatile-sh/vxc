// Package prometheus is a type-checking stub of client_golang/prometheus for the promlinter fixture.
package prometheus

type ValueType int

const (
	CounterValue ValueType = iota
	GaugeValue
)

type Desc struct{}

type Metric interface{}

type Counter interface{}

type CounterVec struct{}

type Gauge interface{}

type Histogram interface{}

type Registry struct{}

type CounterOpts struct {
	Namespace, Subsystem, Name, Help string
	ConstLabels                      map[string]string
}

type GaugeOpts struct {
	Namespace, Subsystem, Name, Help string
	ConstLabels                      map[string]string
}

type HistogramOpts struct {
	Namespace, Subsystem, Name, Help string
	ConstLabels                      map[string]string
	Buckets                          []float64
}

func NewDesc(fqName, help string, variableLabels []string, constLabels map[string]string) *Desc {
	return &Desc{}
}

func BuildFQName(namespace, subsystem, name string) string { return name }

func MustNewConstMetric(desc *Desc, valueType ValueType, value float64, labelValues ...string) Metric {
	return nil
}

func NewCounterVec(opts CounterOpts, labelNames []string) *CounterVec { return &CounterVec{} }

func NewCounter(opts CounterOpts) Counter { return nil }

func NewGauge(opts GaugeOpts) Gauge { return nil }

func NewHistogram(opts HistogramOpts) Histogram { return nil }

func NewRegistry() *Registry { return &Registry{} }

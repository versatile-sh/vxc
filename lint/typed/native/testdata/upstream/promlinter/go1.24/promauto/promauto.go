// Package promauto is a type-checking stub of client_golang/prometheus/promauto for the promlinter fixture.
package promauto

import "example.com/prometheus"

type Factory struct{}

func With(reg *prometheus.Registry) *Factory { return &Factory{} }

func (f *Factory) NewCounter(opts prometheus.CounterOpts) prometheus.Counter { return nil }

func (f *Factory) NewCounterVec(opts prometheus.CounterOpts, labelNames []string) *prometheus.CounterVec {
	return &prometheus.CounterVec{}
}

func NewCounterVec(opts prometheus.CounterOpts, labelNames []string) *prometheus.CounterVec {
	return &prometheus.CounterVec{}
}

func NewCounterFunc(opts prometheus.CounterOpts, function func() float64) prometheus.Counter {
	return nil
}

func NewGauge(opts prometheus.GaugeOpts) prometheus.Gauge { return nil }

func NewHistogram(opts prometheus.HistogramOpts) prometheus.Histogram { return nil }

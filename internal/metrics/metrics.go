package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type Metrics struct {
	RequestCounter prometheus.Counter
}

func NewMetrics(reg prometheus.Registerer) *Metrics {
	m := &Metrics{promauto.With(reg).NewCounter(
		prometheus.CounterOpts{
			Name: "incoming_requests_total",
			Help: "The total amount of http requests (general)",
		},
	)}
	return m
}

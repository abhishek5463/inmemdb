package service

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type instrumentingMiddleware struct {
	requestCount   *prometheus.CounterVec
	requestLatency *prometheus.HistogramVec
	Service
}

func NewInstrumentingMiddleware(next Service) *instrumentingMiddleware {
	return &instrumentingMiddleware{
		requestCount: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "service_requests_total",
				Help: "Total number of requests by method.",
			},
			[]string{"method", "success"},
		),
		requestLatency: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "service_request_latency_seconds",
				Help:    "Request latency in seconds by method.",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method"},
		),
		Service: next,
	}
}

func (mw *instrumentingMiddleware) Upsert(key string, val interface{}, ttl int64) error {
	start := time.Now()
	err := mw.Service.Upsert(key, val, ttl)
	mw.requestCount.WithLabelValues("Upsert", success(err)).Inc()
	mw.requestLatency.WithLabelValues("Upsert").Observe(time.Since(start).Seconds())
	return err
}

func (mw *instrumentingMiddleware) Get(key string) (interface{}, int64, error) {
	start := time.Now()
	val, ttl, err := mw.Service.Get(key)
	mw.requestCount.WithLabelValues("Get", success(err)).Inc()
	mw.requestLatency.WithLabelValues("Get").Observe(time.Since(start).Seconds())
	return val, ttl, err
}

func (mw *instrumentingMiddleware) Delete(key string) error {
	start := time.Now()
	err := mw.Service.Delete(key)
	mw.requestCount.WithLabelValues("Delete", success(err)).Inc()
	mw.requestLatency.WithLabelValues("Delete").Observe(time.Since(start).Seconds())
	return err
}

func success(err error) string {
	if err != nil {
		return "false"
	}
	return "true"
}

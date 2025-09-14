package service

import (
	"log"
	"time"
)

type loggingMW struct {
	Service
}

// NewLoggingMiddleware adds logging middleware to the service
func NewLoggingMiddleware(next Service) *loggingMW {
	return &loggingMW{
		Service: next,
	}
}

func (mw *loggingMW) Upsert(key string, val interface{}, ttl int64) error {
	startTime := time.Now()
	err := mw.Service.Upsert(key, val, ttl)
	log.Printf("Upsert key=%s ttl=%d took %v error=%v", key, ttl, time.Since(startTime), err)
	return err
}

func (mw *loggingMW) Get(key string) (interface{}, int64, error) {
	startTime := time.Now()
	val, ttl, err := mw.Service.Get(key)
	log.Printf("Get key=%s took %v error=%v", key, time.Since(startTime), err)
	return val, ttl, err
}

func (mw *loggingMW) Delete(key string) error {
	startTime := time.Now()
	err := mw.Service.Delete(key)
	log.Printf("Delete key=%s took %v error=%v", key, time.Since(startTime), err)
	return err
}

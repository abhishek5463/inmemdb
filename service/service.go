package service

import (
	"time"

	"github.com/abhishek5463/inmemdb/models"
	"github.com/abhishek5463/inmemdb/repo"
)

type Service interface {
	Upsert(key string, val interface{}, ttl int64) error
	Get(key string) (interface{}, int64, error)
	Delete(key string) error
}

type service struct {
	repo repo.Repo
}

func NewService(r repo.Repo) *service {
	return &service{
		repo: r,
	}
}

func (s *service) Upsert(key string, val interface{}, ttl int64) error {
	record := models.Record{
		Ts:  time.Now().Unix(),
		Val: val,
		TTL: ttl,
	}
	return s.repo.Upsert(key, record)
}

func (s *service) Get(key string) (interface{}, int64, error) {
	record, err := s.repo.Get(key)
	if err != nil {
		return nil, 0, err
	}
	return record.Val, record.TTL, nil
}

func (s *service) Delete(key string) error {
	return s.repo.Delete(key)
}

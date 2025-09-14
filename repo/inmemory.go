package repo

import (
	"errors"
	"sync"
	"time"

	"github.com/abhishek5463/inmemdb/models"
)

/*
	type Record struct {
		Ts  int64
		Val interface{}
		TTL int64
	}
*/
type Repo interface {
	Upsert(key string, record models.Record) error
	Get(key string) (models.Record, error)
	Delete(key string) error
}

type inMemoryDB struct {
	store map[string]models.Record
	mu    sync.Mutex
}

func NewInMemoryDB() *inMemoryDB {
	return &inMemoryDB{
		store: make(map[string]models.Record),
	}
}

func (db *inMemoryDB) Upsert(key string, record models.Record) error {
	if key == "" {
		return errors.New("key cannot be empty")
	}
	if record.TTL < 0 {
		return errors.New("TTL cannot be negative")
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	db.store[key] = record
	return nil
}

func (db *inMemoryDB) Get(key string) (record models.Record, err error) {
	if key == "" {
		return models.Record{}, errors.New("key cannot be empty")
	}

	var exists bool
	db.mu.Lock()
	record, exists = db.store[key]
	db.mu.Unlock()
	if !exists {
		return models.Record{}, errors.New("key does not exist")
	}
	temp := time.Now().Unix()
	if record.TTL > 0 && record.Ts+record.TTL <= temp {
		db.mu.Lock()
		delete(db.store, key)
		db.mu.Unlock()
		return models.Record{}, errors.New("record has expired")
	}
	return record, nil
}

func (db *inMemoryDB) Delete(key string) error {
	if key == "" {
		return errors.New("key cannot be empty")
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	if _, exists := db.store[key]; !exists {
		return errors.New("key does not exist")
	}
	delete(db.store, key)
	return nil
}

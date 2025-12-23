package vectordb

import (
	"fmt"
	"sync"
)

type VectorDB struct {
	records   map[string]*Record
	index     Index
	dimension int // 0は未確定（最初のUpsertで確定）
	mu        sync.RWMutex
}

func New() *VectorDB {
	return NewWithIndex(NewLinearIndex())
}

func NewWithIndex(index Index) *VectorDB {
	if index == nil {
		index = NewLinearIndex()
	}
	return &VectorDB{
		records: make(map[string]*Record),
		index:   index,
	}
}

// レコードを追加または更新する。
func (db *VectorDB) Upsert(records ...Record) error {
	if len(records) == 0 {
		return nil
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	for _, r := range records {
		if err := r.Validate(); err != nil {
			return fmt.Errorf("invalid record: %w", err)
		}

		if db.dimension == 0 {
			db.dimension = len(r.Vector)
		}
		if err := r.ValidateDimension(db.dimension); err != nil {
			return err
		}

		cloned := r.Clone()
		db.records[r.ID] = cloned
		db.index.Add(cloned)
	}

	return nil
}

// 指定IDのレコードを削除する。
func (db *VectorDB) Delete(ids ...string) error {
	if len(ids) == 0 {
		return nil
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, ok := db.records[id]; ok {
			delete(db.records, id)
			db.index.Remove(id)
		}
	}
	return nil
}

// Search はクエリベクトルに対してTop-K件の類似レコードを返す。
func (db *VectorDB) Search(vector []float64, topK int) ([]SearchResult, error) {
	if topK <= 0 {
		return nil, fmt.Errorf("topK must be positive")
	}
	if len(vector) == 0 {
		return nil, ErrEmptyVector
	}

	db.mu.RLock()
	defer db.mu.RUnlock()

	if db.dimension == 0 {
		return nil, nil
	}
	if len(vector) != db.dimension {
		return nil, fmt.Errorf("%w: expected %d, got %d", ErrDimensionMismatch, db.dimension, len(vector))
	}

	return db.index.Search(vector, topK), nil
}

// Get はIDでレコードを取得する。
func (db *VectorDB) Get(id string) (*Record, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	r, ok := db.records[id]
	if !ok {
		return nil, false
	}
	return r.Clone(), true
}

// Size は保存されているレコード数を返す。
func (db *VectorDB) Size() int {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return len(db.records)
}

// Dimension は次元数を返す（未確定なら0）。
func (db *VectorDB) Dimension() int {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return db.dimension
}

// Clear は全レコードを削除する。
func (db *VectorDB) Clear() {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.records = make(map[string]*Record)
	db.dimension = 0
	db.index.Rebuild(db.records)
}

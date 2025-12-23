package vectordb

import (
	"errors"
	"fmt"
)

// エラー定義
var (
	ErrEmptyVector       = errors.New("vector cannot be empty")
	ErrEmptyID           = errors.New("id cannot be empty")
	ErrDimensionMismatch = errors.New("vector dimension mismatch")
	ErrRecordNotFound    = errors.New("record not found")
)

// ベクトルDBに保存される1レコードを表す
type Record struct {
	ID       string         `json:"id"`
	Vector   []float64      `json:"vector"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

// レコードのバリデーション
func (r *Record) Validate() error {
	if r.ID == "" {
		return ErrEmptyID
	}
	if len(r.Vector) == 0 {
		return ErrEmptyVector
	}
	return nil
}

// 指定された次元数とベクトルの次元が一致するか確認する
func (r *Record) ValidateDimension(dimension int) error {
	if err := r.Validate(); err != nil {
		return err
	}
	if dimension > 0 && len(r.Vector) != dimension {
		return fmt.Errorf("%w: expected %d, got %d", ErrDimensionMismatch, dimension, len(r.Vector))
	}
	return nil
}

// レコードのディープコピーを作成
func (r *Record) Clone() *Record {
	clone := &Record{
		ID:     r.ID,
		Vector: make([]float64, len(r.Vector)),
	}
	copy(clone.Vector, r.Vector)

	if r.Metadata != nil {
		clone.Metadata = make(map[string]any, len(r.Metadata))
		for k, v := range r.Metadata {
			clone.Metadata[k] = v
		}
	}
	return clone
}

// 検索結果の1件
type SearchResult struct {
	ID       string         `json:"id"`
	Score    float64        `json:"score"` // 類似度スコア（コサイン類似度: -1〜1）
	Metadata map[string]any `json:"metadata,omitempty"`
}

package vectordb

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

// --- 類似度計算のテスト ---

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name     string
		a, b     []float64
		expected float64
	}{
		{
			name:     "identical vectors",
			a:        []float64{1, 0, 0},
			b:        []float64{1, 0, 0},
			expected: 1.0,
		},
		{
			name:     "orthogonal vectors",
			a:        []float64{1, 0, 0},
			b:        []float64{0, 1, 0},
			expected: 0.0,
		},
		{
			name:     "opposite vectors",
			a:        []float64{1, 0, 0},
			b:        []float64{-1, 0, 0},
			expected: -1.0,
		},
		{
			name:     "similar vectors",
			a:        []float64{1, 2, 3},
			b:        []float64{1, 2, 3},
			expected: 1.0,
		},
		{
			name:     "zero vector",
			a:        []float64{0, 0, 0},
			b:        []float64{1, 2, 3},
			expected: 0.0,
		},
		{
			name:     "different lengths",
			a:        []float64{1, 2},
			b:        []float64{1, 2, 3},
			expected: 0.0,
		},
		{
			name:     "empty vectors",
			a:        []float64{},
			b:        []float64{},
			expected: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CosineSimilarity(tt.a, tt.b)
			if math.Abs(result-tt.expected) > 1e-9 {
				t.Errorf("CosineSimilarity(%v, %v) = %v, want %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		name     string
		input    []float64
		expected []float64
	}{
		{
			name:     "unit vector",
			input:    []float64{1, 0, 0},
			expected: []float64{1, 0, 0},
		},
		{
			name:     "simple vector",
			input:    []float64{3, 4, 0},
			expected: []float64{0.6, 0.8, 0},
		},
		{
			name:     "zero vector",
			input:    []float64{0, 0, 0},
			expected: []float64{0, 0, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Normalize(tt.input)
			for i, v := range result {
				if math.Abs(v-tt.expected[i]) > 1e-9 {
					t.Errorf("Normalize(%v)[%d] = %v, want %v", tt.input, i, v, tt.expected[i])
				}
			}
		})
	}
}

// --- VectorDBのテスト ---

func TestVectorDB_UpsertAndGet(t *testing.T) {
	db := New()

	// 単一レコードの追加
	err := db.Upsert(Record{
		ID:       "doc1",
		Vector:   []float64{1, 0, 0},
		Metadata: map[string]any{"title": "Document 1"},
	})
	if err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}

	// 取得
	record, exists := db.Get("doc1")
	if !exists {
		t.Fatal("Record not found")
	}
	if record.ID != "doc1" {
		t.Errorf("ID = %v, want doc1", record.ID)
	}
	if record.Metadata["title"] != "Document 1" {
		t.Errorf("Metadata[title] = %v, want Document 1", record.Metadata["title"])
	}

	// サイズ確認
	if db.Size() != 1 {
		t.Errorf("Size() = %d, want 1", db.Size())
	}

	// 次元確認
	if db.Dimension() != 3 {
		t.Errorf("Dimension() = %d, want 3", db.Dimension())
	}
}

func TestVectorDB_UpsertUpdate(t *testing.T) {
	db := New()

	// 最初のレコード
	db.Upsert(Record{
		ID:     "doc1",
		Vector: []float64{1, 0, 0},
	})

	// 同じIDで更新
	db.Upsert(Record{
		ID:       "doc1",
		Vector:   []float64{0, 1, 0},
		Metadata: map[string]any{"updated": true},
	})

	record, _ := db.Get("doc1")
	if record.Vector[0] != 0 || record.Vector[1] != 1 {
		t.Errorf("Vector not updated: %v", record.Vector)
	}
	if record.Metadata["updated"] != true {
		t.Error("Metadata not updated")
	}

	// サイズは変わらない
	if db.Size() != 1 {
		t.Errorf("Size() = %d, want 1", db.Size())
	}
}

func TestVectorDB_UpsertValidation(t *testing.T) {
	db := New()

	// 空のID
	err := db.Upsert(Record{ID: "", Vector: []float64{1, 0, 0}})
	if err == nil {
		t.Error("Expected error for empty ID")
	}

	// 空のベクトル
	err = db.Upsert(Record{ID: "doc1", Vector: []float64{}})
	if err == nil {
		t.Error("Expected error for empty vector")
	}

	// 次元不一致
	db.Upsert(Record{ID: "doc1", Vector: []float64{1, 0, 0}})
	err = db.Upsert(Record{ID: "doc2", Vector: []float64{1, 0}})
	if err == nil {
		t.Error("Expected error for dimension mismatch")
	}
}

func TestVectorDB_Delete(t *testing.T) {
	db := New()

	db.Upsert(
		Record{ID: "doc1", Vector: []float64{1, 0, 0}},
		Record{ID: "doc2", Vector: []float64{0, 1, 0}},
		Record{ID: "doc3", Vector: []float64{0, 0, 1}},
	)

	// 削除
	err := db.Delete("doc1", "doc2")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	if db.Size() != 1 {
		t.Errorf("Size() = %d, want 1", db.Size())
	}

	if _, exists := db.Get("doc1"); exists {
		t.Error("doc1 should be deleted")
	}

	if _, exists := db.Get("doc3"); !exists {
		t.Error("doc3 should exist")
	}
}

func TestVectorDB_Search(t *testing.T) {
	db := New()

	// テストデータ
	db.Upsert(
		Record{ID: "doc1", Vector: []float64{1, 0, 0}},
		Record{ID: "doc2", Vector: []float64{0.9, 0.1, 0}},
		Record{ID: "doc3", Vector: []float64{0, 1, 0}},
		Record{ID: "doc4", Vector: []float64{0, 0, 1}},
	)

	// [1, 0, 0]に最も近いものを検索
	results, err := db.Search([]float64{1, 0, 0}, 2)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("Expected 2 results, got %d", len(results))
	}

	// doc1が最も近い（完全一致）
	if results[0].ID != "doc1" {
		t.Errorf("First result should be doc1, got %s", results[0].ID)
	}
	if results[0].Score != 1.0 {
		t.Errorf("First result score should be 1.0, got %f", results[0].Score)
	}

	// doc2が2番目
	if results[1].ID != "doc2" {
		t.Errorf("Second result should be doc2, got %s", results[1].ID)
	}
}

func TestVectorDB_SearchEmpty(t *testing.T) {
	db := New()

	// 空のベクトルで検索
	_, err := db.Search([]float64{}, 10)
	if err == nil {
		t.Error("Expected error for empty query vector")
	}

	// 空のDBで検索
	db2 := New()
	results, err := db2.Search([]float64{1, 0, 0}, 10)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("Expected 0 results, got %d", len(results))
	}
}

// --- 永続化のテスト ---

func TestVectorDB_SaveAndLoad(t *testing.T) {
	// 一時ディレクトリ
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.json")

	// DBを作成してデータ追加
	db1 := New()
	db1.Upsert(
		Record{ID: "doc1", Vector: []float64{1, 2, 3}, Metadata: map[string]any{"title": "Doc 1"}},
		Record{ID: "doc2", Vector: []float64{4, 5, 6}, Metadata: map[string]any{"title": "Doc 2"}},
	)

	// 保存
	if err := db1.Save(path); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// ファイルが存在することを確認
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatal("File was not created")
	}

	// 新しいDBで読み込み
	db2 := New()
	if err := db2.Load(path); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	// データの確認
	if db2.Size() != 2 {
		t.Errorf("Size() = %d, want 2", db2.Size())
	}

	record, exists := db2.Get("doc1")
	if !exists {
		t.Fatal("doc1 not found")
	}
	if record.Metadata["title"] != "Doc 1" {
		t.Errorf("Metadata not preserved: %v", record.Metadata)
	}

	// 検索が機能することを確認
	results, _ := db2.Search([]float64{1, 2, 3}, 1)
	if len(results) != 1 || results[0].ID != "doc1" {
		t.Error("Search failed after Load")
	}
}

func TestVectorDB_Clear(t *testing.T) {
	db := New()
	db.Upsert(
		Record{ID: "doc1", Vector: []float64{1, 0, 0}},
		Record{ID: "doc2", Vector: []float64{0, 1, 0}},
	)

	db.Clear()

	if db.Size() != 0 {
		t.Errorf("Size() = %d, want 0", db.Size())
	}
	if db.Dimension() != 0 {
		t.Errorf("Dimension() = %d, want 0", db.Dimension())
	}
}

// --- ベンチマーク ---

func BenchmarkCosineSimilarity(b *testing.B) {
	// 128次元のベクトル
	a := make([]float64, 128)
	c := make([]float64, 128)
	for i := range a {
		a[i] = float64(i)
		c[i] = float64(i + 1)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CosineSimilarity(a, c)
	}
}

func BenchmarkSearch(b *testing.B) {
	db := New()

	// 1000件のレコードを追加
	for i := 0; i < 1000; i++ {
		vec := make([]float64, 128)
		for j := range vec {
			vec[j] = float64(i*128 + j)
		}
		db.Upsert(Record{
			ID:     string(rune('a'+i%26)) + string(rune('0'+i)),
			Vector: vec,
		})
	}

	query := make([]float64, 128)
	for i := range query {
		query[i] = float64(i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.Search(query, 10)
	}
}

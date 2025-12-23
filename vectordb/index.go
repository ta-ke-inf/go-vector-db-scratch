package vectordb

import (
	"container/heap"
	"sync"
)

// 将来的にHNSW等のANN実装に差し替え可能にするため抽象化
type Index interface {
	Add(record *Record)
	Remove(id string)
	Search(query []float64, topK int) []SearchResult
	Size() int
	Rebuild(records map[string]*Record)
}

// 線形探索によるインデックス実装
type LinearIndex struct {
	records map[string]*Record
	mu      sync.RWMutex
}

func NewLinearIndex() *LinearIndex {
	return &LinearIndex{
		records: make(map[string]*Record),
	}
}

func (idx *LinearIndex) Add(record *Record) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	idx.records[record.ID] = record
}

func (idx *LinearIndex) Remove(id string) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	delete(idx.records, id)
}

// Search はクエリベクトルに対してTop-K件の類似レコードを返す
// 線形探索で全レコードとの類似度を計算し、ヒープでTop-Kを取得
func (idx *LinearIndex) Search(query []float64, topK int) []SearchResult {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	if topK <= 0 || len(idx.records) == 0 {
		return nil
	}

	// Top-K（スコアの高い順にK件）を「走査しながら」維持するためにMin-Heapを使う。
	// - ヒープの先頭はTop-K集合の中で最小スコア（= 足切りライン）になる
	// - 新しい候補が足切りラインより大きい時だけ入れ替えればよい
	//   -> 判定はO(1)、入れ替えはO(log K)で、全体はO(N log K)
	h := &resultHeap{}
	heap.Init(h)

	for _, record := range idx.records {
		// コサイン類似度を計算
		score := CosineSimilarity(query, record.Vector)

		if h.Len() < topK {
			heap.Push(h, searchItem{
				id:       record.ID,
				score:    score,
				metadata: record.Metadata,
			})
		} else if score > (*h)[0].score {
			// 現在の最小スコアより大きい場合のみ置き換え
			heap.Pop(h)
			heap.Push(h, searchItem{
				id:       record.ID,
				score:    score,
				metadata: record.Metadata,
			})
		}
	}

	// ヒープから結果を取り出し（スコア降順にソート）
	results := make([]SearchResult, h.Len())
	for i := len(results) - 1; i >= 0; i-- {
		item := heap.Pop(h).(searchItem)
		results[i] = SearchResult{
			ID:       item.id,
			Score:    item.score,
			Metadata: item.metadata,
		}
	}

	return results
}

// Size はインデックス内のレコード数を返す
func (idx *LinearIndex) Size() int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return len(idx.records)
}

// Rebuild はレコードマップからインデックスを再構築する
func (idx *LinearIndex) Rebuild(records map[string]*Record) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	idx.records = make(map[string]*Record, len(records))
	for id, record := range records {
		idx.records[id] = record
	}
}

// --- Min-Heap実装（Top-K取得用） ---

// searchItem はヒープ内の要素
type searchItem struct {
	id       string
	score    float64
	metadata map[string]any
}

// resultHeap はMin-Heap（最小スコアが先頭）
type resultHeap []searchItem

func (h resultHeap) Len() int           { return len(h) }
func (h resultHeap) Less(i, j int) bool { return h[i].score < h[j].score } // Min-Heap
func (h resultHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *resultHeap) Push(x any) {
	*h = append(*h, x.(searchItem))
}

func (h *resultHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[0 : n-1]
	return item
}

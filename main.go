package main

import (
	"fmt"

	"go-vector-db/vectordb"
)

func main() {
	// VectorDBを作成
	db := vectordb.New()

	// サンプルデータを追加（3次元ベクトル）
	fmt.Println("=== ベクトルDB デモ ===")
	fmt.Println()

	// Upsert: レコードを追加
	fmt.Println("1. レコードを追加 (Upsert)")
	err := db.Upsert(
		vectordb.Record{
			ID:       "apple",
			Vector:   []float64{1.0, 0.0, 0.0},
			Metadata: map[string]any{"category": "fruit", "color": "red"},
		},
		vectordb.Record{
			ID:       "banana",
			Vector:   []float64{0.9, 0.1, 0.0},
			Metadata: map[string]any{"category": "fruit", "color": "yellow"},
		},
		vectordb.Record{
			ID:       "carrot",
			Vector:   []float64{0.0, 1.0, 0.0},
			Metadata: map[string]any{"category": "vegetable", "color": "orange"},
		},
		vectordb.Record{
			ID:       "dog",
			Vector:   []float64{0.0, 0.0, 1.0},
			Metadata: map[string]any{"category": "animal", "type": "mammal"},
		},
	)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("   追加完了: %d件\n", db.Size())
	fmt.Printf("   ベクトル次元: %d\n", db.Dimension())
	fmt.Println()

	// Search: 類似検索（Top-K）
	fmt.Println("2. 類似検索 (Search)")
	query := []float64{0.95, 0.05, 0.0} // appleに近いベクトル
	fmt.Printf("   クエリベクトル: %v\n", query)
	fmt.Println()

	results, err := db.Search(query, 3) // Top-3
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("   検索結果 (Top-3):")
	for i, r := range results {
		fmt.Printf("   %d. ID: %-10s Score: %.4f  Metadata: %v\n",
			i+1, r.ID, r.Score, r.Metadata)
	}
	fmt.Println()

	// Get: 単一レコード取得
	fmt.Println("3. レコード取得 (Get)")
	if record, exists := db.Get("apple"); exists {
		fmt.Printf("   ID: %s\n", record.ID)
		fmt.Printf("   Vector: %v\n", record.Vector)
		fmt.Printf("   Metadata: %v\n", record.Metadata)
	}
	fmt.Println()

	// Delete: レコード削除
	fmt.Println("4. レコード削除 (Delete)")
	fmt.Printf("   削除前: %d件\n", db.Size())
	_ = db.Delete("dog")
	fmt.Printf("   削除後: %d件\n", db.Size())
	fmt.Println()

	// Save: 永続化
	fmt.Println("5. データ保存 (Save)")
	savePath := "data/vectors.json"
	if err := db.Save(savePath); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("   保存完了: %s\n", savePath)
	fmt.Println()

	// Load: 読み込み
	fmt.Println("6. データ読み込み (Load)")
	db2 := vectordb.New()
	if err := db2.Load(savePath); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("   読み込み完了: %d件\n", db2.Size())

	// 読み込んだDBで検索
	results2, _ := db2.Search(query, 1)
	if len(results2) > 0 {
		fmt.Printf("   検索テスト: 最も類似 = %s (score: %.4f)\n",
			results2[0].ID, results2[0].Score)
	}
	fmt.Println()

	fmt.Println("=== デモ完了 ===")
}

package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"go-vector-db/embedding"
	"go-vector-db/vectordb"
)

func main() {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("OPENAI_API_KEY environment variable is not set")
	}

	ctx := context.Background()

	// OpenAI Embedder を初期化（text-embedding-3-small を使用）
	embedder := embedding.NewOpenAIEmbedder(apiKey, "")
	fmt.Printf("Using model: %s\n\n", embedder.Model())

	// サンプルドキュメント（料理メニュー）
	documents := []string{
		"濃厚な豚骨スープと細麺が特徴の博多ラーメン",
		"新鮮なマグロやサーモンを使った握り寿司の盛り合わせ",
		"スパイシーなチキンカレーとモチモチのナンのセット",
		"もちもちの生パスタに濃厚トマトソースを絡めたボロネーゼ",
		"ジューシーな和牛ハンバーグステーキ、デミグラスソース添え",
		"野菜たっぷりのヘルシーなアボカドサラダボウル",
		"サクサク衣の海老天ぷら定食、ご飯と味噌汁付き",
		"本格四川風の痺れる辛さの麻婆豆腐",
	}

	// ドキュメントをベクトル化
	vectors, err := embedder.Embed(ctx, documents)
	if err != nil {
		log.Fatalf("Failed to embed documents: %v", err)
	}

	// VectorDB に保存
	db := vectordb.New()
	for i, vec := range vectors {
		err := db.Upsert(vectordb.Record{
			ID:     fmt.Sprintf("doc-%d", i),
			Vector: vec,
			Metadata: map[string]any{
				"text":  documents[i],
				"index": i,
			},
		})
		if err != nil {
			log.Fatalf("Failed to upsert record: %v", err)
		}
	}
	fmt.Printf("VectorDB に %d 件保存しました\n\n", db.Size())

	// クエリで類似検索
	queries := []string{
		"あっさりした和食が食べたい",
		"ガッツリ肉料理が食べたい",
		"辛いものが食べたい気分",
		"ダイエット中でもOKなメニュー",
	}

	for _, query := range queries {
		fmt.Printf("=== クエリ: %s ===\n", query)

		// クエリをベクトル化
		queryVec, err := embedder.EmbedOne(ctx, query)
		if err != nil {
			log.Fatalf("Failed to embed query: %v", err)
		}

		// Top-3 検索
		results, err := db.Search(queryVec, 3)
		if err != nil {
			log.Fatalf("Search failed: %v", err)
		}

		// 結果表示
		for rank, r := range results {
			text := r.Metadata["text"].(string)
			fmt.Printf("  %d. [Score: %.4f] %s\n", rank+1, r.Score, text)
		}
		fmt.Println()
	}

	// 永続化（オプション）
	savePath := "data/embeddings.json"
	if err := db.Save(savePath); err != nil {
		log.Printf("Warning: Failed to save DB: %v", err)
	}
}

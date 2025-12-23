package vectordb

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// JSON永続化用のデータ構造
type storageData struct {
	Version   int       `json:"version"`
	Dimension int       `json:"dimension"`
	Records   []*Record `json:"records"`
}

const currentVersion = 1

// データベースをJSONファイルに保存する
func (db *VectorDB) Save(path string) error {
	db.mu.RLock()
	defer db.mu.RUnlock()

	// レコードをスライスに変換
	records := make([]*Record, 0, len(db.records))
	for _, record := range db.records {
		records = append(records, record)
	}

	data := storageData{
		Version:   currentVersion,
		Dimension: db.dimension,
		Records:   records,
	}

	// JSONエンコード
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	// ディレクトリが存在しない場合は作成
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	}

	// ファイルに書き込み
	if err := os.WriteFile(path, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// JSONファイルからデータベースを読み込む
// 既存のデータは全て置き換えられる
func (db *VectorDB) Load(path string) error {
	// ファイル読み込み
	jsonData, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	// JSONデコード
	var data storageData
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return fmt.Errorf("failed to unmarshal data: %w", err)
	}

	// バージョンチェック
	if data.Version > currentVersion {
		return fmt.Errorf("unsupported version: %d (current: %d)", data.Version, currentVersion)
	}

	// データベースを更新
	db.mu.Lock()
	defer db.mu.Unlock()

	db.dimension = data.Dimension
	db.records = make(map[string]*Record, len(data.Records))

	for _, record := range data.Records {
		if record != nil {
			db.records[record.ID] = record
		}
	}

	// インデックスを再構築
	db.index.Rebuild(db.records)

	return nil
}

// データベースの内容をJSON形式の文字列として返す
func (db *VectorDB) Export() (string, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	records := make([]*Record, 0, len(db.records))
	for _, record := range db.records {
		records = append(records, record)
	}

	data := storageData{
		Version:   currentVersion,
		Dimension: db.dimension,
		Records:   records,
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal data: %w", err)
	}

	return string(jsonData), nil
}

// JSON形式の文字列からデータベースを読み込む
func (db *VectorDB) Import(jsonStr string) error {
	var data storageData
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return fmt.Errorf("failed to unmarshal data: %w", err)
	}

	if data.Version > currentVersion {
		return fmt.Errorf("unsupported version: %d (current: %d)", data.Version, currentVersion)
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	db.dimension = data.Dimension
	db.records = make(map[string]*Record, len(data.Records))

	for _, record := range data.Records {
		if record != nil {
			db.records[record.ID] = record
		}
	}

	db.index.Rebuild(db.records)

	return nil
}

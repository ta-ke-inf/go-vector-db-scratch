package vectordb

import "math"

// 2つのベクトル間のコサイン類似度を計算する
// 戻り値は -1 から 1 の範囲（1が最も類似）
// ゼロベクトルの場合は 0 を返す
func CosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}

	dot := dotProduct(a, b)
	normA := magnitude(a)
	normB := magnitude(b)

	// ゼロベクトルの場合
	if normA == 0 || normB == 0 {
		return 0
	}

	return dot / (normA * normB)
}

// 正規化済みベクトル間のコサイン類似度を計算する
func CosineSimilarityNormalized(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	return dotProduct(a, b)
}

// 2つのベクトルのドット積（内積）を計算する
func dotProduct(a, b []float64) float64 {
	var sum float64
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

// ベクトルの大きさ（L2ノルム）を計算する
func magnitude(v []float64) float64 {
	var sum float64
	for _, val := range v {
		sum += val * val
	}
	return math.Sqrt(sum)
}

// ベクトルを正規化（単位ベクトル化）する
func Normalize(v []float64) []float64 {
	result := make([]float64, len(v))
	mag := magnitude(v)

	if mag == 0 {
		return result // ゼロベクトル
	}

	for i, val := range v {
		result[i] = val / mag
	}
	return result
}

// ベクトルをその場で正規化する
func NormalizeInPlace(v []float64) {
	mag := magnitude(v)
	if mag == 0 {
		return
	}
	for i := range v {
		v[i] /= mag
	}
}

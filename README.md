# Go Vector DB (sample)
Sample implementation of a simple vector database written in Go.

- Similarity: Cosine similarity
- Search: Linear scan (brute force)
- Storage format: JSON

## Setup
- Go 1.25+ (this repository targets `go 1.25.4`)

Dependencies are managed with Go Modules.

```bash
go mod download
```

### 1) Local demo (fixed vectors)

`main.go` is a demo that upserts fixed 3-dimensional vectors and runs `Search` / `Get` / `Delete` / `Save` / `Load` end-to-end.

```bash
go run .
```

Running it will save data to `data/vectors.json`.

### 2) Demo using OpenAI Embeddings

`cmd/embedding_demo` vectorizes documents and queries using the OpenAI Embedding API, stores them in the VectorDB, and performs similarity search.

Set your API key via an environment variable.

```bash
export OPENAI_API_KEY=<your_openai_api_key>
```

Run:

```bash
go run ./cmd/embedding_demo
```

On success, it will save to `data/embeddings.json`.

## Example

```go
package main

import (
    "fmt"

    "go-vector-db/vectordb"
)

func main() {
    db := vectordb.New()

    _ = db.Upsert(
        vectordb.Record{ID: "doc1", Vector: []float64{0.1, 0.2, 0.3}, Metadata: map[string]any{"title": "Document 1"}},
        vectordb.Record{ID: "doc2", Vector: []float64{0.1, 0.1, 0.9}},
    )

    results, _ := db.Search([]float64{0.1, 0.2, 0.25}, 10)
    for _, r := range results {
        fmt.Println(r.ID, r.Score)
    }
}
```

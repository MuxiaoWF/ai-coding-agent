package embeddings

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SearchResult represents a semantic search hit.
type SearchResult struct {
	FilePath   string
	ChunkIndex int
	ChunkText  string
	Score      float32
}

// Index manages code embeddings in pgvector.
type Index struct {
	pool *pgxpool.Pool
}

// New creates a new EmbeddingIndex.
func New(pool *pgxpool.Pool) *Index {
	return &Index{pool: pool}
}

// Store saves embeddings for a file's code chunks.
// chunks[i] corresponds to embeddings[i].
func (idx *Index) Store(ctx context.Context, filePath string, chunks []string, embeddings [][]float32) error {
	if len(chunks) != len(embeddings) {
		return fmt.Errorf("chunks and embeddings must have same length")
	}

	// Delete existing embeddings for this file
	_, err := idx.pool.Exec(ctx, "DELETE FROM embeddings WHERE file_path = $1", filePath)
	if err != nil {
		return fmt.Errorf("delete old embeddings: %w", err)
	}

	// Insert new embeddings
	for i, chunk := range chunks {
		vecStr := vectorToString(embeddings[i])
		_, err := idx.pool.Exec(ctx,
			`INSERT INTO embeddings (file_path, chunk_index, chunk_text, embedding)
			 VALUES ($1, $2, $3, $4::vector)`,
			filePath, i, chunk, vecStr,
		)
		if err != nil {
			return fmt.Errorf("insert embedding %d: %w", i, err)
		}
	}

	return nil
}

// Search finds the top-K most similar code chunks to the query embedding.
func (idx *Index) Search(ctx context.Context, queryEmbedding []float32, topK int) ([]SearchResult, error) {
	if topK <= 0 {
		topK = 10
	}

	vecStr := vectorToString(queryEmbedding)
	rows, err := idx.pool.Query(ctx,
		`SELECT file_path, chunk_index, chunk_text,
		        1 - (embedding <=> $1::vector) AS score
		 FROM embeddings
		 ORDER BY embedding <=> $1::vector
		 LIMIT $2`,
		vecStr, topK,
	)
	if err != nil {
		return nil, fmt.Errorf("search query: %w", err)
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var r SearchResult
		if err := rows.Scan(&r.FilePath, &r.ChunkIndex, &r.ChunkText, &r.Score); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}
		results = append(results, r)
	}

	return results, rows.Err()
}

// DeleteByFile removes all embeddings for a file.
func (idx *Index) DeleteByFile(ctx context.Context, filePath string) error {
	_, err := idx.pool.Exec(ctx, "DELETE FROM embeddings WHERE file_path = $1", filePath)
	return err
}

// vectorToString converts a float32 slice to a pgvector-compatible string.
func vectorToString(v []float32) string {
	if len(v) == 0 {
		return "[]"
	}
	s := "["
	for i, f := range v {
		if i > 0 {
			s += ","
		}
		s += fmt.Sprintf("%f", f)
	}
	s += "]"
	return s
}

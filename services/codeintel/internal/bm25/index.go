package bm25

import (
	"math"
	"sort"
	"strings"
	"sync"
	"unicode"
)

// BM25 parameters.
const (
	k1 = 1.5
	b  = 0.75
)

// Document represents an indexed code file/segment.
type Document struct {
	ID       string // unique identifier (e.g., file path)
	Content  string // raw content
	FilePath string
	LineNum  int // starting line number (for snippets)
}

// SearchResult represents a BM25 search hit.
type SearchResult struct {
	FilePath    string
	LineNumber  int
	LineContent string
	Score       float32
}

// Index is a BM25 search index for code.
type Index struct {
	mu        sync.RWMutex
	docs      map[string]Document
	inverted  map[string]map[string]int // token -> docID -> term frequency
	docLen    map[string]int            // docID -> document length (token count)
	avgLen    float64
	totalDocs int
}

// New creates a new empty BM25 index.
func New() *Index {
	return &Index{
		docs:     make(map[string]Document),
		inverted: make(map[string]map[string]int),
		docLen:   make(map[string]int),
	}
}

// tokenize splits text into lowercase tokens, skipping tokens shorter than 2 characters.
func tokenize(text string) []string {
	// Split on whitespace and punctuation
	f := func(c rune) bool {
		return unicode.IsSpace(c) || unicode.IsPunct(c)
	}
	fields := strings.FieldsFunc(text, f)

	tokens := make([]string, 0, len(fields))
	for _, field := range fields {
		t := strings.ToLower(field)
		if len([]rune(t)) >= 2 {
			tokens = append(tokens, t)
		}
	}
	return tokens
}

// Add adds a document to the index.
func (idx *Index) Add(doc Document) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	// If document already exists, remove it first to recalculate
	if _, exists := idx.docs[doc.ID]; exists {
		idx.removeLocked(doc.ID)
	}

	idx.docs[doc.ID] = doc
	tokens := tokenize(doc.Content)
	idx.docLen[doc.ID] = len(tokens)

	// Build term frequencies for this document
	tf := make(map[string]int)
	for _, tok := range tokens {
		tf[tok]++
	}

	// Update inverted index
	for tok, count := range tf {
		if idx.inverted[tok] == nil {
			idx.inverted[tok] = make(map[string]int)
		}
		idx.inverted[tok][doc.ID] = count
	}

	// Recalculate total docs and average length
	idx.totalDocs = len(idx.docs)
	totalLen := 0
	for _, l := range idx.docLen {
		totalLen += l
	}
	if idx.totalDocs > 0 {
		idx.avgLen = float64(totalLen) / float64(idx.totalDocs)
	}
}

// removeLocked removes a document from the index. Caller must hold idx.mu.
func (idx *Index) removeLocked(id string) {
	// Remove from inverted index
	tokens := tokenize(idx.docs[id].Content)
	tf := make(map[string]int)
	for _, tok := range tokens {
		tf[tok]++
	}
	for tok := range tf {
		if idx.inverted[tok] != nil {
			delete(idx.inverted[tok], id)
			if len(idx.inverted[tok]) == 0 {
				delete(idx.inverted, tok)
			}
		}
	}

	delete(idx.docs, id)
	delete(idx.docLen, id)

	// Recalculate
	idx.totalDocs = len(idx.docs)
	totalLen := 0
	for _, l := range idx.docLen {
		totalLen += l
	}
	if idx.totalDocs > 0 {
		idx.avgLen = float64(totalLen) / float64(idx.totalDocs)
	} else {
		idx.avgLen = 0
	}
}

// Remove removes a document from the index.
func (idx *Index) Remove(id string) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	if _, exists := idx.docs[id]; !exists {
		return
	}
	idx.removeLocked(id)
}

// Search searches the index and returns results sorted by BM25 score (descending).
func (idx *Index) Search(query string, limit int) []SearchResult {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	if idx.totalDocs == 0 || query == "" {
		return nil
	}

	queryTokens := tokenize(query)
	if len(queryTokens) == 0 {
		return nil
	}

	// Score each document that contains at least one query token
	scores := make(map[string]float64)
	for _, qt := range queryTokens {
		posting := idx.inverted[qt]
		if posting == nil {
			continue
		}

		// IDF(t) = log((N - n(t) + 0.5) / (n(t) + 0.5) + 1)
		nt := float64(len(posting))
		N := float64(idx.totalDocs)
		idf := math.Log((N-nt+0.5)/(nt+0.5) + 1.0)

		for docID, tf := range posting {
			dl := float64(idx.docLen[docID])
			// score += IDF(t) * (tf * (k1 + 1)) / (tf + k1 * (1 - b + b * dl / avgdl))
			tfFloat := float64(tf)
			denom := tfFloat + k1*(1.0-b+b*dl/idx.avgLen)
			scores[docID] += idf * (tfFloat * (k1 + 1.0)) / denom
		}
	}

	// Collect and sort results
	type scored struct {
		docID string
		score float64
	}
	results := make([]scored, 0, len(scores))
	for docID, score := range scores {
		results = append(results, scored{docID, score})
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	// Apply limit
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	// Build search results
	out := make([]SearchResult, 0, len(results))
	for _, r := range results {
		doc := idx.docs[r.docID]
		out = append(out, SearchResult{
			FilePath:    doc.FilePath,
			LineNumber:  doc.LineNum,
			LineContent: doc.Content,
			Score:       float32(r.score),
		})
	}

	return out
}

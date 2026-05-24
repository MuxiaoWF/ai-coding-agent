package embeddings

import (
	"testing"
)

func TestVectorToString(t *testing.T) {
	tests := []struct {
		name string
		vec  []float32
		want string
	}{
		{
			name: "empty vector",
			vec:  []float32{},
			want: "[]",
		},
		{
			name: "single element",
			vec:  []float32{1.0},
			want: "[1.000000]",
		},
		{
			name: "multiple elements",
			vec:  []float32{0.1, 0.2, 0.3},
			want: "[0.100000,0.200000,0.300000]",
		},
		{
			name: "negative values",
			vec:  []float32{-0.5, 0.0, 0.5},
			want: "[-0.500000,0.000000,0.500000]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := vectorToString(tt.vec)
			if got != tt.want {
				t.Errorf("vectorToString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStoreRequiresMatchingLengths(t *testing.T) {
	idx := &Index{pool: nil} // nil pool is fine for this test
	err := idx.Store(nil, "test.go", []string{"chunk1"}, [][]float32{{1.0}, {2.0}})
	if err == nil {
		t.Error("expected error for mismatched chunks/embeddings lengths")
	}
}

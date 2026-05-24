package chunking

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetLanguageByExtension(t *testing.T) {
	tests := []struct {
		filepath string
		expected string
	}{
		{"/path/to/file.go", "go"},
		{"/path/to/file.php", "php"},
		{"/path/to/component.tsx", "tsx"},
		{"/path/to/script.py", "python"},
		{"/path/to/unknown.xyz", "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.filepath, func(t *testing.T) {
			result := GetLanguageByExtension(tt.filepath)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSimpleChunker(t *testing.T) {
	chunker := NewSimpleChunker(256, 32)

	text := "This is a test text that should be divided into chunks. " +
		"Each chunk should contain a portion of the original text. " +
		"This allows for better processing of large documents. " +
		"The chunking process is essential for working with embeddings. " +
		"Multiple chunks enable semantic search across the entire document."

	metadata := ChunkMetadata{
		FilePath:   "test.txt",
		RepoName:   "test-repo",
		Language:   "text",
		SymbolName: "TestSymbol",
		SymbolType: "document",
	}

	chunks := chunker.ChunkText(text, metadata)

	assert.Greater(t, len(chunks), 0, "Should create at least one chunk")

	for _, chunk := range chunks {
		assert.NotEmpty(t, chunk.Text, "Chunk text should not be empty")
		assert.Equal(t, metadata.FilePath, chunk.Metadata.FilePath)
		assert.Equal(t, metadata.RepoName, chunk.Metadata.RepoName)
	}
}

func TestComputeHash(t *testing.T) {
	content1 := "test content"
	content2 := "test content"
	content3 := "different content"

	hash1 := ComputeHash(content1)
	hash2 := ComputeHash(content2)
	hash3 := ComputeHash(content3)

	assert.Equal(t, hash1, hash2, "Same content should produce same hash")
	assert.NotEqual(t, hash1, hash3, "Different content should produce different hash")
	assert.NotEmpty(t, hash1, "Hash should not be empty")
}

func TestSymbolTypeToHuman(t *testing.T) {
	tests := []struct {
		symType  string
		expected string
	}{
		{"function_declaration", "function"},
		{"class_declaration", "class"},
		{"method_declaration", "method"},
		{"interface_declaration", "interface"},
		{"unknown_type", "unknown_type"},
	}

	for _, tt := range tests {
		t.Run(tt.symType, func(t *testing.T) {
			result := SymbolTypeToHuman(tt.symType)
			assert.Equal(t, tt.expected, result)
		})
	}
}

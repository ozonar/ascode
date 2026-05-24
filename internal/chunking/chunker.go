package chunking

import (
	"fmt"
	"strings"
)

// ChunkMetadata содержит метаинформацию о chunk'е
type ChunkMetadata struct {
	FilePath    string `json:"file_path"`
	RepoName    string `json:"repo_name"`
	Language    string `json:"language"`
	SymbolName  string `json:"symbol_name"`
	SymbolType  string `json:"symbol_type"` // function, class, method, module, etc
	StartLine   int    `json:"start_line"`
	EndLine     int    `json:"end_line"`
	ParentSymbol string `json:"parent_symbol"`
	Content     string `json:"content"`
	Hash        string `json:"hash"` // для дедупликации
}

// Chunk представляет одну часть кода для embeddings
type Chunk struct {
	Metadata ChunkMetadata
	Text     string
}

// Languages поддерживаемые языки программирования
var Languages = map[string]string{
	".go":   "go",
	".php":  "php",
	".ts":   "typescript",
	".tsx":  "tsx",
	".jsx":  "jsx",
	".js":   "javascript",
	".py":   "python",
	".java": "java",
	".rs":   "rust",
	".cs":   "csharp",
}

// GetLanguageByExtension получает язык по расширению файла
func GetLanguageByExtension(filepath string) string {
	for ext, lang := range Languages {
		if strings.HasSuffix(filepath, ext) {
			return lang
		}
	}
	return "unknown"
}

// SymbolTypeToHuman преобразует тип символа в человеческий формат
func SymbolTypeToHuman(symType string) string {
	typeMap := map[string]string{
		"function_declaration": "function",
		"method_declaration":   "method",
		"class_declaration":    "class",
		"interface_declaration": "interface",
		"struct_declaration":   "struct",
		"enum_declaration":     "enum",
		"type_declaration":     "type",
		"package_clause":       "package",
		"import_declaration":   "import",
		"module":               "module",
		"program":              "program",
	}

	if human, exists := typeMap[symType]; exists {
		return human
	}
	return symType
}

// SimpleChunker разбивает текст на chunk'и по размеру (базовая реализация)
type SimpleChunker struct {
	chunkSize    int
	chunkOverlap int
}

// NewSimpleChunker создает новый SimpleChunker
func NewSimpleChunker(chunkSize, chunkOverlap int) *SimpleChunker {
	return &SimpleChunker{
		chunkSize:    chunkSize,
		chunkOverlap: chunkOverlap,
	}
}

// ChunkText разбивает текст на куски
func (sc *SimpleChunker) ChunkText(text string, metadata ChunkMetadata) []Chunk {
	var chunks []Chunk
	runes := []rune(text)
	totalLength := len(runes)

	step := sc.chunkSize - sc.chunkOverlap
	if step <= 0 {
		step = sc.chunkSize
	}

	for i := 0; i < totalLength; i += step {
		end := i + sc.chunkSize
		if end > totalLength {
			end = totalLength
		}

		if end-i < 10 { // минимальный размер chunk'а
			break
		}

		chunkText := string(runes[i:end])
		chunkMeta := metadata
		chunkMeta.Content = chunkText

		chunks = append(chunks, Chunk{
			Metadata: chunkMeta,
			Text:     fmt.Sprintf("%s\n\n%s", metadata.SymbolName, chunkText),
		})
	}

	return chunks
}

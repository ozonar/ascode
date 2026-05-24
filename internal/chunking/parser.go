package chunking

import (
	"crypto/md5"
	"fmt"
	"io"
	"os"

	sitter "github.com/tree-sitter/go-tree-sitter"
	tsgo "github.com/tree-sitter/tree-sitter-go/bindings/go"
	tsjs "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	tsphp "github.com/tree-sitter/tree-sitter-php/bindings/go"
	tspython "github.com/tree-sitter/tree-sitter-python/bindings/go"
)

// Parser парсит код и извлекает символы
type Parser struct {
	language string
}

// NewParser создает новый parser для конкретного языка
func NewParser(language string) (*Parser, error) {
	switch language {
	case "go", "php", "javascript", "python", "typescript", "tsx", "jsx":
		return &Parser{language: language}, nil
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
}

// Symbol представляет символ в коде (функция, класс, метод)
type Symbol struct {
	Name         string
	Type         string // function, class, method, etc
	StartLine    int
	EndLine      int
	StartByte    int
	EndByte      int
	Content      string
	ParentSymbol string
	Children     []*Symbol
}

// ParseCode парсит код и возвращает список символов
func (p *Parser) ParseCode(code string, filepath string) ([]*Symbol, error) {
	lang := p.getLanguage()
	if lang == nil {
		return nil, fmt.Errorf("language not supported: %s", p.language)
	}
	fmt.Fprintf(os.Stderr, "DEBUG: language pointer = %p\n", lang)

	parser := sitter.NewParser()
	defer parser.Close()

	// Защита от паники в tree-sitter (segmentation violation)
	var tree *sitter.Tree
	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("panic during parsing: %v", r)
			}
		}()
		fmt.Fprintf(os.Stderr, "DEBUG: setting language...\n")
		parser.SetLanguage(lang)
		fmt.Fprintf(os.Stderr, "DEBUG: language set, parsing...\n")
		tree = parser.Parse([]byte(code), nil)
		fmt.Fprintf(os.Stderr, "DEBUG: parsing completed, tree=%v\n", tree)
	}()
	if err != nil {
		return nil, fmt.Errorf("parsing failed: %w", err)
	}
	if tree == nil {
		return nil, fmt.Errorf("parsing produced no tree")
	}
	defer tree.Close()

	root := tree.RootNode()
	symbols := p.extractSymbols(root, code, "")

	return symbols, nil
}

// extractSymbols рекурсивно извлекает символы из AST
func (p *Parser) extractSymbols(node *sitter.Node, code string, parent string) []*Symbol {
	var symbols []*Symbol

	// Проверяем, является ли текущий узел символом
	if isSymbolNode(node, p.language) {
		symbol := p.nodeToSymbol(node, code, parent)
		if symbol != nil {
			symbols = append(symbols, symbol)
			parent = symbol.Name
		}
	}

	// Обработаем дочерние узлы
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(uint(i))
		childSymbols := p.extractSymbols(child, code, parent)
		symbols = append(symbols, childSymbols...)
	}

	return symbols
}

// nodeToSymbol конвертирует узел AST в Symbol
func (p *Parser) nodeToSymbol(node *sitter.Node, code string, parent string) *Symbol {
	symbolType := getSymbolType(node.Kind(), p.language)
	if symbolType == "" {
		return nil
	}

	name := p.extractName(node, code)
	if name == "" {
		return nil
	}

	content := code[node.StartByte():node.EndByte()]

	return &Symbol{
		Name:         name,
		Type:         symbolType,
		StartLine:    int(node.StartPosition().Row) + 1,
		EndLine:      int(node.EndPosition().Row) + 1,
		StartByte:    int(node.StartByte()),
		EndByte:      int(node.EndByte()),
		Content:      content,
		ParentSymbol: parent,
	}
}

// extractName извлекает имя символа
func (p *Parser) extractName(node *sitter.Node, code string) string {
	// Для разных типов узлов имя находится в разных дочерних узлах
	switch p.language {
	case "go":
		// func_declaration, type_declaration, const_declaration, var_declaration
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(uint(i))
			if child.Kind() == "identifier" {
				return code[child.StartByte():child.EndByte()]
			}
		}

	case "typescript", "tsx", "jsx", "javascript":
		// function_declaration, class_declaration, export_statement
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(uint(i))
			if child.Kind() == "identifier" {
				return code[child.StartByte():child.EndByte()]
			}
		}

	case "python":
		// function_definition, class_definition
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(uint(i))
			if child.Kind() == "identifier" {
				return code[child.StartByte():child.EndByte()]
			}
		}

	case "java":
		// method_declaration, class_declaration
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(uint(i))
			if child.Kind() == "identifier" {
				return code[child.StartByte():child.EndByte()]
			}
		}

	case "rust":
		// function_item, struct_item, trait_item
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(uint(i))
			if child.Kind() == "identifier" {
				return code[child.StartByte():child.EndByte()]
			}
		}

	case "php":
		// function_declaration, class_declaration, method_declaration
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(uint(i))
			if child.Kind() == "name" || child.Kind() == "identifier" {
				return code[child.StartByte():child.EndByte()]
			}
		}

	case "csharp":
		// method_declaration, class_declaration
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(uint(i))
			if child.Kind() == "identifier" {
				return code[child.StartByte():child.EndByte()]
			}
		}
	}

	return ""
}

// getLanguage возвращает язык tree-sitter для парсера
func (p *Parser) getLanguage() *sitter.Language {
	var lang *sitter.Language
	switch p.language {
	case "go":
		lang = sitter.NewLanguage(tsgo.Language())
		fmt.Fprintf(os.Stderr, "DEBUG getLanguage(go): %p\n", lang)
	case "php":
		lang = sitter.NewLanguage(tsphp.LanguagePHP())
		fmt.Fprintf(os.Stderr, "DEBUG getLanguage(php): %p\n", lang)
	case "python":
		lang = sitter.NewLanguage(tspython.Language())
		fmt.Fprintf(os.Stderr, "DEBUG getLanguage(python): %p\n", lang)
	case "javascript", "jsx":
		lang = sitter.NewLanguage(tsjs.Language())
		fmt.Fprintf(os.Stderr, "DEBUG getLanguage(javascript): %p\n", lang)
	default:
		fmt.Fprintf(os.Stderr, "DEBUG getLanguage: unsupported language %s\n", p.language)
		return nil
	}
	if lang == nil {
		fmt.Fprintf(os.Stderr, "DEBUG getLanguage: language pointer is nil for %s\n", p.language)
	}
	return lang
}

// isSymbolNode определяет, является ли узел символом (функция, класс, метод и т.д.)
func isSymbolNode(node *sitter.Node, language string) bool {
	nodeType := node.Kind()
	switch language {
	case "go":
		// Список типов узлов, которые считаем символами
		symbolTypes := []string{
			"func_declaration",
			"type_declaration",
			"const_declaration",
			"var_declaration",
			"method_declaration",
			"struct_declaration",
			"interface_declaration",
			"function_declaration",
			"class_declaration",
		}
		for _, t := range symbolTypes {
			if nodeType == t {
				return true
			}
		}
		return false
	case "javascript", "typescript", "jsx", "tsx":
		symbolTypes := []string{
			"function_declaration",
			"class_declaration",
			"method_definition",
			"arrow_function",
			"variable_declarator",
		}
		for _, t := range symbolTypes {
			if nodeType == t {
				return true
			}
		}
		return false
	case "python":
		symbolTypes := []string{
			"function_definition",
			"class_definition",
		}
		for _, t := range symbolTypes {
			if nodeType == t {
				return true
			}
		}
		return false
	case "php":
		symbolTypes := []string{
			"function_definition",
			"class_declaration",
			"method_declaration",
		}
		for _, t := range symbolTypes {
			if nodeType == t {
				return true
			}
		}
		return false
	default:
		// Для остальных языков возвращаем true для всех узлов (заглушка)
		return true
	}
}

// getSymbolType определяет тип символа по типу узла и языку
func getSymbolType(nodeType string, language string) string {
	// Маппинг типов узлов на человекочитаемые типы символов
	switch language {
	case "go":
		switch nodeType {
		case "func_declaration", "method_declaration":
			return "function"
		case "type_declaration":
			return "type"
		case "const_declaration":
			return "constant"
		case "var_declaration":
			return "variable"
		case "struct_declaration":
			return "struct"
		case "interface_declaration":
			return "interface"
		default:
			return "symbol"
		}
	case "javascript", "typescript", "jsx", "tsx":
		switch nodeType {
		case "function_declaration", "arrow_function":
			return "function"
		case "class_declaration":
			return "class"
		case "method_definition":
			return "method"
		case "variable_declarator":
			return "variable"
		default:
			return "symbol"
		}
	case "python":
		switch nodeType {
		case "function_definition":
			return "function"
		case "class_definition":
			return "class"
		default:
			return "symbol"
		}
	case "php":
		switch nodeType {
		case "function_definition":
			return "function"
		case "class_declaration":
			return "class"
		case "method_declaration":
			return "method"
		default:
			return "symbol"
		}
	default:
		return "function"
	}
}

// ComputeHash вычисляет хеш контента для дедупликации
func ComputeHash(content string) string {
	h := md5.New()
	io.WriteString(h, content)
	return fmt.Sprintf("%x", h.Sum(nil))
}

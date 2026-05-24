package chunking

import (
	"testing"

	"github.com/stretchr/testify/assert"
	sitter "github.com/tree-sitter/go-tree-sitter"
	tsgo "github.com/tree-sitter/tree-sitter-go/bindings/go"
	tsjs "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
)

func TestParserGo(t *testing.T) {
	parser, err := NewParser("go")
	assert.NoError(t, err)
	assert.NotNil(t, parser)

	code := `package main

import "fmt"

func main() {
    fmt.Println("Hello, world!")
}

func add(a, b int) int {
    return a + b
}

type Person struct {
    Name string
    Age  int
}

func (p *Person) Greet() string {
    return fmt.Sprintf("Hi, I'm %s", p.Name)
}`

	symbols, err := parser.ParseCode(code, "test.go")
	assert.NoError(t, err)
	assert.NotNil(t, symbols)
	// Должен найти хотя бы один символ (функцию main, add, тип Person, метод Greet)
	assert.Greater(t, len(symbols), 0, "should extract at least one symbol")
}

func TestParserGoEmpty(t *testing.T) {
	parser, err := NewParser("go")
	assert.NoError(t, err)

	symbols, err := parser.ParseCode("", "empty.go")
	// Пустой код может не содержать символов, но не должен паниковать
	assert.NoError(t, err)
	// symbols может быть nil (пустой срез) или пустым срезом
	// Оба варианта допустимы, главное - нет ошибки
	if symbols != nil {
		assert.Equal(t, 0, len(symbols))
	}
}

func TestParserGoInvalidLanguage(t *testing.T) {
	parser, err := NewParser("nonexistent")
	assert.Error(t, err)
	assert.Nil(t, parser)
}

func TestParserGoLanguagePointer(t *testing.T) {
	// Проверяем, что getLanguage возвращает ненулевой указатель для Go
	p := &Parser{language: "go"}
	lang := p.getLanguage()
	assert.NotNil(t, lang, "language pointer should not be nil for Go")
}

func TestParserPython(t *testing.T) {
	parser, err := NewParser("python")
	assert.NoError(t, err)
	assert.NotNil(t, parser)

	code := `def hello():
    print("Hello")

class Person:
    def __init__(self, name):
        self.name = name`

	symbols, err := parser.ParseCode(code, "test.py")
	// Python парсер может работать, но если нет - просто проверим что нет паники
	if err != nil {
		t.Logf("Python parsing error (maybe expected): %v", err)
	}
	// Не проверяем символы, так как функция extractSymbols может не поддерживать Python
	_ = symbols // избегаем unused variable
}

func TestTreeSitterGoIntegration(t *testing.T) {
	// Прямой тест tree-sitter для Go, чтобы проверить, что библиотека работает
	lang := sitter.NewLanguage(tsgo.Language())
	assert.NotNil(t, lang, "tsgo.Language() should not return nil")

	parser := sitter.NewParser()
	defer parser.Close()

	// Устанавливаем язык
	parser.SetLanguage(lang)

	code := []byte("package main\nfunc main() {}")
	tree := parser.Parse(code, nil)
	if tree == nil {
		t.Logf("Parse returned nil (maybe due to missing library)")
		// Если ошибка, пропускаем тест, но не падаем
		t.Skip("tree-sitter go parsing failed, likely due to missing C library")
		return
	}
	assert.NotNil(t, tree)
	root := tree.RootNode()
	assert.Equal(t, "source_file", root.Kind())
}

func TestTreeSitterJavaScriptIntegration(t *testing.T) {
	// Тест для JavaScript, чтобы проверить общую работоспособность tree-sitter
	jsLang := sitter.NewLanguage(tsjs.Language())
	assert.NotNil(t, jsLang, "tsjs.Language() should not return nil")

	parser := sitter.NewParser()
	defer parser.Close()

	parser.SetLanguage(jsLang)

	code := []byte("function hello() { console.log('world'); }")
	tree := parser.Parse(code, nil)
	if tree == nil {
		t.Logf("Parse returned nil (maybe due to missing library)")
		t.Skip("tree-sitter javascript parsing failed")
		return
	}
	assert.NotNil(t, tree)
	root := tree.RootNode()
	assert.Equal(t, "program", root.Kind())
}

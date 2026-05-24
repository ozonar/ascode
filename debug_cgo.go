package main

/*
#include <tree_sitter/api.h>
#include <stdio.h>
*/
import "C"
import (
	"fmt"
	"unsafe"
)

func main() {
	fmt.Println("Testing tree-sitter C API...")
	parser := C.ts_parser_new()
	if parser == nil {
		fmt.Println("ts_parser_new returned NULL")
		return
	}
	fmt.Printf("parser pointer: %p\n", unsafe.Pointer(parser))

	lang := C.tree_sitter_go()
	if lang == nil {
		fmt.Println("tree_sitter_go returned NULL")
		return
	}
	fmt.Printf("language pointer: %p\n", unsafe.Pointer(lang))

	C.ts_parser_set_language(parser, lang)
	fmt.Println("language set")

	// Parse simple code
	sourceCode := C.CString("package main\nfunc main() {}")
	defer C.free(unsafe.Pointer(sourceCode))
	tree := C.ts_parser_parse_string(parser, nil, sourceCode, C.uint32_t(len("package main\nfunc main() {}")))
	if tree == nil {
		fmt.Println("parse returned NULL")
	} else {
		fmt.Println("parse succeeded")
		C.ts_tree_delete(tree)
	}
	C.ts_parser_delete(parser)
	fmt.Println("done")
}
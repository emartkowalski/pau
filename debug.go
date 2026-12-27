//go:build ignore

package main

import (
	"fmt"
	"os"

	"pau/src/syntax"

)

func main() {
	nameFile := "test.pau"
	content, err := os.ReadFile(nameFile)
	if err != nil {
		fmt.Printf("read file failed! %v\n", err)
		os.Exit(1)
	}

	lexer := syntax.NewLexer(string(content))
	parser := syntax.NewParser(lexer, nameFile)
	nodes, err := parser.Parse()
	if err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(1)
	}

	for _, node := range nodes {

		if node.Type == syntax.TypeCode {
			fmt.Println("======= debug =======")
			fmt.Print(node.NodeCode.Val)
			fmt.Println("======= EOF =======")

		}
	}

}
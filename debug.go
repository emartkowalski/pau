//go:build ignore

package main

import (
	"fmt"
	"os"

	"pau/src/syntax"

)

func main() {

	debug_parser()
	debug_lexer()

}

func debug_parser() {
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
		
		switch node.Type {
		case syntax.TypeTextLine:
			fmt.Println("======= PARSER DEBUG =======")
			fmt.Print(node.NodeTextLine.Line)
			fmt.Println("======= PARSER EOF =======")

		case syntax.TypeCode:
			fmt.Println("======= PARSER DEBUG =======")
			fmt.Print(node.NodeCode.Val)
			fmt.Println("======= PARSER EOF =======")		

		}
	}
}

func debug_lexer() {
	nameFile := "test.pau"
	content, err := os.ReadFile(nameFile)
	if err != nil {
		fmt.Printf("read file failed! %v\n", err)
		os.Exit(1)
	}

	lexer := syntax.NewLexer(string(content))

	fmt.Println("======= LEXER DEBUG =======")
	for i := 0; i < 10000; i++ {
		
		tok := lexer.NextToken()
		fmt.Printf("%-12s line=%-3d col=%-3d val=%q extra=%q\n",
			tokTypeName(tok.Type), tok.Line, tok.Col, tok.Val, tok.ExtraVal)

		if tok.Type == syntax.TokenEOF {
			break
		}
	}
	fmt.Println("======= LEXER EOF =======")
}

func tokTypeName(t syntax.TokenType) string {
	switch t {
	case syntax.TokenEOF:
		return "TokenEOF"
	case syntax.TokenIllegal:
		return "TokenIllegal"
	case syntax.TokenText:
		return "TokenText"
	case syntax.TokenString:
		return "TokenString"
	case syntax.TokenCode:
		return "TokenCode"
	case syntax.TokenInlineCode:
		return "TokenInlineCode"
	case syntax.TokenInlineLink:
		return "TokenInlineLink"
	case syntax.TokenNewLine:
		return "TokenNewLine"
	case syntax.TokenTag:
		return "TokenTag"
	case syntax.TokenAnd:
		return "TokenAnd"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", int(t))
	}
}
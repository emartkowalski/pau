package syntax

import (
	"path/filepath"
	"testing"
	"strings"
	"os"
)



func TestParseSrcTrue(t *testing.T) {

	inputs, err := filepath.Glob("testdata/*.input")
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range inputs {
		name := strings.TrimSuffix(filepath.Base(tt),".input")
		t.Run(name, func(t *testing.T) {

            rawInput, err := os.ReadFile(tt)
            if err != nil {
                t.Fatal(err)
            }
            input := string(rawInput)

            rawExpect, err := os.ReadFile(strings.TrimSuffix(tt, ".input") + ".expect")
            if err != nil {
                t.Fatal(err)
            }
            expect := normalize(string(rawExpect))

			var sb strings.Builder

			lexer := NewLexer(input)
			parser := NewParser(lexer, "testFile.blblb")

			nodes, err := parser.Parse()
			if err != nil {
				t.Fatalf("unexpected parse error: %v", err)
			}

			if len(nodes) == 0 {
				t.Fatalf("expected 1 node, got 0")
			}

			for _, node := range nodes {
				_, err := sb.WriteString(node.String())
				if err != nil {
					t.Fatalf("%q\n", err)
				}
			}

			got := normalize(sb.String())

			if got != expect {
				t.Fatalf("\n======== %s ========\n======== input ========\n%s\n======== expect ========\n%s\n======== got ========\n%s",
					tt, input, expect, got)
					return
			}
		})
	}
}

func normalize(s string) string {
	s = strings.TrimPrefix(s, "\ufeff")
	s = strings.ReplaceAll(s, "\t", "    ")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return s
}
package syntax

import (
	"testing"
	"strings"
	"os"
)



func TestParseSrcTrue(t *testing.T) {
	table_test := []struct{
		name    string
		input   string
		expect  string
	}{
		{
			name: "test1",
			input:
`Personal Wiki

<h2> вступление
<ul>
<a> "index.html" | HOME
</ul>

hello world
another text

the end of text...

<hr>
<a> "index.html" | HOME
Main Site | 2026
`,
			expect:
`<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <title>package main</title>
    <style>
        body {
            font-family: Arial, sans-serif;
        }

        code:not(pre code) {
            background-color: #c9c9c9; 
            padding: 2px 5px;
            border-radius: 4px;
            font-family: Consolas, monospace;
            font-size: 0.95em;
        }
pre {
    background-color: #c9c9c9;
    color: #000000;
    padding: 20px;
    border-radius: 8px;
    border: 1px solid #cccccc;
    overflow-x: auto;
    font-family: Consolas, "Lucida Console", monospace;
    font-size: 14px;
    font-weight: normal;
    tab-size: 4;
    -moz-tab-size: 4;
}

pre code {
    font-family: inherit;
    font-weight: inherit;
    color: inherit;
    background: none;
    padding: 0;
}
    </style>
</head>
<body leftmargin="250" rightmargin="250" bgcolor="#d3d3d3">

    <h1 align="center">Personal Wiki</h1>
    <hr>

	<h2>вступление</h2>
<ul>
	<li><a href="index.html">HOME</a></li>
</ul>

	<p><b>hello world<br>
    another text<br>
    <br>
    the end of text...<br>
    <br>
    </b></p>
	<hr>
<a href="index.html">HOME</a>
	<p><b>Main Site | 2026<br>
    </b></p>

</body>
</html>`,
	},
		{
			name: "test2",
			input:
`Personal Site

<h2> Navigation
<ul>
<a> "https://en.wikipedia.org/wiki/Internet" | Internet
<a> "https://en.wikipedia.org/wiki/Cactus"   | Cactus
<a> "https://en.wikipedia.org/wiki/Dog"      | Dogs
<a> "https://en.wikipedia.org/wiki/Cat"      | Cats
<a> "https://www.wikipedia.org/"
</ul>

<h2> some text here
the first string
the second string

the end of text...

<hr>
<a> "index.html" | HOME
Personal Site | 2090
`,
			expect:
`<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <title>package main</title>
    <style>
        body {
            font-family: Arial, sans-serif;
        }

        code:not(pre code) {
            background-color: #c9c9c9; 
            padding: 2px 5px;
            border-radius: 4px;
            font-family: Consolas, monospace;
            font-size: 0.95em;
        }
pre {
    background-color: #c9c9c9;
    color: #000000;
    padding: 20px;
    border-radius: 8px;
    border: 1px solid #cccccc;
    overflow-x: auto;
    font-family: Consolas, "Lucida Console", monospace;
    font-size: 14px;
    font-weight: normal;
    tab-size: 4;
    -moz-tab-size: 4;
}

pre code {
    font-family: inherit;
    font-weight: inherit;
    color: inherit;
    background: none;
    padding: 0;
}
    </style>
</head>
<body leftmargin="250" rightmargin="250" bgcolor="#d3d3d3">

    <h1 align="center">Personal Site</h1>
    <hr>

	<h2>Navigation</h2>
<ul>
	<li><a href="https://en.wikipedia.org/wiki/Internet">Internet</a></li>
	<li><a href="https://en.wikipedia.org/wiki/Cactus">Cactus</a></li>
	<li><a href="https://en.wikipedia.org/wiki/Dog">Dogs</a></li>
	<li><a href="https://en.wikipedia.org/wiki/Cat">Cats</a></li>
	<li><a href="https://www.wikipedia.org/">https://www.wikipedia.org/</a></li>
</ul>

	<h2>some text here</h2>
	<p><b>the first string<br>
    the second string<br>
    <br>
    the end of text...<br>
    <br>
    </b></p>
	<hr>
<a href="index.html">HOME</a>
	<p><b>Personal Site | 2090<br>
    </b></p>

</body>
</html>`,
		},
}

	for _, tt := range table_test {
		t.Run(tt.name, func(t *testing.T) {
			var sb strings.Builder

			lexer := NewLexer(tt.input)
			parser := NewParser(lexer, "test.lt")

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

			got := sb.String()

			if got != tt.expect {
				t.Fatalf("\n======== %s ========\n======== input ========\n%s\n======== expect ========\n%s\n======== got ========\n%s",
					tt.name, tt.input, tt.expect, got)
					os.Exit(1)
			}
		})
	}
}

package syntax

import (
	"strings"
	// "fmt"
)

type Lexer struct {
	src  	  string
	pos  	  int // current position in source
	line 	  int // curent line (starts from 1)
	col  	  int // curent column (starts from 1)
	lineStart int
}

func NewLexer(src string) *Lexer {
	src = strings.TrimPrefix(src, "\ufeff")
	src = strings.ReplaceAll(src, "\t", "    ")
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")

	return &Lexer{
		src:       src,
		pos:       0,
		line:      1,
		col:  	   1,
		lineStart: 0,
	}
}

func (l *Lexer) CurrentLine(targetLine int) string {
	line := 1
	start := 0
	
	for i := 0; i < len(l.src); i++ {
		if l.src[i] == '\n' {
			if line == targetLine {
				return strings.TrimRight(l.src[start:i], "\r")
			}
			line++
			start = i + 1
		}
	}
	
	return ""
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	if l.pos >= len(l.src) {
		return Token{Type: TokenEOF, Line: l.line, Col: l.col}
	}

	ch := l.src[l.pos]
	startCol := l.col
	startLine := l.line

    if ch == '"' {
    	l.advance()
    	startPos := l.pos

    	for l.pos < len(l.src) && l.src[l.pos] != '"' && l.src[l.pos] != '\n' {
    		// if l.src[l.pos] == '\\' && l.pos+1 < len(l.src) {
    		// 	l.advance()
    		// }
    		l.advance()
    	}

    	if l.pos >= len(l.src) || l.src[l.pos] != '"' {
    		return Token{Type: TokenIllegal, Val: l.src[startPos-1: l.pos], Line: l.line, Col: startCol}
    	}

    	val := l.src[startPos:l.pos]
    	if l.pos < len(l.src) && l.src[l.pos] == '"' {
    		l.advance()
    	}

    	return Token{Type: TokenString, Val: val, Line: l.line, Col: startCol}
    }

    if ch == '#' {

		startLine := l.line
    	startPos := l.pos
    	// declarationOfRawCode := ""
    	numberOfSharps := "#"

    	l.advance()
    	for l.pos < len(l.src) {
    		if l.src[l.pos] == '#' {
    			numberOfSharps = numberOfSharps + "#"
    			l.advance()
    			continue
    		}
    		if l.src[l.pos] == '"' {
    			l.advance()
    			// declarationOfRawCode = l.src[startPos:l.pos]
    			break
    		}

    		return Token{Type: TokenIllegal, Val: l.src[startPos:l.pos], Line: startLine, Col: startCol}
    	}

    	// skip the fisrt line after #"
    	for l.pos < len(l.src) {
    		if l.src[l.pos] == '\n' {
    			l.advance()
    			break
    		}
			l.advance()
    	}

    	startPosRawCode := l.pos
    	for l.pos < len(l.src) {
			if l.src[l.pos] == '"' && l.pos+1 < len(l.src) && l.src[l.pos+1] == '#' {
				l.advance()

				count := 0
				for l.pos < len(l.src) && l.src[l.pos] == '#' {
					count++
					l.advance()
				}

				posBeforeNewline := l.pos
				if count == len(numberOfSharps) {
					for l.pos < len(l.src) {
						if l.src[l.pos] == '\n' {
							l.advance()
							break
						}
						l.advance()
					}

					return Token{Type: TokenCode, Val: l.src[startPosRawCode:posBeforeNewline-(len(numberOfSharps)+1)], Line: l.line, Col: l.col}
				}
				continue
			}
    		l.advance()
    	}

    	if l.pos >= len(l.src) {
    		return Token{Type: TokenIllegal, Val: l.src[startPos:l.pos], Line: startLine, Col: startCol}
    	}
    }

    if l.pos > 0 && (l.src[l.pos-1] == ' ' || l.src[l.pos-1] == '\n' || l.src[l.pos-1] == '\t') && ch == '\'' {
    	l.advance()
    	startPos := l.pos

    	for l.pos < len(l.src) && l.src[l.pos] != '\n' {
    		if l.src[l.pos] == '\'' && l.pos+1 < len(l.src) && (l.src[l.pos+1] == ' ' || l.src[l.pos+1] == '\t' || l.src[l.pos+1] == '\n') {
				val := strings.TrimSpace(l.src[startPos:l.pos])
				l.advance()
    			if l.pos+1 < len(l.src) && l.src[l.pos+1] == ' ' || l.src[l.pos+1] == '\t' {
    				l.advance()
    			}
    			return Token{Type: TokenInlineCode, Val: val, Line: startLine, Col: startCol}
    		}

    		l.advance()
    	}
    	return Token{Type: TokenIllegal, Val: l.src[startPos-1:l.pos], Line: startLine, Col: startCol}
    }

    switch ch {
    case '\n':
    	line := l.line
 		l.advance()
		return Token{Type: TokenNewLine, Val: "\n", Line: line, Col: startCol} 

	case '<':
		l.advance()
		startPos := l.pos 

		for l.pos < len(l.src) && l.src[l.pos] != '>' && l.src[l.pos] != '\n' {
			l.advance()
		}

		if l.pos >= len(l.src) || l.src[l.pos] != '>' {
			return Token{Type: TokenIllegal, Val: l.src[startPos-1:l.pos], Line: l.line, Col: startCol}
    	}

		if l.pos < len(l.src) && l.src[l.pos] == '>' {
    		l.advance()
    	}

		val := l.src[startPos:l.pos-1]
		return Token{Type: TokenTag, Val: "<" + val + ">", Line: l.line, Col: startCol}

	case '|':
		l.advance()
		return Token{Type: TokenAnd, Val: "|", Line: l.line, Col: startCol}
	}

	// parse literal of textline
	startPos := l.pos
	for l.pos < len(l.src) && l.src[l.pos] != '\n' {

		// stop pasring if see inlineCode
		if (l.src[l.pos] == ' ' || l.src[l.pos] == '\t') && l.src[l.pos+1] == '\'' && l.pos+1 < len(l.src) {
			val := strings.TrimSpace(l.src[startPos:l.pos])
			if val != "" {
				return Token{Type: TokenText, Val: val, Line: startLine, Col: startCol}
			}
		}

		if l.src[l.pos] == '[' {
			val := strings.TrimSpace(l.src[startPos:l.pos])
			if val != "" {
				return Token{Type: TokenText, Val: val, Line: startLine, Col: startCol}
			}

			tokenOfInlineLink, isInlineLink := l.parseInlineLink()
			if isInlineLink {
				return tokenOfInlineLink
			}

		}

		l.advance()
	}

	val := strings.TrimSpace(l.src[startPos:l.pos])
	return Token{Type: TokenText, Val:  val, Line: l.line, Col:  startCol}

	// if found unknown character
	// tok := Token{Type: TokenIllegal, Val: string(ch), Line: l.line, Col: startCol}
	// l.advance()
	// return tok
}
// move the position forward by 1 character ahead and track column/line
// Продвигаем указатель на 1 символ вперед и считаем колонку/строку
func (l *Lexer) advance() {
	if l.pos < len(l.src) {
		if l.src[l.pos] == '\n' {
			l.line++
			l.col = 1
			l.lineStart = l.pos + 1
		} else if l.src[l.pos] == '\t' {
			l.col += 4
		} else {
			l.col++
		}
		l.pos++
	}
}
// skips all whitespace, tabs
// Пропуск всех пробелов, табов
func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.src) {

		ch := l.src[l.pos]
		if ch == ' ' || ch == '\t' || ch == '\r' {
			l.advance()
			continue
		}

		// пропускаем коментарии //
		// if ch == '/' && l.pos+1 < len(l.src) && l.src[l.pos+1] == '/' {
		// 	l.advance()
		// 	l.advance()

		// 	for l.pos < len(l.src) && l.src[l.pos] != '\n' {
		// 		l.advance()
		// 	}
		// 	continue
		// }
		break
	}
}

func (l *Lexer) peek(x int) byte {
	if l.pos + x >= len(l.src) {
		return 0
	}
	return l.src[l.pos+x]
}

// func isAlpha(ch byte) bool {
// 	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
// }

func (l *Lexer) parseInlineLink() (Token, bool) {

	if l.src[l.pos] == '[' {

		i := 1
		for l.peek(i) != ']' {
			if l.peek(i) == '\n' || l.peek(i) == 0 {
				return Token{}, false
			}
			i++
		}
		inlineLinkUrl := l.src[l.pos+1:l.pos+i]
		i++ // skip ']'


		if l.peek(i) != '(' {
			return Token{}, false
		}
		i++ // skip '('

		startInlineLinkText := l.pos+i
		for l.peek(i) != ')' {
			if l.peek(i) == '\n' || l.peek(i) == 0 {
				return Token{}, false
			}
			i++
		}
		endInlineLinkText := l.pos+i
		// inlineLinkText := 
		inlineLinkText := strings.TrimSpace(l.src[startInlineLinkText:endInlineLinkText])
		if inlineLinkText == "" {
			inlineLinkText += inlineLinkUrl
		}
		i++ // skip ')'

		total := i
	    for j := 0; j < total; j++ {
	        l.advance()
	    }

	    return Token{Type: TokenInlineLink, Val: inlineLinkUrl, ExtraVal: inlineLinkText, Line: l.line, Col: 0}, true
	}

	return Token{}, false
}
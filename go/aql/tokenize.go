// generated from spec: libaql.spec.md sha256:08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000

package aql

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// BEHAVIOR tokenize: splits the text of a statement into tokens. The
// tokenizers lexStrict and lexLenient come from the token table through
// re2c (lexer.re); the code here acts by the row that they find.

// token is a Token of the specification. kind is the token number of the
// parser (grammar.go); END is the number 0 and stands for no token.
type token struct {
	kind     int
	text     string // the run; for CMP the operator, with <> as !=
	value    string // the content of a TEXT, the run of a NUMBER
	position int    // position of the first character, counted from 1
}

// rowKind is the kind of each row of the token table that gives a token.
var rowKind = map[int]int{
	rowText1:   tokTEXT,
	rowText2:   tokTEXT,
	rowDate:    tokTEXT,
	rowNumber:  tokNUMBER,
	rowQstar:   tokQSTAR,
	rowWord:    tokWORD,
	rowCompare: tokCMP,
	rowEquals:  tokEQ,
	rowLparen:  tokLPAREN,
	rowRparen:  tokRPAREN,
	rowComma:   tokCOMMA,
	rowSemi:    tokSEMI,
	rowStar:    tokSTAR,
}

// keywords maps each Keyword, in capital letters, to its token number.
var keywords = map[string]int{
	"SELECT": tokSELECT, "DISTINCT": tokDISTINCT, "FROM": tokFROM, "AS": tokAS,
	"JOIN": tokJOIN, "INNER": tokINNER, "LEFT": tokLEFT, "RIGHT": tokRIGHT,
	"FULL": tokFULL, "OUTER": tokOUTER, "ON": tokON, "WHERE": tokWHERE,
	"AND": tokAND, "OR": tokOR, "NOT": tokNOT, "IS": tokIS, "NULL": tokNULL,
	"IN": tokIN, "CONTAINS": tokCONTAINS, "LIKE": tokLIKE, "BETWEEN": tokBETWEEN,
	"MATCH": tokMATCH, "TRUE": tokTRUE, "FALSE": tokFALSE, "GROUP": tokGROUP,
	"BY": tokBY, "HAVING": tokHAVING, "ORDER": tokORDER, "ASC": tokASC,
	"DESC": tokDESC, "LIMIT": tokLIMIT, "OFFSET": tokOFFSET,
	"DESCRIBE": tokDESCRIBE, "INSERT": tokINSERT, "INTO": tokINTO,
	"VALUES": tokVALUES, "UPDATE": tokUPDATE, "SET": tokSET, "DELETE": tokDELETE,
}

// upperAZ writes the letters a to z of s as capital letters. Every other
// character stays as it is.
func upperAZ(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		b.WriteByte(c)
	}
	return b.String()
}

// tokenize splits text into tokens. text is valid UTF-8 and has at most
// MaxStatementLength characters (parse-statement, step 1).
func tokenize(text string, lenient bool, guide Guide) ([]token, *AqlError) {
	lex := lexStrict
	if lenient {
		lex = lexLenient
	}
	var tokens []token
	off := 0
	pos := 1
	// Step 1: repeat steps 2 to 4 until no character is left.
	for {
		// Step 2: the row of this place.
		row, end := lex(text, off)
		if row == rowEnd {
			return tokens, nil
		}
		if row == rowNone {
			r, _ := utf8.DecodeRuneInString(text[off:])
			return nil, syntaxError(text, guide, "S02", vals{
				"<c>": string(r), "<n>": strconv.Itoa(pos),
			})
		}
		run := text[off:end]
		// Step 3: act by the kind of the row.
		switch row {
		case rowSpaces:
			// a. skip
		case rowOpen1, rowOpen2:
			// b. open
			quote := "apostrophe"
			if row == rowOpen2 {
				quote = "double quote"
			}
			return nil, syntaxError(text, guide, "S01", vals{
				"<quote>": quote, "<n>": strconv.Itoa(pos),
			})
		case rowBadDate, rowBadNum:
			// c. bad
			return nil, syntaxError(text, guide, "S13", vals{"<word>": run})
		default:
			// d. one token of the kind of the row
			tokens = append(tokens, newToken(row, run, pos))
			// Step 4: the limit of tokens.
			if len(tokens) > MaxTokens {
				return nil, syntaxError(text, guide, "L02", nil)
			}
		}
		pos += utf8.RuneCountInString(run)
		off = end
	}
}

// newToken makes the token of a run by the rules for tokens.
func newToken(row int, run string, pos int) token {
	t := token{kind: rowKind[row], text: run, position: pos}
	switch row {
	case rowText1, rowText2:
		t.value = textContent(run)
	case rowDate:
		t.value = run
	case rowNumber:
		t.value = run
	case rowWord:
		if k, ok := keywords[upperAZ(run)]; ok {
			t.kind = k
		}
	case rowCompare:
		if run == "<>" {
			t.text = "!="
		}
	}
	return t
}

// textContent is the content of the run of a text: the run without its
// first and last character. The starting character written twice is one
// such character. A backslash followed by n is a line break, by t a tab,
// and by any other character that character.
func textContent(run string) string {
	q := run[0]
	inner := run[1 : len(run)-1]
	var b strings.Builder
	b.Grow(len(inner))
	for i := 0; i < len(inner); {
		c := inner[i]
		switch {
		case c == '\\' && i+1 < len(inner):
			r, w := utf8.DecodeRuneInString(inner[i+1:])
			switch r {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteString(inner[i+1 : i+1+w])
			}
			i += 1 + w
		case c == q && i+1 < len(inner) && inner[i+1] == q:
			b.WriteByte(q)
			i += 2
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

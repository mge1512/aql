// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638

package aql

import (
	"strings"
	"unicode/utf8"
)

// The kinds of the rows of the token table, as the rules of lexer.re
// return them.
const (
	rowNone = iota // no row fits
	rowEnd         // the end of the text
	rowSkip
	rowTEXT
	rowNUMBER
	rowQSTAR
	rowWORD
	rowCMP
	rowEQ
	rowLPAREN
	rowRPAREN
	rowCOMMA
	rowSEMI
	rowSTAR
	rowOpen
	rowBad
)

// The classes of characters of tokenize, as charClass returns them.
const (
	classOther = iota
	classLetter
	classDigit
	classSpace
	classEnd
)

// tokEND is the kind END: the place after the last token. It is the token
// number 0 of the parser.
const tokEND = 0

// token is one token of a statement.
type token struct {
	kind  int    // the token number of the parser
	text  string // the run; for CMP the operator, with <> as !=
	value string // the content of a TEXT, the run of a NUMBER
	pos   uint32 // position of the first character, in characters
	off   int    // byte offset of the first character in the text
}

// rowKinds maps a row kind to the token number of the parser.
var rowKinds = map[int]int{
	rowTEXT:   tokTEXT,
	rowNUMBER: tokNUMBER,
	rowQSTAR:  tokQSTAR,
	rowWORD:   tokWORD,
	rowCMP:    tokCMP,
	rowEQ:     tokEQ,
	rowLPAREN: tokLPAREN,
	rowRPAREN: tokRPAREN,
	rowCOMMA:  tokCOMMA,
	rowSEMI:   tokSEMI,
	rowSTAR:   tokSTAR,
}

// keywords maps a Keyword, in capital letters, to its token number.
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

// upperAZ writes the letters a to z as capital letters. Every other
// character stays as it is.
func upperAZ(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 'a' + 'A'
		}
	}
	return string(b)
}

// tokenize splits the text of a statement into tokens (BEHAVIOR
// tokenize). The text is valid UTF-8 and has at most MaxStatementLength
// characters. The rules of lexer.re decide what a token is.
func tokenize(text string, lenient bool, mc *msgContext) ([]token, *AqlError) {
	var tokens []token
	off := 0
	pos := uint32(1)
	// Step 1: repeat steps 2 to 4 until no character is left.
	for off < len(text) {
		// Step 2: the row of this place.
		var row, end int
		if lenient {
			row, end = lexLenient(text, off)
		} else {
			row, end = lexStrict(text, off)
		}
		if row == rowNone || row == rowEnd || end <= off {
			c, _ := utf8.DecodeRuneInString(text[off:])
			return nil, mc.errS02(string(c), pos)
		}
		run := text[off:end]
		// Step 3: act by the kind of the row.
		switch row {
		case rowSkip:
		case rowOpen:
			return nil, mc.errS01(run[0] == '"', pos)
		case rowBad:
			return nil, mc.errS13(run)
		default:
			tokens = append(tokens, makeToken(row, run, pos, off))
			// Step 4: the limit of tokens.
			if len(tokens) > MaxTokens {
				return nil, mc.errL02()
			}
		}
		pos += uint32(utf8.RuneCountInString(run))
		off = end
	}
	return tokens, nil
}

// makeToken gives a run its values by the rules for tokens.
func makeToken(row int, run string, pos uint32, off int) token {
	t := token{kind: rowKinds[row], text: run, pos: pos, off: off}
	switch row {
	case rowTEXT:
		if run[0] == '\'' || run[0] == '"' {
			t.value = textContent(run)
		} else {
			// A date without quotes: its content is its run.
			t.value = run
		}
	case rowNUMBER:
		t.value = run
	case rowWORD:
		if k, ok := keywords[upperAZ(run)]; ok {
			t.kind = k
		}
	case rowCMP:
		if run == "<>" {
			t.text = "!="
		}
	}
	return t
}

// textContent is the content of a text: the run without the first and the
// last character. The starting character written twice is one such
// character. A backslash followed by n is a line break, by t a tab, and by
// any other character that character.
func textContent(run string) string {
	q := run[0]
	inner := run[1 : len(run)-1]
	var b strings.Builder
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

// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638

package aql

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// The texts of the placeholders that several messages use.
const (
	readForm = "SELECT fields FROM entity [JOIN entity ON a.field = b.field] [WHERE field = 'value' [AND ...]] [GROUP BY field [HAVING COUNT(*) > 1]] [ORDER BY field [DESC]] [LIMIT n]"

	writeForms = "INSERT INTO entity (field, ...) VALUES ('value', ...)" +
		" | UPDATE entity SET field = 'value', ... WHERE id = 'id'" +
		" | DELETE FROM entity WHERE id = 'id'"
)

// msgContext has what the messages of one statement need: the text, for
// <where> and <apostrophe hint>, and the guide.
type msgContext struct {
	text  string
	guide Guide
	hint  *string // the apostrophe hint, once it is known
}

// part is a piece of a message. A part with echo set is a placeholder that
// repeats a word of the statement (BEHAVIOR syntax-messages, step 2).
type part struct {
	s    string
	echo bool
}

func lit(s string) part  { return part{s: s} }
func echo(s string) part { return part{s: s, echo: true} }

// render joins the parts. A word with more than MaxEcho characters keeps
// its first MaxEcho characters and gets three periods. When a period of the
// message stands directly after such a word, the three periods take its
// place.
func render(parts ...part) string {
	var b strings.Builder
	cut := false
	for _, p := range parts {
		s := p.s
		if s == "" {
			continue
		}
		if cut && s[0] == '.' {
			s = s[1:]
		}
		cut = false
		if p.echo && utf8.RuneCountInString(s) > MaxEcho {
			b.WriteString(firstChars(s, MaxEcho))
			b.WriteString("...")
			cut = true
			continue
		}
		b.WriteString(s)
	}
	return b.String()
}

// firstChars gives the first n characters of s.
func firstChars(s string, n int) string {
	i := 0
	for k := 0; k < n && i < len(s); k++ {
		_, w := utf8.DecodeRuneInString(s[i:])
		i += w
	}
	return s[:i]
}

func syntaxError(message string) *AqlError {
	return &AqlError{Kind: ErrorSyntax, Message: message}
}

func itoa(n int) string { return strconv.Itoa(n) }

func utoa(n uint32) string { return strconv.FormatUint(uint64(n), 10) }

// isSpace says whether the character at off is of the class space.
func isSpace(s string, off int) bool {
	c, _ := charClass(s, off)
	return c == classSpace
}

// trimSpace removes the characters of the class space at the two ends.
func trimSpace(s string) string {
	start := 0
	for start < len(s) {
		c, next := charClass(s, start)
		if c != classSpace {
			break
		}
		start = next
	}
	end := start
	for i := start; i < len(s); {
		c, next := charClass(s, i)
		if c != classSpace {
			end = next
		}
		i = next
	}
	return s[start:end]
}

// place is the place of a failure: a token of the statement, or END.
type place struct {
	end bool
	pos uint32 // position in characters
	off int    // byte offset in the text
}

var endPlace = place{end: true}

func tokenPlace(t token) place { return place{pos: t.pos, off: t.off} }

// where is the placeholder <where>.
func (mc *msgContext) where(p place) string {
	if p.end {
		return "the end of the statement"
	}
	excerpt := trimSpace(firstChars(mc.text[p.off:], ExcerptLength))
	return "position " + utoa(p.pos) + " (" + excerpt + ")"
}

// apostropheHint is the placeholder <apostrophe hint>.
func (mc *msgContext) apostropheHint() string {
	if mc.hint != nil {
		return *mc.hint
	}
	h := ""
	if run, ok := apostropheRun(mc.text); ok && utf8.RuneCountInString(run) <= MaxEcho {
		h = " The text contains an apostrophe (" + run + "). Inside text, write an apostrophe twice: " +
			strings.ReplaceAll(run, "'", "''")
	}
	mc.hint = &h
	return h
}

// innerApostrophe finds the first apostrophe directly between a letter or
// digit and a letter, in the classes of tokenize. It returns its byte
// offset, or -1.
func innerApostrophe(text string) int {
	prev := classOther
	for i := 0; i < len(text); {
		c, next := charClass(text, i)
		if text[i] == '\'' && (prev == classLetter || prev == classDigit) {
			if after, _ := charClass(text, next); after == classLetter {
				return i
			}
		}
		prev = c
		i = next
	}
	return -1
}

// apostropheRun is the <run> of the apostrophe hint: the run of characters
// without white space around the first such apostrophe, without the
// characters ' " % ( ) , ; at its two ends.
func apostropheRun(text string) (string, bool) {
	a := innerApostrophe(text)
	if a < 0 {
		return "", false
	}
	start := a
	for start > 0 {
		_, w := utf8.DecodeLastRuneInString(text[:start])
		if isSpace(text, start-w) {
			break
		}
		start -= w
	}
	end := a
	for end < len(text) {
		if isSpace(text, end) {
			break
		}
		_, w := utf8.DecodeRuneInString(text[end:])
		end += w
	}
	return strings.Trim(text[start:end], `'"%(),;`), true
}

func (mc *msgContext) entityList() string { return strings.Join(mc.guide.Entities, ", ") }

func (mc *msgContext) firstEntity() string {
	if len(mc.guide.Entities) == 0 {
		return ""
	}
	return mc.guide.Entities[0]
}

// Messages for the limits.

func errL01(n int) *AqlError {
	return syntaxError("the statement has " + itoa(n) + " characters, and a statement has at most " +
		itoa(MaxStatementLength) + ". Send a shorter statement.")
}

func (mc *msgContext) errL02() *AqlError {
	return syntaxError("the statement has more than " + itoa(MaxTokens) +
		" words, values and signs. Send a shorter statement, for example with fewer values in a list.")
}

func (mc *msgContext) errL03(pos uint32) *AqlError {
	return syntaxError("the parentheses at position " + utoa(pos) + " are nested more than " +
		itoa(MaxNesting) + " levels deep. Write the statement with fewer parentheses.")
}

func (mc *msgContext) errL04(n int) *AqlError {
	return syntaxError("the pattern of LIKE has " + itoa(n) + " characters, and a pattern has at most " +
		itoa(MaxPatternLength) + ". Use a shorter pattern, or CONTAINS with a part of the text.")
}

// Messages for a statement that cannot be read.

func (mc *msgContext) errS01(doubleQuote bool, pos uint32) *AqlError {
	quote := "apostrophe"
	textHint := mc.apostropheHint()
	if textHint == "" {
		textHint = " Text goes in single quotes: 'like this'."
	}
	if doubleQuote {
		quote = "double quote"
		if mc.apostropheHint() == "" {
			textHint = " Use single quotes for text: 'like this'."
		}
	}
	return syntaxError("the text that starts with the " + quote + " at position " + utoa(pos) +
		" is not closed." + textHint)
}

func (mc *msgContext) errS02(c string, pos uint32) *AqlError {
	return syntaxError("unexpected character " + c + " at position " + utoa(pos) +
		". Remove it, or put the text in single quotes: 'like this'." + mc.apostropheHint())
}

// errS03 is S03 for the place. what is the parts of <what>; none gives no
// <expected>.
func (mc *msgContext) errS03(p place, what ...part) *AqlError {
	parts := []part{lit("cannot read the statement at "), lit(mc.where(p))}
	if len(what) > 0 {
		parts = append(parts, lit(": expected "))
		parts = append(parts, what...)
	}
	parts = append(parts, lit("."), lit(mc.apostropheHint()),
		lit(" Form: "+readForm+". Example: "+mc.guide.Example))
	return syntaxError(render(parts...))
}

func (mc *msgContext) errS04() *AqlError {
	return syntaxError("a statement starts with SELECT or DESCRIBE." + mc.apostropheHint() +
		" Form: " + readForm + ". Example: " + mc.guide.Example)
}

func errS07() *AqlError {
	return syntaxError("query only reads. Use the execute tool for INSERT, UPDATE and DELETE.")
}

func errS08(keyword string) *AqlError {
	return syntaxError(render(echo(upperAZ(keyword)),
		lit(" JOIN is not supported. JOIN returns the records that have a partner in the other entity. Form: SELECT fields FROM entity a JOIN entity b ON a.field = b.field")))
}

func errS09() *AqlError {
	return syntaxError("a statement has one JOIN and reads two entities. For a third entity, send a second statement, or use: field IN (SELECT field FROM entity WHERE ...)")
}

func errS10() *AqlError {
	return syntaxError("OFFSET is not supported. Use WHERE to narrow the result and LIMIT to shorten it.")
}

func errS11() *AqlError {
	return syntaxError("a subquery stands only after IN, in the form: field IN (SELECT field FROM entity WHERE ...). Send any other subquery as its own statement first.")
}

func (mc *msgContext) errS12(name string) *AqlError {
	return syntaxError(render(lit("unknown function "), echo(upperAZ(name)),
		lit(". Functions: COUNT, SUM, AVG, MIN, MAX. Example: SELECT COUNT(*) FROM "+mc.firstEntity())))
}

func (mc *msgContext) errS13(word string) *AqlError {
	return syntaxError(render(lit("text goes in single quotes: write '"), echo(word),
		lit("' instead of "), echo(word)))
}

func (mc *msgContext) errS14(entity string) *AqlError {
	return syntaxError(render(lit("DESCRIBE "), echo(entity), lit(" lists the fields of "), echo(entity),
		lit(" and takes nothing else. To read records: "+mc.guide.Example)))
}

func (mc *msgContext) errS17() *AqlError {
	return syntaxError("DESCRIBE takes the name of one entity: " + mc.entityList() +
		". DESCRIBE alone lists the entities.")
}

func errS18(function string) *AqlError {
	return syntaxError(render(echo(upperAZ(function)),
		lit("( ) cannot stand in WHERE. Use it after GROUP BY, in the form: SELECT field, COUNT(*) FROM entity GROUP BY field HAVING COUNT(*) > 1")))
}

func errS19() *AqlError {
	return syntaxError("a subquery cannot contain another subquery. Send the inner one as its own statement first.")
}

func errS20() *AqlError {
	return syntaxError("a subquery selects one field, in the form: field IN (SELECT field FROM entity WHERE ...)")
}

func errS21(pos int) *AqlError {
	return syntaxError("the statement is not valid Unicode text at position " + itoa(pos) +
		". Send the statement as plain text in UTF-8.")
}

// Messages of write statements.

func errW01() *AqlError {
	return syntaxError("execute only changes data. Use the query tool for SELECT and DESCRIBE.")
}

func (mc *msgContext) errW02() *AqlError {
	return syntaxError("a statement starts with INSERT, UPDATE or DELETE." + mc.apostropheHint() +
		" Forms: " + writeForms)
}

// errW03 is W03 with the parts of <problem>.
func (mc *msgContext) errW03(problem ...part) *AqlError {
	parts := append(append([]part{}, problem...), lit(mc.apostropheHint()), lit(" Forms: "+writeForms))
	return syntaxError(render(parts...))
}

func (mc *msgContext) errW04(keyword string) *AqlError {
	return syntaxError(render(echo(upperAZ(keyword)),
		lit(" needs WHERE id = '...' with the id of the one record to change."),
		lit(mc.apostropheHint()), lit(" Forms: "+writeForms)))
}

func errW05() *AqlError {
	return syntaxError("one statement changes one record: the WHERE must start with id = '...'. Further conditions are joined with AND and have the form field = 'value'. To change several records, find their ids with the query tool and send one statement per record.")
}

func errW06() *AqlError {
	return syntaxError("after WHERE id = '...', further conditions must have the form AND field = 'value'. For a field without a value write: AND field = ''")
}

func errW07() *AqlError {
	return syntaxError("one INSERT creates one record. Send one statement per record.")
}

func errW08(n, m int) *AqlError {
	return syntaxError(itoa(n) + " fields but " + itoa(m) +
		" values. Write one value for each field: INSERT INTO entity (field, ...) VALUES ('value', ...)")
}

func errW10() *AqlError {
	return syntaxError("a field can only be set to a value, not to an expression")
}

func errW11() *AqlError {
	return syntaxError("NULL cannot be written. Leave the field out.")
}

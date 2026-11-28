// generated from spec: libaql.spec.md sha256:08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000

package aql

import (
	"strconv"
	"strings"
	"unicode"
)

// BEHAVIOR syntax-messages: the texts of the errors. A message shows a
// form or a statement that parse-statement accepts, or it says in plain
// words what to send instead.

// vals are the values of the placeholders of one message, by their names
// with the angle brackets. A value of <what> or <problem> is a text with
// placeholders of its own.
type vals map[string]string

const (
	readForm   = "SELECT fields FROM entity [JOIN entity ON a.field = b.field] [WHERE field = 'value' [AND ...]] [GROUP BY field [HAVING COUNT(*) > 1]] [ORDER BY field [DESC]] [LIMIT n]"
	writeForms = "INSERT INTO entity (field, ...) VALUES ('value', ...) | UPDATE entity SET field = 'value', ... WHERE id = 'id' | DELETE FROM entity WHERE id = 'id'"
)

// messages are the texts of the tables, by their IDs.
var messages = map[string]string{
	"L01": "the statement has <n> characters, and a statement has at most <max>. Send a shorter statement.",
	"L02": "the statement has more than <max> words, values and signs. Send a shorter statement, for example with fewer values in a list.",
	"L03": "the parentheses at position <n> are nested more than <max> levels deep. Write the statement with fewer parentheses.",
	"L04": "the pattern of LIKE has <n> characters, and a pattern has at most <max>. Use a shorter pattern, or CONTAINS with a part of the text.",

	"S01": "the text that starts with the <quote> at position <n> is not closed.<text hint>",
	"S02": "unexpected character <c> at position <n>. Remove it, or put the text in single quotes: 'like this'.<apostrophe hint>",
	"S03": "cannot read the statement at <where><expected>.<apostrophe hint> Form: <read form>. Example: <example>",
	"S04": "a statement starts with SELECT or DESCRIBE.<apostrophe hint> Form: <read form>. Example: <example>",
	"S07": "query only reads. Use the execute tool for INSERT, UPDATE and DELETE.",
	"S08": "<KEYWORD> JOIN is not supported. JOIN returns the records that have a partner in the other entity. Form: SELECT fields FROM entity a JOIN entity b ON a.field = b.field",
	"S09": "a statement has one JOIN and reads two entities. For a third entity, send a second statement, or use: field IN (SELECT field FROM entity WHERE ...)",
	"S10": "OFFSET is not supported. Use WHERE to narrow the result and LIMIT to shorten it.",
	"S11": "a subquery stands only after IN, in the form: field IN (SELECT field FROM entity WHERE ...). Send any other subquery as its own statement first.",
	"S12": "unknown function <NAME>. Functions: COUNT, SUM, AVG, MIN, MAX. Example: SELECT COUNT(*) FROM <first entity>",
	"S13": "text goes in single quotes: write '<word>' instead of <word>",
	"S14": "DESCRIBE <entity> lists the fields of <entity> and takes nothing else. To read records: <example>",
	"S17": "DESCRIBE takes the name of one entity: <entity list>. DESCRIBE alone lists the entities.",
	"S18": "<FUNCTION>( ) cannot stand in WHERE. Use it after GROUP BY, in the form: SELECT field, COUNT(*) FROM entity GROUP BY field HAVING COUNT(*) > 1",
	"S19": "a subquery cannot contain another subquery. Send the inner one as its own statement first.",
	"S20": "a subquery selects one field, in the form: field IN (SELECT field FROM entity WHERE ...)",
	"S21": "the statement is not valid Unicode text at position <n>. Send the statement as plain text in UTF-8.",

	"W01": "execute only changes data. Use the query tool for SELECT and DESCRIBE.",
	"W02": "a statement starts with INSERT, UPDATE or DELETE.<apostrophe hint> Forms: <write forms>",
	"W03": "<problem><apostrophe hint> Forms: <write forms>",
	"W04": "<KEYWORD> needs WHERE id = '...' with the id of the one record to change.<apostrophe hint> Forms: <write forms>",
	"W05": "one statement changes one record: the WHERE must start with id = '...'. Further conditions are joined with AND and have the form field = 'value'. To change several records, find their ids with the query tool and send one statement per record.",
	"W06": "after WHERE id = '...', further conditions must have the form AND field = 'value'. For a field without a value write: AND field = ''",
	"W07": "one INSERT creates one record. Send one statement per record.",
	"W08": "<n> fields but <m> values. Write one value for each field: INSERT INTO entity (field, ...) VALUES ('value', ...)",
	"W10": "a field can only be set to a value, not to an expression",
	"W11": "NULL cannot be written. Leave the field out.",
}

// limitMax is <max> of L01 to L04.
var limitMax = map[string]int{
	"L01": MaxStatementLength, "L02": MaxTokens, "L03": MaxNesting, "L04": MaxPatternLength,
}

// echoed are the placeholders that repeat a word of the statement (step 2),
// and capitals those of them in capital letters (step 3).
var (
	echoed   = map[string]bool{"<word>": true, "<field>": true, "<entity>": true, "<NAME>": true, "<FUNCTION>": true, "<KEYWORD>": true}
	capitals = map[string]bool{"<NAME>": true, "<FUNCTION>": true, "<KEYWORD>": true}
)

// syntaxError is the AqlError of the kind syntax with the message id.
func syntaxError(statement string, guide Guide, id string, v vals) *AqlError {
	return &AqlError{Kind: ErrorSyntax, Message: syntaxMessage(statement, guide, id, v)}
}

// syntaxMessage is the text of the message id with its placeholders
// replaced (step 1). The ID itself is not part of the message.
func syntaxMessage(statement string, guide Guide, id string, v vals) string {
	e := &expander{statement: statement, guide: guide, vals: v, id: id}
	e.expand(messages[id])
	return e.b.String()
}

// expander writes a message. After a placeholder that was cut at MaxEcho,
// a period that follows directly gives its place to the three periods.
type expander struct {
	statement string
	guide     Guide
	vals      vals
	id        string
	b         strings.Builder
	cut       bool
}

func (e *expander) write(s string) {
	if s == "" {
		return
	}
	if e.cut && s[0] == '.' {
		s = s[1:]
	}
	e.cut = false
	e.b.WriteString(s)
}

func (e *expander) expand(template string) {
	for template != "" {
		i := strings.IndexByte(template, '<')
		if i < 0 {
			e.write(template)
			return
		}
		j := strings.IndexByte(template[i:], '>')
		if j < 0 {
			e.write(template)
			return
		}
		name := template[i : i+j+1]
		if !e.known(name) {
			e.write(template[:i+1])
			template = template[i+1:]
			continue
		}
		e.write(template[:i])
		e.placeholder(name)
		template = template[i+j+1:]
	}
}

func (e *expander) known(name string) bool {
	switch name {
	case "<example>", "<entity list>", "<first entity>", "<read form>", "<write forms>",
		"<expected>", "<apostrophe hint>", "<text hint>", "<max>":
		return true
	}
	if echoed[name] {
		return true
	}
	_, ok := e.vals[name]
	return ok
}

func (e *expander) placeholder(name string) {
	switch name {
	case "<example>":
		e.write(e.guide.Example)
	case "<entity list>":
		e.write(strings.Join(e.guide.Entities, ", "))
	case "<first entity>":
		if len(e.guide.Entities) > 0 {
			e.write(e.guide.Entities[0])
		}
	case "<read form>":
		e.write(readForm)
	case "<write forms>":
		e.write(writeForms)
	case "<max>":
		e.write(strconv.Itoa(limitMax[e.id]))
	case "<expected>":
		if what, ok := e.vals["<what>"]; ok {
			e.write(": expected ")
			e.expand(what)
		}
	case "<what>", "<problem>":
		e.expand(e.vals[name])
	case "<apostrophe hint>":
		e.write(apostropheHint(e.statement))
	case "<text hint>":
		hint := apostropheHint(e.statement)
		switch {
		case hint != "":
		case e.vals["<quote>"] == "apostrophe":
			hint = " Text goes in single quotes: 'like this'."
		default:
			hint = " Use single quotes for text: 'like this'."
		}
		e.write(hint)
	default:
		s := e.vals[name]
		if !echoed[name] {
			e.write(s)
			return
		}
		// Step 3: capital letters, only the letters a to z.
		if capitals[name] {
			s = upperAZ(s)
		}
		// Step 2: at most MaxEcho characters of the word.
		if r := []rune(s); len(r) > MaxEcho {
			e.write(string(r[:MaxEcho]) + "...")
			e.cut = true
			return
		}
		e.write(s)
	}
}

// isSpace is the class space of the token table: a tab, a line feed, a
// vertical tab, a form feed, a carriage return, a space, U+0085, or a
// character of the Unicode general category Z.
func isSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', '\u0085':
		return true
	}
	return unicode.Is(unicode.Z, r)
}

// isLetterOrDigit and isLetter are the classes letter and digit of the
// token table.
func isLetter(r rune) bool        { return unicode.Is(unicode.L, r) }
func isLetterOrDigit(r rune) bool { return isLetter(r) || (r >= '0' && r <= '9') }

// firstInnerApostrophe is the index in r of the first apostrophe directly
// between a letter or digit and a letter, or -1.
func firstInnerApostrophe(r []rune) int {
	for i := 1; i+1 < len(r); i++ {
		if r[i] == '\'' && isLetterOrDigit(r[i-1]) && isLetter(r[i+1]) {
			return i
		}
	}
	return -1
}

// apostropheHint is <apostrophe hint>: empty, unless the statement has an
// apostrophe directly between a letter or digit and a letter.
func apostropheHint(statement string) string {
	r := []rune(statement)
	i := firstInnerApostrophe(r)
	if i < 0 {
		return ""
	}
	start, end := i, i+1
	for start > 0 && !isSpace(r[start-1]) {
		start--
	}
	for end < len(r) && !isSpace(r[end]) {
		end++
	}
	run := r[start:end]
	strip := func(c rune) bool { return strings.ContainsRune(`'"%(),;`, c) }
	for len(run) > 0 && strip(run[0]) {
		run = run[1:]
	}
	for len(run) > 0 && strip(run[len(run)-1]) {
		run = run[:len(run)-1]
	}
	if len(run) > MaxEcho {
		return ""
	}
	s := string(run)
	return " The text contains an apostrophe (" + s + "). Inside text, write an apostrophe twice: " + strings.ReplaceAll(s, "'", "''")
}

// where is <where> for the token at index o of tokens: the end of the
// statement for END, otherwise the position of the token and the next
// ExcerptLength characters of the statement from there, without white
// space at their two ends.
func where(statement string, tokens []token, o int) string {
	if o >= len(tokens) {
		return "the end of the statement"
	}
	t := tokens[o]
	r := []rune(statement)
	from := t.position - 1
	to := from + ExcerptLength
	if to > len(r) {
		to = len(r)
	}
	ex := r[from:to]
	for len(ex) > 0 && isSpace(ex[0]) {
		ex = ex[1:]
	}
	for len(ex) > 0 && isSpace(ex[len(ex)-1]) {
		ex = ex[:len(ex)-1]
	}
	return "position " + strconv.Itoa(t.position) + " (" + string(ex) + ")"
}

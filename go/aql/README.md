<!-- generated from spec: libaql.spec.md sha256:08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000 -->

# libaql for Go

This is the Go binding of libaql, the library that reads AQL (API Query
Language). AQL is a small SQL dialect. An MCP server offers it as the
interface to the data behind an API. A language model reads data with
`SELECT` and `DESCRIBE`, and it changes one record with `INSERT`, `UPDATE`
or `DELETE`.

This binding is a translation of `specification/libaql.spec.md`, Version
0.7.1. It contains the front end of the language: the tokens, the
grammar, the limits, and the messages for a statement that cannot be
read. It does not look up names. An entity or a field stays as the
statement writes it.

- Module: `github.com/mge1512/aql/go/aql`
- Package: `aql`
- License: MIT (see `LICENSE`)

## Public interface

```go
func ParseStatement(text string, allowedKinds []aql.StatementKind, guide aql.Guide) (aql.Statement, error)
func ReadSet() []aql.StatementKind   // select, describe: the query tool
func WriteSet() []aql.StatementKind  // insert, update, delete: the execute tool
```

`ParseStatement` returns one of two results:

- A `Statement`: `ReadStatement`, `DescribeStatement`, `InsertStatement`,
  `UpdateStatement` or `DeleteStatement`.
- An `error` whose value is an `*AqlError` of the kind `syntax`. Its
  message tells the model what to send instead. Get the kind and the
  message with `errors.As`.

The function never returns both results, and never returns neither. For a
correct statement the error is the nil interface, so `err != nil` is a
safe test. A `Guide` gives the names of the entities of the server and
an example statement. Messages use both.

```go
guide := aql.Guide{
	Entities: []string{"tickets", "projects", "users"},
	Example:  "SELECT id, name, status FROM tickets WHERE project = 'P-1'",
}
st, err := aql.ParseStatement("SELECT * FROM tickets WHERE status = 'open'", aql.ReadSet(), guide)
if err != nil {
	var ae *aql.AqlError
	if errors.As(err, &ae) {
		return ae.Message // a syntax error with a form or an example
	}
	return err.Error()
}
read := st.(aql.ReadStatement)
```

If a field of a statement can be absent, it is a pointer, a nil interface
or an empty slice. A `Number` keeps every digit as the statement writes
it, for example `"-2.5"`. The limits of the specification are the
constants `MaxStatementLength`, `MaxTokens`, `MaxNesting`,
`MaxPatternLength`, `MaxEcho` and `ExcerptLength`.

The library uses only the Go standard library. It does not read files,
make network calls or read environment variables. The same inputs always
give the same result, and it is safe to call from several goroutines at
the same time.

The API reference comes from the documentation comments: `make doc`, or
`go doc -all github.com/mge1512/aql/go/aql`.

## How it is built

The tokenizer and the parser are generated. They are not written by hand:

| File | Comes from |
|---|---|
| `tokens.re` | The token table definitions of the specification, copied byte for byte |
| `lexer.re` → `lexer.go` | re2c 4.6 makes `lexer.go`: a strict tokenizer and a lenient tokenizer |
| `grammar.y` → `grammar.go` | lemongrass 0.1.1 makes `grammar.go`, the LALR(1) parser |

`lexer.go` and `grammar.go` are committed. Do not edit them. After you
change `lexer.re`, `tokens.re` or `grammar.y`, run `make generate` and
commit the result.

| Target | Effect |
|---|---|
| `make build` | Checks that the tools have the pinned versions, that the generated files are current (`check-generated`), and that the token table and the grammar are those of the specification (`check-spec`). Then it compiles. |
| `make test` | `make build`, then `go test ./...` with the tests in `independent_tests/` |
| `make dist` | Writes `libaql-<VERSION>.tar.gz` with `specification/libaql.spec.md` and `go/aql/` |
| `make doc` | Prints the API reference |
| `make generate` | Writes `grammar.go` and `lexer.go` again |

The build needs Go 1.24 or newer, lemongrass 0.1.1 and re2c 4.6. It needs
no network access. If the lemongrass Go template is not in the default
place, set `LEMONGRASS_TEMPLATE`. The default is
`/usr/share/lemongrass/lempar.go`.

## Consumers

A consumer is a server for one backend, named `mcp-server-<backend>-aql`.
It binds to this library through its DEPENDENCIES section. The server adds
the catalog of its backend and an adapter to the API of the backend. It
gives `ReadSet()` to its query tool and `WriteSet()` to its execute tool.

## Installation

The library is not installed with curl or from an ad-hoc tarball. The
build service (build.opensuse.org) builds it from source into signed
packages:

- RPM: `golang-github-mge1512-aql-devel`, from `libaql.spec`
- DEB: `golang-github-mge1512-aql-dev`, from `debian/`

Both packages install the Go source under
`/usr/share/gocode/src/github.com/mge1512/aql/go/aql`. They are build
dependencies of the servers. A user of a server does not need a package
of the library.

## Version alignment

The Version of this binding is the Version of the specification. It is in
the file `VERSION`, and the release tag is `go/aql/v<VERSION>`. Every
consumer pins this Version and the SHA256 of the specification. The
SHA256 is also in the head comment of every source file and in
`TRANSLATION_REPORT.md`. The build service builds all consumers against
the same Version. The public interface does not change within one
Version: names can be added, but a removal or a rename needs a new Version
of the specification.

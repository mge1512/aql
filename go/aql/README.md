<!-- generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638 -->

# libaql for Go

`github.com/mge1512/aql/go/aql` is the Go binding of libaql, Version 0.8.0.
libaql is a library for MCP servers that offer one query language, AQL
(API Query Language), as their interface to the data behind an API. AQL is
a small SQL dialect. A language model reads with SELECT and DESCRIBE, and it
changes one record with INSERT, UPDATE or DELETE.

This Version has the front end: the tokens, the grammar, the limits and the
messages for a statement that cannot be read. It looks up no name. An entity
or a field stays as the statement writes it, with its position in the
statement. When a server refuses a statement by a rule of its own, it gets
the error from libaql, in the wording of the other messages.

The library uses the Go standard library and no other module.

## Interface

```go
import "github.com/mge1512/aql/go/aql"

guide := aql.Guide{
	Entities: []string{"tickets", "projects", "users"},
	Example:  "SELECT id, name, status FROM tickets WHERE project = 'P-1'",
}

st, err := aql.ParseStatement(text, aql.ReadSet(), guide)
var ae *aql.AqlError
if errors.As(err, &ae) {
	// ae.Kind is aql.ErrorSyntax. ae.Message says what to write instead.
}
```

| Name | Purpose |
|---|---|
| `ParseStatement(text, allowedKinds, guide) (Statement, error)` | Reads one statement. The tool `query` reads with `ReadSet()` (SELECT, DESCRIBE), and the tool `execute` reads with `WriteSet()` (INSERT, UPDATE, DELETE). For a correct statement the error is nil. Otherwise the error is an `*AqlError`. |
| `RefuseAt(text, kind, position, what, guide) *AqlError` | The error for a statement that the server refuses at one place, by a rule of its own. Position 0 is the end of the statement. |
| `RefuseWithoutID() *AqlError` | The error for an UPDATE or DELETE whose WHERE does not start with the id of the record. |
| `ReadSet()`, `WriteSet()` | The two sets of statement kinds. |
| `MaxStatementLength`, `MaxTokens`, `MaxNesting`, `MaxPatternLength`, `MaxEcho`, `ExcerptLength` | The limits: 65536 characters, 1000 tokens, 16 open parentheses, 200 characters in a LIKE pattern, 40 characters of one word in a message, and 24 characters of the statement in a message. |

A `Statement` is a `ReadStatement`, `DescribeStatement`, `InsertStatement`,
`UpdateStatement` or `DeleteStatement`. Each `Word` of a statement has its
name as the statement writes it, and its position. Positions count
characters (Unicode code points) from 1. `go doc -all
github.com/mge1512/aql/go/aql`, or `make doc`, shows the complete
reference.

No method reads or writes a file, makes a network call or reads an
environment variable. The same inputs always give the same result.

## Consumers

An MCP server for one backend binds to libaql through the DEPENDENCIES
section of its specification. Every such server reads a statement in the
same way, and it answers a mistake with the same message.

## Version alignment

A server pins the Version of libaql and the SHA-256 hash of its
specification (`libaql.spec.md`, Version 0.8.0, sha256
`5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638`), and its
translation report records that hash. The build service builds the library
from source, and all servers of one release use the same Version. The
release tag of this binding is `go/aql/v0.8.0`.

## Installation

The library comes as signed packages from the build service
(build.opensuse.org): `golang-github-mge1512-aql-go-aql-devel` (RPM) and
`golang-github-mge1512-aql-go-aql-dev` (DEB). The packages are a dependency
of the servers at build time. A user of a server needs no package of the
library. There is no installation with curl.

## Build

The tokenizer comes from re2c, and the parser comes from lemongrass. The
generated files `lexer.go` and `grammar.go` are committed. Nobody edits
them by hand.

| Target | Effect |
|---|---|
| `make build` | Checks the versions of the tools (lemongrass 0.1.1, re2c 4.6). Checks that the generated files are what the tools write now, and that the token table and the grammar are those of the specification (`check-spec.sh`). Then builds. |
| `make test` | `make build`, then `go test ./...` |
| `make generate` | Writes `grammar.go` and `lexer.go` again after a change of `grammar.y`, `lexer.re` or `tokens.re` |
| `make dist` | The release tarball `dist/libaql-0.8.0.tar.gz`, with `specification/libaql.spec.md` and `go/aql/` |
| `make doc` | The API reference |
| `make clean` | Removes the build output |

The build needs Go 1.24 or newer, lemongrass 0.1.1 and re2c 4.6. It needs
no network.

## License

MIT. See `LICENSE`.

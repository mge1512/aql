# Upgrade brief: libaql, Go binding, Version 0.7.0 to 0.7.1

This brief is for the incremental mode of the translation. It lists what
changes in `go/aql/`. Everything that it does not list stays as it is, byte
for byte.

## What changed

- The specification has the Version 0.7.1. Four rules are written down more
  exactly. The code of Version 0.7.0 already follows them, so no behavior
  changes.
- The specification has four new examples.
- The hints have a new section 12, "The interface in Go". It fixes the
  exported names, and it gives `ParseStatement` the second result `error`.
  The code of Version 0.7.0 has the second result `*AqlError`.

## What to change

1. `parse_statement.go`, function `ParseStatement`: the second result has
   the type `error`, as section 12 of the hints says. No other function
   changes its results.
2. `README.md`: the signature of `ParseStatement`, the example of a call,
   and the Version in the text.
3. `independent_tests/claude-opus-5-5/helpers_test.go`: the helpers
   `parseRead` and `parseWrite` take the second result of `ParseStatement`
   as an `error`. They give the tests an `*aql.AqlError` with `errors.As`.
4. Tests for the four new examples, in the test files of their BEHAVIOR:
   call_with_white_space_before_the_parenthesis, empty_label,
   unknown_function_after_white_space and
   cut_field_before_the_period_of_the_message.
5. One test for the nil interface. A function with the result `error`
   returns the second result of `ParseStatement` for a correct statement,
   and the test checks that this value is nil.
6. The Version and the hash of the specification.
   - `VERSION` and `libaql.spec` get the Version 0.7.1.
   - `debian/changelog` gets a new entry above the old one.
   - The hash changes in the head comment of every Go file and test file.
   - The hash also changes in `lexer.re`, `grammar.y`, `Makefile`
     (`SPEC_SHA256`), `libaql.spec`, `debian/control`, `debian/rules`,
     `debian/copyright`, `README.md` and `LICENSE`.
7. `make generate`, because `lexer.re` and `grammar.y` have a new head
   comment. `lexer.go` and `grammar.go` change in that comment only.
8. `TRANSLATION_REPORT.md`: the report of this run. Its section for the
   interface has the new signature, and it names the exported `YY` names.

## What stays

- `tokens.re`, `check-spec.sh` and `go.mod`.
- The `Makefile`, apart from `SPEC_SHA256`.
- The rules and the actions of `grammar.y`, and the rules of `lexer.re`.
- The code of `tokenize.go`, `check_forms.go`, `classify_failure.go`,
  `syntax_messages.go` and `types.go`, apart from the head comment.
- Every exported name.
- The existing tests, apart from the head comment and the two helpers.

## Check

`make build && make test` in `go/aql/`.

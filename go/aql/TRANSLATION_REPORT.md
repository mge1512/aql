# TRANSLATION_REPORT — libaql, Go binding

Spec-SHA256: 08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000
Spec-SHA256 (host): 08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000
LLM-Name: claude-opus-5-5
Mode: translator (incremental run from `specification/UPGRADE.md`)
Date: 2026-11-28
Spec Version: 0.7.1 (Spec-Schema 0.4.0, Deployment: library)
Previous translation: Version 0.7.0, spec sha256:646f63f396b127558567d5d1585201feb780a75f3637006b248a919068fa5e65 (commit 4bc220e)

Included-Specs: (none — the specification has no `Includes:` directive, so the merged hash equals the host hash)

| Path | SHA256 |
|------|--------|

## Translation Inputs (provenance)

- Spec-SHA256 (merged): 08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000
- Spec-SHA256 (host): `specification/libaql.spec.md` 08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000 (hashed only; the file was not opened, see SKILL.md section 4)
- Decisions-Hints-SHA256: `specification/libaql.go.hints.md` cf9ea498d9dda04a175e0cad4d2816cf2c4c3d27d4f5b28d8de0632baf029ea8 (read through the bundles: its preamble part is in `spec.d/preamble.md`, its per-BEHAVIOR parts in the bundles)
- Milestones-Hints-SHA256: none (the bundles have no MILESTONE section)
- Template-SHA256: `pcd-translate/templates/library.template.md` (Version 0.1.0) 3a70fd013352700230b61731021c40369e3a4da45953fd95ef2fd7028f4ce0b7
- Prompt-SHA256: `pcd-translate/prompts/prompt.md` 7b54336daad95c91506b06ac419232067052a8ba893ee1ffa8d9486fc297607f
- Mode-SHA256: `pcd-translate/modes/translator.md` b61beef3f426e16dcc13dfbc5e448bda73b8cd4d943f320eac58bd455f1976ba
- Library-Hints-SHA256: `.pcd/hints/library.go.lemongrass.hints.md` e8931fb55149f9bf534a95be3b909ce4d66a48784d5822b946aa1cca45455dd8
- Library-Hints-SHA256: `.pcd/hints/library.go.re2c.hints.md` 065ff7adf8ae99f096c2437f4ed9eb7ea9795322564e7c965f5c68cb9d239d80
- Style-Hints-SHA256: none
- Role-SHA256: `specification/ROLE.md` e7839aedd9096d8059dd7854cfe94a01bd492cfbce204a445d37f8306c8930cf
- Upgrade-Brief-SHA256: `specification/UPGRADE.md` 7bc6183235c712ed86e5f67e3c5d9e024ad55c362465884be9785f6c44e3086c
- Directive-SHA256: none
- Bundle-SHA256: `spec.d/preamble.md` baaa79deec6638abc17fbec7f1c4d5989f635198110591e33e8d98b3f9868246 (read in full)
- Bundle-SHA256: `spec.d/parse-statement.md` 9cbf7578a830d197d33193aca9e9e954659fbd256b7f3e61477dbb77789be3d7 (read in full)
- Bundle-SHA256: `spec.d/syntax-messages.md` cdc0f0b4993be9417e0502204907f45c77e4b1fbd34ff38e66053d1ba28d3d82 (read in full)
- Bundle-SHA256: `spec.d/tokenize.md` ea6a8815e621936f3885e300ac043e8ccb00f2d9b0134ff6337a4b173f635d01 (not read: the brief names no change in tokenize; only its EXAMPLE headings were listed to locate the new examples)
- Bundle-SHA256: `spec.d/classify-failure.md` ed1ab5e7179e394b78e738bbdc3b5df2f1188a367f16c24d4e97080f3e4ae3c3 (not read, as above)
- Bundle-SHA256: `spec.d/check-forms.md` c5806cde195a299de7bb74b8a9b18a96f0f022e0fa685ffb29cd167d71b3259d (not read, as above)
- Slicer-Spec: spec:c200af55518fdfe36de34be5a2dfdcc822a16e31410c131bbd8390a6d7897c0f (from `pcd-slice version`)
- Preamble-Line: source-sha256=08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000 hints-sha256=cf9ea498d9dda04a175e0cad4d2816cf2c4c3d27d4f5b28d8de0632baf029ea8
- Manifest-SHA256: `spec.d/MANIFEST.tsv` bf26c60fcd93e1d419e71aa4ee331743d064f0fb3e6abd89b16604261124a84d
- Skill-SHA256: pcd-translate/SKILL.md 27b6947e8c205dba713156978a09d346d3b8d44013cb0ed02e5e291b81c2fd9e
- Skill-Manifest-SHA256: 71026a4e6a4154d27a2319176dd619b70d655ac92e85e25682768786c21378cf
- Toolchain: pcd-slice 0.1.1 cli (`check` was run at the start and again at the end of the session; both runs were clean, exit 0)
- Toolchain: pcd-lint 0.4.0 cli (`scripts/check-tools.sh` confirmed that it is present and acceptable, exit 0; it was not run in this session)
- Build-Tools: lemongrass 0.1.1, re2c 4.6, go 1.27.4 (GOTOOLCHAIN=local; go.mod declares `go 1.24`)
- Guard-Override: none
## Tests-First-Compliance

yes. In this incremental run every test change was written before the one
change of implementation code (the result type of `ParseStatement` in
`parse_statement.go`):

1. The head comments of the seven test files got the new hash.
2. `helpers_test.go` got the helper `parseWith`, and the new tests for the
   four new EXAMPLES and for the nil interface were added.
3. `go vet` and `go test` ran against the unchanged Version 0.7.0 code. The
   suite compiled, and `TestCorrectStatementGivesTheNilInterface` failed
   for five statements with `(*aql.AqlError)(nil)`: the typed-nil hazard
   of hints section 12. The four new EXAMPLES passed already, as the brief
   says.
4. Then `ParseStatement` was changed, and the full suite passed.

## Continuity-Check

not applicable — no test-author input. This is a single-LLM run.

## Resolution

- Template: `library.template.md` v0.1.0. Template-For = library. The
  checks of BEHAVIOR resolve passed: no forbidden key is set, and no
  curl install is used.
- Target language: Go, from the decisions hints (`Language: Go`). The
  template has no default language. No preset layer overrides it.
- Module identity: `github.com/mge1512/aql/go/aql`, package `aql`. Sources
  that agree: the language hints file (source 2) and the existing
  `go.mod` of the prior translation (source 3). The spec META has no
  `Module:` field. `go.mod` was not changed.
- Delivery mode: filesystem, into `go/aql/` of the repository on branch
  `main`. Nothing is committed. The maintainer commits.
- Run type: incremental, because `specification/UPGRADE.md` is present
  (SKILL.md section 6). The edits are confined to the files and functions
  the brief lists, with the two exceptions recorded under "Rules that
  could not be implemented exactly as written".
- Resume logic: not used.
- MILESTONE: none in the bundles.

## Deliverables and file mapping

The file set is that of the Version 0.7.0 translation. No file was added
or removed. What this run changed:

| File | Change |
|---|---|
| `parse_statement.go` | `ParseStatement` returns `(Statement, error)`; its doc comment says so. Head comment. Nothing else |
| `types.go`, `tokenize.go`, `check_forms.go`, `classify_failure.go`, `syntax_messages.go` | head comment only |
| `lexer.re`, `grammar.y` | head comment only |
| `lexer.go`, `grammar.go` | written again by `make generate`; they differ in the head comment only (lexer.go line 2, grammar.go line 50) |
| `README.md` | head comment, Version 0.7.1, the signature, the text about the two results, the example of a call (with `errors.As`) |
| `VERSION` | 0.7.1 |
| `Makefile` | head comment and `SPEC_SHA256` only |
| `libaql.spec` | `# pcd-spec-sha256:` and `Version: 0.7.1` |
| `debian/changelog` | new entry 0.7.1-1 above the old one |
| `debian/control`, `debian/rules`, `debian/copyright`, `LICENSE` | hash only |
| `independent_tests/claude-opus-5-5/*_test.go` | head comment in all seven; helpers and new tests, see Test Refinements |
| `TRANSLATION_REPORT.md` | this file |

Not changed, byte for byte: `tokens.re`, `check-spec.sh`, `go.mod`.

## How the specification was applied

Carried over from the 0.7.0 run: this incremental run changed no STEP
logic. The one code change is the result type of `ParseStatement`; every
success path returns `st, nil` and every failure path a non-nil
`*AqlError` as the `error`.

**STEPS order.**

- **parse-statement** follows steps 1a, 1b, 2, 3, then 4 to 9 in this
  order, inside `ParseStatement` and `readTokens`.
  - 1a is `utf8.ValidString`. The position comes from a walk with
    `utf8.DecodeRuneInString`.
  - 1b is `utf8.RuneCountInString`. No `[]rune` copy of the text is made
    before both checks pass.
  - Steps 4 to 7 look at the tokens before the parser runs.
  - Step 8 stops at the first refused token.
  - Step 9 runs check-forms before the Statement is built.
  - The second reading runs only when the strict reading failed and the
    text has an apostrophe between a letter or digit and a letter. If the
    second reading also fails, the result is the strict error.
- **tokenize** follows steps 1 to 4 in `tokenize()`.
  - re2c decides the row. The Go code acts only on the row it gets back.
  - Positions add `utf8.RuneCountInString(run)` after each run.
  - L02 is checked after each new token.
- **classify-failure**
  - Step 1: O is the token at which `%syntax_error` ran, or END.
  - Step 3: every "can come next" question is a trial with a new parser
    (`canComeNext`).
  - Step 4: the rows are tested in table order, in one `switch` per
    table.
- **check-forms**: all findings are collected. The result is the finding
  with the lowest token index, and on a tie the lowest row number.
- **syntax-messages**: the placeholders are expanded in one pass.
  - The MaxEcho cut and the rule that replaces the following period are
    applied on the output stream.
  - Capital letters change only a to z.
  - Each hint starts with a space.

**MECHANISM annotations.**

- parse-statement step 8: lemongrass builds the parser from `grammar.y`
  and reports no conflict (exit 0, 94 rules).
- classify-failure step 3: the answer always comes from a trial with the
  generated parser. No table of the parser is read by hand.

**INTERFACES / test doubles.** There is one interface, `Aql`, with the
method `ParseStatement`. The specification declares no test double, so
none was made.

**TYPE-BINDINGS / GENERATED-FILE-BINDINGS.** The template has neither
section. The logical types were mapped as follows:

- Sum types are Go interfaces with marker methods: `Statement`, `Value`,
  `Operand`, `SelectItem`, `Condition` and `SortKey`.
- "X or none" is a pointer (`*Word`, `*string`, `*Join`, `*uint32`) or a
  nil interface (`Where`, `Having`).
- Lists are slices, and an absent list is a nil slice.
- `Number` is a string type that keeps the run as written.
- `u32` is `uint32`.
- `set of StatementKind` is `[]StatementKind`, as the hints say.
- `Token` and `TokenKind` are internal (`token`, the parser token
  numbers), because no method of the interface exposes them.

**Constraint fields.** Every BEHAVIOR is `Constraint: required`, so
nothing is supported-only or forbidden.

**TOOLCHAIN-CONSTRAINTS.**

- The parser is generated by lemongrass and the tokenizer by re2c, and
  each needs only the standard library. There is no hand-written scanner
  or parser, and no `regexp`.
- `check-spec.sh`, the spec-parity check, runs in every `make build`.
  - In this session it was also run against a copy with one changed rule.
    It found the difference: the copy failed with exit 1.
- `check-generated` compares `grammar.go` and `lexer.go` byte for byte
  with fresh tool output, and it passed.

## Public API Surface

Module `github.com/mge1512/aql/go/aql`, package `aql`:

```
const MaxStatementLength = 65536
const MaxTokens = 1000
const MaxNesting = 16
const MaxPatternLength = 200
const MaxEcho = 40
const ExcerptLength = 24

func ParseStatement(text string, allowedKinds []StatementKind, guide Guide) (Statement, error)
func ReadSet() []StatementKind
func WriteSet() []StatementKind

type StatementKind string
const KindSelect, KindDescribe, KindInsert, KindUpdate, KindDelete StatementKind  // "select" "describe" "insert" "update" "delete"
type Guide struct { Entities []string; Example string }
type ErrorKind string
const ErrorSyntax ErrorKind = "syntax"
type AqlError struct { Kind ErrorKind; Message string }
func (e *AqlError) Error() string

type Word string
type Value interface{ /* Text | Number | Boolean | Null */ }
type Text string
type Number string
type Boolean bool
type Null struct{}
type AggregateFunction string
const FuncCount, FuncSum, FuncAvg, FuncMin, FuncMax AggregateFunction  // "count" "sum" "avg" "min" "max"
type Aggregate struct { Function AggregateFunction; Argument *Word; Distinct bool }
type Operand interface{ /* Word | Aggregate */ }
type SelectItem interface{ /* Star | QualifiedStar | OperandItem */ }
type Star struct{}
type QualifiedStar struct { Qualifier Word }
type OperandItem struct { Operand Operand; Label *string }
type Operator string
const OpEq, OpNe, OpLt, OpLe, OpGt, OpGe, OpContains, OpLike, OpMatch Operator  // "=" "!=" "<" "<=" ">" ">=" "contains" "like" "match"
type Condition interface{ /* Comparison | NullTest | InList | InQuery | AllOf | AnyOf | Negation */ }
type Comparison struct { Operand Operand; Operator Operator; Value Value }
type NullTest struct { Operand Operand; Negated bool }
type InList struct { Operand Operand; Values []Value }
type InQuery struct { Operand Operand; Query ReadStatement }
type AllOf struct { Members []Condition }
type AnyOf struct { Members []Condition }
type Negation struct { Member Condition }
type Source struct { Entity Word; Alias *Word }
type Join struct { Source Source; Left Word; Right Word }
type QuotedLabel struct { Label Text }
type SortKey interface{ /* Word | Aggregate | QuotedLabel */ }
type OrderKey struct { Key SortKey; Descending bool }
type Statement interface{ /* ReadStatement | DescribeStatement | InsertStatement | UpdateStatement | DeleteStatement */ }
type ReadStatement struct { Items []SelectItem; Distinct bool; Source Source; Join *Join; Where Condition; GroupBy []Word; Having Condition; OrderBy []OrderKey; Limit *uint32 }
type DescribeStatement struct { Entity *Word }
type Assignment struct { Field Word; Value Value }
type InsertStatement struct { Entity Word; Columns []Word; Values []Value }
type UpdateStatement struct { Entity Word; Assignments []Assignment; Guards []Assignment }
type DeleteStatement struct { Entity Word; Guards []Assignment }
```

The list is the list of hints section 12, name for name. It was checked
against `go doc -short .`.

- Change against Version 0.7.0: the second result of `ParseStatement` is
  `error` instead of `*AqlError`. For a statement that cannot be read its
  value is an `*AqlError`; for a correct statement it is the nil
  interface (every success path writes `return st, nil`). A caller gets
  the kind and the message with `errors.As`. No other name or signature
  changed. This is the change that the spec Version 0.7.1 and its hints
  ask for; the template rule "removals or renames require a spec Version
  increment" is met by the Version move.
- The marker methods of the closed interfaces (`isValue`, `isStatement`,
  and so on) are not exported.

Exported by the generated parser file `grammar.go`, and **outside the
public interface** (hints section 12). These 29 names start with `YY`:

- constants: `YYERRORSYMBOL`, `YYFALLBACK`, `YYNOCODE`, `YYNRULE`,
  `YYNRULE_WITH_ACTION`, `YYNSTATE`, `YYNTOKEN`, `YYSTACKDEPTH`,
  `YYWILDCARD`, `YY_ACCEPT_ACTION`, `YY_ACTTAB_COUNT`, `YY_ERROR_ACTION`,
  `YY_MAX_DSTRCTR`, `YY_MAX_REDUCE`, `YY_MAX_SHIFT`, `YY_MAX_SHIFTREDUCE`,
  `YY_MIN_DSTRCTR`, `YY_MIN_REDUCE`, `YY_MIN_SHIFTREDUCE`, `YY_NO_ACTION`,
  `YY_REDUCE_COUNT`, `YY_REDUCE_MAX`, `YY_REDUCE_MIN`, `YY_SHIFT_COUNT`,
  `YY_SHIFT_MAX`, `YY_SHIFT_MIN`
- types: `YYACTIONTYPE`, `YYCODETYPE`, `YYMINORTYPE`

A consumer must not use them. They come from the lemongrass template and
can change with it.

## Specification ambiguities encountered

Each item names its bundle and the text that was ambiguous. Each one is
input for the pcd-spec change mode.

Answered by Version 0.7.1 (items of the 0.7.0 report):

- Item 3 (cut before the period of the message): syntax-messages step 2
  now says "This rule looks at the complete message", and the EXAMPLE
  cut_field_before_the_period_of_the_message pins it. The code already did
  this.
- Item 4 (WORD followed by LPAREN): parse-statement step 7 now says "White
  space between the two tokens changes nothing", with the EXAMPLES
  call_with_white_space_before_the_parenthesis and
  unknown_function_after_white_space.
- Item 6 (empty label): the reading rules now say "A TEXT with an empty
  content gives an empty label, which is not the same as no label", with
  the EXAMPLE empty_label.
- Item 7 (Go names of the interface): hints section 12 now fixes them.

Still open from the 0.7.0 report, not re-examined in this incremental run
(tokenize and classify-failure bundles were not read): item 1 (Unicode
tables of Go and of re2c for the apostrophe check), item 2 (white space of
`<where>`; syntax-messages now says "White space in `<where>` and in
`<apostrophe hint>` is the class `space` of tokenize", which answers it),
item 5 (R29 unreachable).

New in this run:

1. **parse-statement, step 5a: "A WORD whose next token is LPAREN".** Step
   7 now says white space changes nothing; step 5a does not repeat it.
   "next token" already implies it, so this is no defect, but the two
   steps read differently. Proposed spec text for 5a: "…whose next token
   is LPAREN, with or without white space between them".
2. **UPGRADE.md, "What to change" item 3 and "What stays".** The brief
   says that only the helpers `parseRead` and `parseWrite` change and
   that the existing tests stay apart from the head comment. That is not
   enough to compile: the helpers `accept` and `expectError` in
   `helpers_test.go`, and eight call sites in `invariants_test.go` (4) and
   `syntax_messages_test.go` (4), call
   `aql.ParseStatement` and read `err.Kind` and `err.Message` from the
   second result. See "Rules that could not be implemented exactly as
   written". Proposed brief text: "All test code that reads the second
   result of `ParseStatement` goes through one helper that gives an
   `*aql.AqlError` with `errors.As`; the assertions stay."
3. **UPGRADE.md, "What stays": `types.go` apart from the head comment.**
   The package doc comment in `types.go` still says "It returns the
   Statement, or an *AqlError …". With the result `error` that is loose
   (the value is an `*AqlError`, the type is `error`). It was left as the
   brief says. Proposed brief or hints text: allow the package comment of
   `types.go` to say "or an error whose value is an *AqlError".

## Rules that could not be implemented exactly as written

- **Spec hash in every artifact.** Two files cannot carry the head
  comment:
  - `tokens.re`: the hints say to copy it byte for byte, and
    `check-spec.sh` compares it with `cmp`.
  - `check-spec.sh`: the hints say to write it "as it stands".
  The prompt's hash invariant and the hints conflict here, and the hints
  were followed. Proposed hints text: "tokens.re and check-spec.sh carry
  no head comment; the hash is carried by lexer.re, which includes
  tokens.re."
- **The generated files.** `lexer.go` and `grammar.go` have the hash
  comment, because lexer.re and grammar.y carry it. The comment is not on
  the first line: the first line is the tool's "Code generated" line.
- **DEB layout.** The hints put `debian/` in `go/aql/`, and its `rules`
  work from the top of the dist tarball. `dpkg-buildpackage` expects
  `debian/` at the root of the source tree, so the packager must copy
  `go/aql/debian/` to the root of the unpacked tarball. Proposed hints
  text that states this step, or a `dist` target that adds `debian/` at
  the top.
- **Package names and install path.** The template and the hints do not
  name them. I chose these:
  - RPM `golang-github-mge1512-aql-devel`; DEB
    `golang-github-mge1512-aql-dev`.
  - Install path `/usr/share/gocode/src/<import path>`.
  The maintainer should confirm them against the conventions of the
  build service.
- **Scope of the upgrade brief (this run).** To keep the suite compiling
  with the result `error`, more test code changed than the brief lists:
  - `helpers_test.go`: `accept` and `expectError` call the new helper
    `parseWith` instead of `aql.ParseStatement`. `parseRead` and
    `parseWrite` call it too, as the brief says.
  - `invariants_test.go` and `syntax_messages_test.go`: every call
    `aql.ParseStatement(` became `parseWith(` with the same arguments.
  No assertion, fixture or expected value changed. `parseWith` uses
  `errors.As`. When the second result is not nil but is no `*AqlError`,
  or is a nil `*AqlError` inside a non-nil `error`, it gives an error of
  the kind `not-an-AqlError`, so every kind check fails loudly instead of
  hiding the typed-nil hazard.

## Compile gate

`make build && make test` from a clean checkout passed. The checkout was
the `make dist` tarball `libaql-0.7.1.tar.gz`, unpacked in a scratch
directory (with `GOFLAGS=-count=1`) and removed afterwards. It passed in
the worktree too.

- `check-tools`: lemongrass 0.1.1 and re2c 4.6 matched the pins.
- `check-generated`: `grammar.go` and `lexer.go` are byte-identical to
  fresh tool output.
- `check-spec`: "the token table and the grammar are those of the
  specification", against the 0.7.1 specification.
- `go build ./...` and `go test ./...` passed.
- `go vet ./...` is clean.
- `gofmt -l` on the hand-written sources and the tests lists nothing.
- The messages are compared as whole strings, so every message
  comparison is byte-exact.

## Test results — translator suite

`go test -count=1 -v ./independent_tests/...`: 66 top-level tests passed,
with 118 subtests. 0 failed and 0 were skipped. No test uses a live
service, the filesystem or the network.

| File | Tests (all PASS) |
|---|---|
| tokenize_test.go | TestTextsWithQuotesInside, TestKeywordsInSmallLetters, TestNumbersAndADateWithoutQuotes, TestStatementAboveTheTokenLimit, TestTokenLimitBoundary, TestTextThatIsNotClosed, TestDoubleQuotedTextThatIsNotClosed, TestCharacterWithoutARow, TestCharacterWithoutARowAfterWideCharacters, TestNumberFollowedByLetters, TestDateFollowedByLetters, TestKeywordOnlyWithLettersAToZ, TestWhiteSpaceAndEscapes, TestNumberKeepsEveryDigit, TestLettersAndSpacesOfOtherScripts, TestLineBreakInsideText |
| parse_statement_test.go | TestReadStatementWithEveryClause, TestSelectIsImplied, TestJoinOfTwoEntities, TestSubqueryAfterIn, TestMatchCondition, TestBetweenAndNullAreRewritten, TestNotBeforeInAndBeforeACondition, TestParenthesesKeepTheirGroup, TestAggregatesWithDistinctAndLabel, **TestCallWithWhiteSpaceBeforeTheParenthesis**, **TestEmptyLabel**, TestWriteStatements, TestDescribeStatements, TestSecondReadingTakesTheApostrophe, TestStrictReadingIsKept, TestStatementAtTheTokenLimit, TestStatementAboveTheLengthLimit, TestLengthLimitBoundary, TestTextThatIsNotValid, TestTextThatIsNotValidComesFirst, TestStatementWithoutAKind, TestWriteStatementWithTheReadSet, TestReadStatementWithTheWriteSet, TestUnknownFunction, **TestUnknownFunctionAfterWhiteSpace**, **TestCorrectStatementGivesTheNilInterface**, TestSecondReadingFailsToo, TestNestingAboveTheLimit, TestNestingLimitBoundary, TestGroupByAndInListWithNull, TestLabels, TestKindFromAWordWithParenthesis |
| classify_failure_test.go | TestClassifyFailureReadTable (35 subtests), TestClassifyFailureDescribeTable (4), TestClassifyFailureWriteTable (23) |
| check_forms_test.go | TestCheckFormsRead (23 subtests), TestCheckFormsBoundaries, TestCheckFormsWrite (18 subtests), TestWriteGuards |
| syntax_messages_test.go | TestSyntaxMessagesRead (13 subtests, new: **cut_field_before_the_period_of_the_message**), TestSyntaxMessagesWrite (2), TestMessagesFollowTheGuide, TestNoMessageRepeatsMoreThanMaxEcho |
| invariants_test.go | TestStatementOrErrorForEveryText (4000 generated texts × 2 sets, determinism), TestConcurrentCallsAgree, TestTextAfterACompleteStatement, TestExamplesOfMessagesAreAccepted, TestFailingTokenDoesNotDependOnLaterTokens, TestReadSetAndWriteSet, TestLimits |

New tests are in bold. TestCorrectStatementGivesTheNilInterface failed
against the 0.7.0 code (typed nil inside `error`) and passes now; that run
is the evidence that the test can fail.

## Test results — test-author suite

not applicable — no test-author input.

## Test Refinements

Rows up to the gofmt row are from the 0.7.0 run. The rows after it are from
this incremental run.

| Test | Result before | Action | Rationale |
|---|---|---|---|
| TestTokenLimitBoundary | not run | test edited | I miscounted the tokens of the fixture. With 496 values the statement has exactly MaxTokens tokens (tokenize step 4); the fixture with `;` has 1001 tokens |
| TestWhiteSpaceAndEscapes | not run | test edited | `a=1AND` is the row bad_num (tokenize, rows table and step 3c), not a NUMBER followed by AND; the accepted fixture now has a space |
| TestClassifyFailureReadTable/R18, R29 | not run | test edited | The position of `p.b` was miscounted (48, not 46). The planned R29 fixture actually matches R28 (WORD can come next, classify-failure read table), so it was renamed R28_after_the_equals_of_on |
| TestClassifyFailureWriteTable/X08_update, X17, X19 | not run | test edited | The excerpt is cut at ExcerptLength = 24 characters (syntax-messages `<where>`). `INSERT INTO tickets ()` matches X17, not X19; a new X19 fixture uses `IS` followed by a text |
| TestTextAfterACompleteStatement | not run | test edited | The tail ` x` is a valid alias or DESCRIBE entity (grammar: `source ::= WORD WORD`, `describe ::= DESCRIBE WORD`), so it was removed from the tails |
| invariants_test.go, parse_statement_test.go | passed | test edited | `gofmt -w` only: comment alignment. A doc comment with `''` was reworded, because gofmt turned it into a typographic quote. No assertion changed |
| helpers_test.go: parseRead, parseWrite, accept, expectError | not run (this run) | interface rebind | ParseStatement returns `error` (hints section 12). The helpers take it through `parseWith` with `errors.As`; no assertion changed. Written before the code change |
| invariants_test.go, syntax_messages_test.go: calls of ParseStatement | not run (this run) | interface rebind | Same reason; `aql.ParseStatement(` → `parseWith(`, same arguments, no assertion changed. Outside the brief's list, see "Rules that could not be implemented exactly as written" |
| TestCallWithWhiteSpaceBeforeTheParenthesis | not run (this run) | test edited | A second case with tab and line break before `(` was removed before the first run: it rests on the class `space` of tokenize, whose bundle this incremental run did not read |
| TestCorrectStatementGivesTheNilInterface | failed (0.7.0 code) | code fixed | `ParseStatement` returned a nil `*AqlError` as its second result; hints section 12 asks for the nil interface |
| all others | passed | none | — |

## Per-EXAMPLE confidence

Every EXAMPLE has a named test that passes without a live service, and
Tests-First-Compliance is yes. The prompt's own definitions conflict on
this case. "High" says "and, if present, the test-author suite", so High
does not need a test-author suite. "Medium" lists "test-author tests are
absent". This run had no test-author, so I used the more conservative
reading, **Medium**, for all EXAMPLES.

| EXAMPLE | Confidence | Verification method | Unverified claims |
|---|---|---|---|
| texts_with_quotes_inside | Medium | TestTextsWithQuotesInside | none |
| keywords_in_small_letters | Medium | TestKeywordsInSmallLetters | none |
| numbers_and_a_date_without_quotes | Medium | TestNumbersAndADateWithoutQuotes | none |
| statement_above_the_token_limit | Medium | TestStatementAboveTheTokenLimit | none |
| text_that_is_not_closed | Medium | TestTextThatIsNotClosed | none |
| character_without_a_row | Medium | TestCharacterWithoutARow | none |
| number_followed_by_letters | Medium | TestNumberFollowedByLetters | none |
| read_statement_with_every_clause | Medium | TestReadStatementWithEveryClause | none |
| select_is_implied | Medium | TestSelectIsImplied | none |
| join_of_two_entities | Medium | TestJoinOfTwoEntities | none |
| subquery_after_in | Medium | TestSubqueryAfterIn | none |
| match_condition | Medium | TestMatchCondition | none |
| between_and_null_are_rewritten | Medium | TestBetweenAndNullAreRewritten | none |
| not_before_in_and_before_a_condition | Medium | TestNotBeforeInAndBeforeACondition | none |
| parentheses_keep_their_group | Medium | TestParenthesesKeepTheirGroup | none |
| aggregates_with_distinct_and_label | Medium | TestAggregatesWithDistinctAndLabel | none |
| call_with_white_space_before_the_parenthesis | Medium | TestCallWithWhiteSpaceBeforeTheParenthesis | none |
| empty_label | Medium | TestEmptyLabel | none |
| write_statements | Medium | TestWriteStatements | none |
| describe_statements | Medium | TestDescribeStatements | none |
| second_reading_takes_the_apostrophe | Medium | TestSecondReadingTakesTheApostrophe | none |
| strict_reading_is_kept | Medium | TestStrictReadingIsKept | "no second reading is made" is shown only through the result, because the reading order is not visible from outside |
| statement_at_the_token_limit | Medium | TestStatementAtTheTokenLimit | none |
| statement_above_the_length_limit | Medium | TestStatementAboveTheLengthLimit | none |
| text_that_is_not_valid | Medium | TestTextThatIsNotValid | none |
| statement_without_a_kind | Medium | TestStatementWithoutAKind | none |
| write_statement_with_the_read_set | Medium | TestWriteStatementWithTheReadSet | none |
| read_statement_with_the_write_set | Medium | TestReadStatementWithTheWriteSet | none |
| unknown_function | Medium | TestUnknownFunction | none |
| unknown_function_after_white_space | Medium | TestUnknownFunctionAfterWhiteSpace | none |
| second_reading_fails_too | Medium | TestSecondReadingFailsToo | none |
| nesting_above_the_limit | Medium | TestNestingAboveTheLimit | none |
| from_is_missing | Medium | TestClassifyFailureReadTable/from_is_missing | none |
| entity_is_missing | Medium | TestClassifyFailureReadTable/entity_is_missing | none |
| text_without_quotes | Medium | TestClassifyFailureReadTable/text_without_quotes | none |
| is_without_null | Medium | TestClassifyFailureReadTable/is_without_null | none |
| left_join_is_refused | Medium | TestClassifyFailureReadTable/left_join_is_refused | none |
| second_join_is_refused | Medium | TestClassifyFailureReadTable/second_join_is_refused | none |
| offset_is_refused | Medium | TestClassifyFailureReadTable/offset_is_refused | none |
| limit_with_two_numbers | Medium | TestClassifyFailureReadTable/limit_with_two_numbers | none |
| subquery_as_a_value | Medium | TestClassifyFailureReadTable/subquery_as_a_value | none |
| clauses_in_another_order | Medium | TestClassifyFailureReadTable/clauses_in_another_order | none |
| field_without_a_comparison | Medium | TestClassifyFailureReadTable/field_without_a_comparison | none |
| between_without_and | Medium | TestClassifyFailureReadTable/between_without_and | none |
| join_without_on | Medium | TestClassifyFailureReadTable/join_without_on | none |
| parenthesis_that_is_not_closed | Medium | TestClassifyFailureReadTable/parenthesis_that_is_not_closed | none |
| count_without_an_argument | Medium | TestClassifyFailureReadTable/count_without_an_argument | none |
| second_statement_after_the_first | Medium | TestClassifyFailureReadTable/second_statement_after_the_first | none |
| describe_with_more_text | Medium | TestClassifyFailureDescribeTable/describe_with_more_text | none |
| describe_with_a_text | Medium | TestClassifyFailureDescribeTable/describe_with_a_text | none |
| insert_without_into | Medium | TestClassifyFailureWriteTable/insert_without_into | none |
| insert_without_field_names | Medium | TestClassifyFailureWriteTable/insert_without_field_names | none |
| insert_with_two_rows | Medium | TestClassifyFailureWriteTable/insert_with_two_rows | none |
| update_without_where | Medium | TestClassifyFailureWriteTable/update_without_where | none |
| update_with_an_expression | Medium | TestClassifyFailureWriteTable/update_with_an_expression | none |
| delete_with_an_alias | Medium | TestClassifyFailureWriteTable/delete_with_an_alias | none |
| text_after_a_write_statement | Medium | TestClassifyFailureWriteTable/text_after_a_write_statement | none |
| value_without_quotes_in_insert | Medium | TestClassifyFailureWriteTable/value_without_quotes_in_insert | none |
| like_pattern_above_the_limit | Medium | TestCheckFormsRead/like_pattern_above_the_limit | none |
| aggregate_in_where | Medium | TestCheckFormsRead/aggregate_in_where | none |
| subquery_inside_a_subquery | Medium | TestCheckFormsRead/subquery_inside_a_subquery | none |
| subquery_with_two_items | Medium | TestCheckFormsRead/subquery_with_two_items | none |
| star_inside_sum | Medium | TestCheckFormsRead/star_inside_sum | none |
| limit_that_is_not_whole | Medium | TestCheckFormsRead/limit_that_is_not_whole | none |
| number_is_read_as_written | Medium | TestCheckFormsRead/number_is_read_as_written | none |
| count_of_a_number_is_read_as_written | Medium | TestCheckFormsRead/count_of_a_number_is_read_as_written | none |
| null_after_an_ordering_operator | Medium | TestCheckFormsRead/null_after_an_ordering_operator | none |
| null_as_a_written_value | Medium | TestCheckFormsWrite/null_as_a_written_value | none |
| columns_and_values_differ | Medium | TestCheckFormsWrite/columns_and_values_differ | none |
| or_in_the_where_of_a_write_statement | Medium | TestCheckFormsWrite/or_in_the_where_of_a_write_statement | none |
| other_comparison_in_a_guard | Medium | TestCheckFormsWrite/other_comparison_in_a_guard | none |
| long_word_is_cut | Medium | TestSyntaxMessagesRead/long_word_is_cut | none |
| long_function_name_is_cut | Medium | TestSyntaxMessagesRead/long_function_name_is_cut | none |
| cut_field_before_the_period_of_the_message | Medium | TestSyntaxMessagesRead/cut_field_before_the_period_of_the_message | none |
| function_name_with_another_letter | Medium | TestSyntaxMessagesRead/function_name_with_another_letter | none |
| apostrophe_hint_in_a_message | Medium | TestSyntaxMessagesWrite/apostrophe_hint_in_a_message | none |

Some INVARIANTS are tagged `[implementation]`. Each is verified by the
build, not by a Go test:

- No conflict in the grammar: the lemongrass exit status, which the
  `generate` and `check-generated` targets use.
- The patterns and rules match the specification: `check-spec`.
- There is no hand-written scanner or parser: code review. There is no
  `regexp` import, and the only callers of `lexStrict`, `lexLenient` and
  `aqlParse` are `tokenize` and `runParser`/`canComeNext`.
- "Step 1 keeps no copy": code review. The two checks call only
  `utf8.ValidString` and `utf8.RuneCountInString`, and the S21 and L01
  messages are built without the statement text.

The POSTCONDITION "no method reads or writes a file, makes a network call
or reads an environment variable" is verified by code review. The package
imports only `strconv`, `strings`, `unicode` and `unicode/utf8`, and the
generated files import nothing.

## Closing guard

At the end of the session `pcd-slice check` was run again on the same
specification and hints. The result was "clean", exit 0, so the sources
did not move during the session and no artifact is suspect.

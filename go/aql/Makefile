# generated from spec: libaql.spec.md sha256:646f63f396b127558567d5d1585201feb780a75f3637006b248a919068fa5e65
#
# Makefile of libaql for Go. The library has no binary: build compiles the
# package, test runs the tests, dist writes the release source tarball.

SPEC_SHA256 = 646f63f396b127558567d5d1585201feb780a75f3637006b248a919068fa5e65
VERSION    := $(shell cat VERSION)

# Tools of the build and their pinned versions.
LEMONGRASS          ?= lemongrass
LEMONGRASS_TEMPLATE ?= /usr/share/lemongrass/lempar.go
LEMONGRASS_VERSION   = 0.1.1
RE2C                ?= re2c
RE2C_VERSION         = 4.6
SPEC                ?= ../../specification/libaql.spec.md
GO                  ?= go

LEMONGRASS_FLAGS = -q -l -T$(LEMONGRASS_TEMPLATE)
RE2C_FLAGS       = --lang go -8 -i --no-generation-date

.PHONY: all generate check-tools check-generated check-spec build test clean

all: build

# The tools must have the pinned versions.
check-tools:
	@test "$$($(LEMONGRASS) -x | sed -n 's/^lemongrass version //p')" = "$(LEMONGRASS_VERSION)" || \
	  { echo "check-tools: lemongrass $(LEMONGRASS_VERSION) is needed" >&2; exit 1; }
	@test "$$($(RE2C) --version)" = "re2c $(RE2C_VERSION)" || \
	  { echo "check-tools: re2c $(RE2C_VERSION) is needed" >&2; exit 1; }

# Writes grammar.go and lexer.go again. Run it after a change of grammar.y,
# lexer.re or tokens.re, and commit the result.
generate: check-tools
	$(LEMONGRASS) $(LEMONGRASS_FLAGS) grammar.y
	$(RE2C) $(RE2C_FLAGS) lexer.re -o lexer.go
	chmod 644 lexer.go

# The generated files in this directory must be what the tools write now.
check-generated: check-tools
	@tmp=$$(mktemp -d) && \
	$(LEMONGRASS) $(LEMONGRASS_FLAGS) -d$$tmp grammar.y && \
	$(RE2C) $(RE2C_FLAGS) lexer.re -o $$tmp/lexer.go && \
	cmp grammar.go $$tmp/grammar.go && cmp lexer.go $$tmp/lexer.go; \
	status=$$?; rm -rf $$tmp; exit $$status

# The token table and the grammar must be those of the specification.
check-spec:
	@LEMONGRASS="$(LEMONGRASS)" sh check-spec.sh $(SPEC)

build: check-generated check-spec
	$(GO) build ./...

test: build
	$(GO) test ./...

clean:
	$(GO) clean ./...

.PHONY: doc dist

# The API reference from the documentation comments.
doc:
	$(GO) doc -all .

# The release source tarball. It keeps the layout of the repository:
# specification/libaql.spec.md and go/aql/, below libaql-VERSION/.
DIST_DIR ?= .
dist:
	tar -C ../.. --sort=name --owner=0 --group=0 --numeric-owner \
	  --mtime='@0' --transform 's,^,libaql-$(VERSION)/,' \
	  --exclude='*.tar.gz' \
	  -czf $(DIST_DIR)/libaql-$(VERSION).tar.gz \
	  specification/libaql.spec.md go/aql

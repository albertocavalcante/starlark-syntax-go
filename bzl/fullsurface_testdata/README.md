# Upstream full-surface tests

These fixtures are retained for provenance but are not compiled.
They exercise buildtools' formatter, high-level rewriter, and rule
APIs, which are deliberately outside this repository's syntax-only
scope.

The Copybara workflow imports only tests for the extracted lexer,
parser, quoting, AST checks, and walker. Keeping the unsupported
tests as `.go.txt` prevents future readers from mistaking them for
working package coverage while preserving their upstream context.

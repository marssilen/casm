# CASM Compiler Package Blueprint

How to add a new plugin package (`lexer.RegisterKeyword` +
`parser.Register*Parser` + `codegen.RegisterExprHandler`) without
reintroducing the two bugs found in `floatpkg`.

## Root causes, in one line each

1. **Deleting a keyword instead of giving it its own token type** made
   the parser try to recover the compound name (`"float32.set"`) out
   of a single token's `.Val`, which the lexer never produces.
2. **Two different naming conventions for the same string** — the
   parser built dotted names (`"float32.add"`), codegen matched
   underscored names (`"float32_add"`) — so nothing ever matched, and
   it failed silently (empty emit) instead of erroring.

Both are instances of the same failure class: **a value is constructed
in one place and re-derived/re-matched in another, with no shared
constant and no test forcing them to agree.** The blueprint below
exists to close that gap at each layer.

## Step 1 — Token registration

- If the new keyword is **only ever used as a prefix to a `.method(...)`
  call** (like `pointer.at`, `float32.add`): register it with
  `lexer.RegisterKeyword("name", TOK_NAME)` and give it its own
  `lexer.TokenType` constant. **Do not** `delete(lexer.Keywords, ...)`
  and fall back to matching on `TOK_IDENT` + `tok.Val` — the lexer
  never hands you the dotted compound as one token, so any match
  against a compound string (`"float32.add"`) on a single token will
  always be false.
- If the new keyword must **also** be usable as an ordinary type name
  in a type position (`stack float32 x;`) *and* as a builtin-call
  prefix (`float32.set(...)`), the dedicated-token-type approach still
  works: both `parseFloatType` and `parseFloatBuiltinExpr` just check
  the same `TOK_FLOATxx` type at their own entry point. Type parsing
  and statement/expr parsing are dispatched separately by the caller,
  so there's no ambiguity as long as neither parser partially consumes
  tokens before confirming a match (see Step 4).
- Pick a token constant value that doesn't collide with existing
  packages. Grep other plugin packages for their `const TOK_* = N`
  values before choosing a number.

## Step 2 — One name-construction function, shared by parser and codegen

The parser builds the dispatch name (e.g. `base + "." + method`). This
exact convention — separator character, casing, ordering — must be
enforced in exactly one place, not re-typed in codegen.

- Pick **dot** (`"float32.add"`) as the canonical separator for all
  future packages, matching the source syntax and `pointerpkg`.
  Never introduce underscore-separated names for this purpose again.
- In codegen, split the name with `strings.SplitN(name, ".", 2)` and
  switch on the resulting `method` string with `==`, not
  `strings.HasSuffix`/`HasPrefix` on the full name. Suffix matching
  on the whole name is what let `_print` silently and coincidentally
  work around `_print_precision`'s ordering in `floatpkg` — exact
  equality on the split method name removes that fragility.
- If a package will have many methods, consider a
  `var methodTable = map[string]func(...)` keyed on the exact method
  string, so adding a new builtin can't typo the switch case without
  a compile error (a map miss can `panic` explicitly; a missing
  `case` label just silently falls through).

## Step 3 — Fail loud, not quiet, on an unmatched name

Any codegen dispatch function must end with a `default: panic("unknown
<pkg> builtin: " + name)` (or equivalent hard error) rather than
falling through and emitting nothing. A silent no-op emit is exactly
the failure mode that made the float bug look like "compiles but
prints nothing" instead of an obvious build/runtime error. Apply the
same rule to the parser side: if a token type matches but the
following syntax doesn't, that's a real syntax error, not `false`
returned to let a worse error message surface downstream — return
`false` only when you haven't consumed anything yet (see Step 4).

## Step 4 — No partial token consumption on a failed match

`Register*Parser` callbacks must not advance the token cursor and
*then* return `false`. If a parser reads token N to decide "is this
mine?", checks token N+1, N+2, etc., and only fails after consuming
some of them, it corrupts the cursor for whichever parser is tried
next. `pointerpkg`/`floatpkg`-style prefix checks are safe here only
because the *first* token check (`TOK_POINTER`/`TOK_FLOATxx`) is an
unambiguous keyword that's never valid in any other prefix-parser's
grammar — so once that first check passes, committing to consume the
rest is fine. If a new package's leading token *isn't* exclusive to
it (e.g. reusing a `TOK_IDENT` some other parser might also want),
add explicit save/restore of the parser position before speculative
consumption, or restructure so the ambiguous case is resolved by
peeking without advancing.

## Step 5 — Verification checklist (no `go build` available in-session)

Since there's no Go toolchain in the sandbox, do these by inspection
every time a package is added or changed:

1. **Grep both directions.** For every string literal built by the
   parser (e.g. `base + "." + method`), grep codegen for how it's
   matched, and confirm the separator/casing agree byte-for-byte.
   Do the reverse too: grep the parser for every string codegen
   expects, confirm the parser can actually produce it.
2. **Trace one full example by hand**, token by token, through lexer
   → type/prefix/stmt parser → AST node → codegen emit, for at least
   one representative statement and one representative expression use
   of the new builtin (e.g. as a statement: `pkg.method(x);`; as a
   nested expression: `pkg.method(pkg.other(x, y))`).
3. **Check for `default:`/`panic` on every switch** added in Step 2/3.
   A switch with no default in dispatch code is a place a future typo
   can silently vanish again.
4. **Check the RegisterKeyword token constant doesn't collide** with
   another package's constant (grep `lexer.TokenType = ` across the
   repo).
5. **Confirm the new keyword's presence/absence doesn't break plain
   identifier use** elsewhere (e.g. a variable literally named `set`
   or `add` in an unrelated context) — only an issue if the new
   keyword is a full reserved word rather than scoped to
   `base.method` syntax, but worth a quick grep either way.
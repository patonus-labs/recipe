# 11. Documentation

Documentation is not an accessory to a Go library. It is the interface users
actually read: `pkg.go.dev`, `go doc`, the README, and the examples. A library
with a good API and bad docs is a library users cannot adopt confidently.

## Rules at a glance

- Write the package comment first. It is the search result, the `go doc`
  summary, and the first thing a user sees.
- Every exported identifier gets a doc comment that starts with its name and is
  a complete sentence.
- Document the contract, not the signature: zero value, nil, ownership,
  concurrency, errors, limits, side effects, and defaults.
- One package comment per package. `doc.go` is optional.
- Make every non-trivial example runnable, with a `// Output:` comment.
- Deprecate with a `// Deprecated:` paragraph and a replacement; never delete.
- Keep the README short and practical; link to the API reference instead of
  duplicating it.
- Write the changelog for users, not for commit history.

## 11.1 Doc comments are structured text

The Go doc comment specification is <https://go.dev/doc/comment>. The hard rules:

- A doc comment must immediately precede a top-level package, const, func, type,
  or var declaration, with no blank line. A blank line makes it an ordinary
  comment.
- `//go:` directives (`//go:build`, `//go:generate`, `//go:embed`, `//go:fix`)
  are not documentation; `gofmt` moves them to the end of the comment block.
- A build constraint goes before the package clause and is followed by a blank
  line, to distinguish it from the package comment.
- `Deprecated:` starts a paragraph anywhere in the comment. Tools and
  `pkg.go.dev` treat it specially.
- Notes use `MARKER(uid): body`, such as `BUG(name): ...`.
- An example's `// Output:` comment must be the last comment in the function
  body.

Since Go 1.19, `gofmt` canonicalizes doc comments: headings (`# Heading`), lists,
code blocks, and doc links are reformatted; link targets move to the end; text is
not re-wrapped. Run `gofmt` and inspect the result; do not hand-align docs.

Doc links use square brackets:

```go
// Package recipe extracts recipe data from HTML.
//
// Use [Scrape] for a byte slice or [ScrapeReader] for an [io.Reader].
// [Recipe] lists missing fields in [Recipe.Missing].
package recipe
```

## 11.2 Package documentation

Every package should have exactly one package comment. Multi-file packages put
it in one file; `go/doc` concatenates multiple package comments, producing
repeated or order-dependent docs. `doc.go` is a convention, not a requirement:
use it when the overview is long or no file is the obvious home.

A useful package comment answers:

- **What** does the package do, in one sentence?
- **Why** would someone use it, and what is the primary use case?
- **What does it not do?** State the non-goals to prevent misuse.
- **How do I start?** Point to the main type or function and an example.
- **Concurrency:** is the package safe for concurrent use? Which types?
- **Ownership:** who closes, frees, or mutates returned values?
- **Errors:** which sentinels/types matter, and how are they matched?
- **Stability:** is this v0 or v1? What is deprecated?
- **Limits:** maximum sizes, timeouts, or resource constraints.

```go
// Package recipe extracts recipe data from HTML.
//
// It is a parse-only library: callers provide UTF-8 HTML and an optional source
// URL. It does not fetch pages, render JavaScript, or manage cookies.
//
// # Concurrency
//
// Scrape and ScrapeReader are safe for concurrent use. A returned *Recipe is
// owned by the caller and may be modified.
//
// # Errors
//
// ErrInvalidURL, ErrUnsupportedSite, ErrNotFound, and ErrIncomplete are
// sentinel errors. Errors returned by Scrape wrap the relevant sentinel, so use
// errors.Is rather than ==.
package recipe
```

The first sentence is indexed by `pkg.go.dev` search. Write it for a user who has
never heard of the package.

## 11.3 Exported identifiers

A doc comment for an exported identifier should:

- Start with the identifier name: `// Client is ...`, `// Scrape extracts ...`.
- Be a complete sentence ending in a period.
- Say what the user needs to know, not how the implementation works.
- Document the zero value and nil behavior.
- Document ownership: who may mutate, who closes, whether the result aliases
  input.
- Document concurrency: "safe for concurrent use" or "must not be called
  concurrently."
- Document errors: sentinels, types, wrapping, and partial results.
- Document limits, defaults, and side effects.
- Use "reports whether" for booleans.

For a type, explain what an instance represents, not just the fields. For a
function, explain what it returns or does. Do not restate the signature.

```go
// Client fetches recipes over HTTP.
//
// A Client is safe for concurrent use. The zero value is not usable; call New.
// Close stops the client and waits for in-flight requests to finish.
type Client struct { /* ... */ }

// Fetch retrieves the recipe at url.
//
// It returns ErrNotFound if the page contains no recipe-shaped data, or a
// *HTTPError if the server responds with a non-2xx status. The returned Recipe
// is owned by the caller. Fetch does not retry automatically.
func (c *Client) Fetch(ctx context.Context, url string) (*Recipe, error)
```

Struct fields can have short end-of-line comments for non-obvious meanings.
Comment unexported names when their purpose is not obvious; the reader of the
implementation benefits too.

## 11.4 Examples

Examples are executable documentation and tests. The naming rules are in the
`testing` package docs:

| Name | Documents |
|---|---|
| `Example()` | The package |
| `ExampleFoo()` | Function, type, or variable `Foo` |
| `ExampleFoo_Bar()` | Method `Bar` of type `Foo` |
| `ExampleFoo_suffix()` | Another example for `Foo`; suffix starts lower-case |
| `Example_suffix()` | Another package example |

An example runs only when its last body comment is `// Output:` or
`// Unordered output:`. The comparison ignores leading and trailing space but is
otherwise line-exact. `// Unordered output:` matches any line order.

```go
func ExampleScrape() {
    r, err := recipe.Scrape([]byte(html), "https://example.com/recipe")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(r.Title)
    // Output: Example Recipe
}
```

An example without an output comment compiles but does not run
([Testable Examples in Go](https://go.dev/blog/examples)). That is useful for
network examples that cannot run in CI, but they rot; prefer a runnable example
with a local fixture.

Put examples in `_test.go` files. Use an external `foo_test` package for
examples you want to be playable on pkg.go.dev. `go test` runs output-bearing
examples; `go doc -ex` (Go 1.27) lists and prints them.

## 11.5 Deprecation

Deprecation is a paragraph:

```go
// NewClient returns a client using the default transport.
//
// Deprecated: use NewClientWithOptions. NewClient will be removed in v3.
func NewClient(addr string) (*Client, error)
```

Rules:

- Deprecate in a minor release, not a patch, unless the patch is a security fix.
- Ship the replacement before deprecating.
- State the replacement and the removal timeline.
- Keep the old API working; deprecation is not removal.
- Use `//go:fix inline` (Go 1.26+) when migration is mechanical, so `go fix`
  can rewrite callers.
- `pkg.go.dev` hides deprecated docs by default; staticcheck SA1019 warns at
  call sites.

Module-level deprecation is separate: a `// Deprecated:` comment on the `module`
line in `go.mod` says the module is superseded without breaking builds.

## 11.6 README

The README is GitHub's landing page and is rendered on `pkg.go.dev`. Keep it
short; the package docs are the API reference.

A practical structure:

1. **Name and one-sentence purpose.**
2. **Badges** (Go Reference, CI) if they are maintained.
3. **Install:** `go get example.com/module@latest`.
4. **Quick start:** one complete, runnable example.
5. **Compatibility:** minimum Go version, supported OS/arch, v0/v1 status.
6. **API:** a link to `pkg.go.dev`; do not duplicate the reference.
7. **Security:** how to report vulnerabilities privately.
8. **Contributing:** the commands to run and the standards to follow.
9. **Changelog:** a link to `CHANGELOG.md`.
10. **License:** the license name and a link.

````markdown
# example.com/widget

Widget is a small Go library for <one-sentence purpose>. It is designed for
<primary use case> and deliberately does not <non-goal>.

## Install

    go get example.com/widget@latest

Requires Go 1.27 or newer.

## Quick start

```go
w, err := widget.New(widget.WithName("demo"))
if err != nil {
    log.Fatal(err)
}
fmt.Println(w.Name())
```

## API

See <https://pkg.go.dev/example.com/widget>.

## Compatibility

v1 is stable on Go 1.27+. The `go` directive is the minimum supported toolchain;
raising it is a compatibility change and is noted in the changelog.

## Security

Report vulnerabilities privately via GitHub Security Advisories, not a public
issue.

## License

MIT. See [LICENSE](LICENSE).
````

## 11.7 Changelog

A changelog is for users, not a copy of `git log`. Keep a `CHANGELOG.md` with:

- Newest release first, `Unreleased` at the top.
- Sections: Added, Changed, Deprecated, Removed, Fixed, Security.
- User-visible changes, migration steps, and the minimum Go version.
- Links to issues or pull requests when useful.

Keep a Changelog is a community convention, not an official Go requirement.
What matters is that users can answer: "What changed, do I need to act, and
what broke?"

For a v0 library, say so. For a v1 library, call out any behavior change even if
the API is source-compatible. A changelog that only lists commits is not a
changelog.

## 11.8 Documentation review checklist

- [ ] Every package has exactly one package comment; it starts with "Package".
- [ ] The package comment says what the package does, what it does not do, and
      how to start.
- [ ] Every exported identifier has a doc comment starting with its name.
- [ ] Doc comments document zero values, nil, ownership, concurrency, errors,
      limits, and side effects.
- [ ] The first sentence of the package comment works as a search summary.
- [ ] Deprecated identifiers use `// Deprecated:` and name the replacement.
- [ ] Every non-trivial entry point has a runnable example with output.
- [ ] The README covers install, quickstart, compatibility, security, and
      license.
- [ ] The changelog describes user-visible changes and migration.
- [ ] `go doc` and `pkg.go.dev` read well without the source.
- [ ] `gofmt` has canonicalized the doc comments; no stale headings or links.

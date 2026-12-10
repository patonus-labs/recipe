# Go library guidelines

Practical, version-aware guidelines for writing Go libraries that other people
depend on. The emphasis is on **public API design, compatibility, correctness,
documentation, and operational safety** — the things that make a library easy to
adopt and expensive to get wrong.

This is not a beginner's Go tutorial and not a guide to application
architecture. It assumes you can read Go and have some experience with modules.

## Version baseline

| Item | Value |
|---|---|
| Newest Go release | **Go 1.27** (2026-08-19); latest patch at time of writing: 1.27.5 (2026-12-08) |
| Officially supported releases | **Go 1.26 and Go 1.27** under the [release policy](https://go.dev/doc/devel/release#policy) |
| Minimum Go version in this repository | `go 1.26.0` (`go.mod`) |
| Research cut-off | 2026-12-09 |

Every feature discussed in this series names the Go version that introduced it.
Modern Go is not the same language it was in 2015: loop variables are
per-iteration, generics and iterators exist, `log/slog` is the standard logging
API, errors support `Is`/`As`/`AsType`/`Join`, and Go 1.27 ships generic methods
and `encoding/json/v2`. Advice that ignores those changes is called out.

A library does not have to target 1.27. Raising the `go` line in `go.mod` raises
the minimum toolchain your users need, so it is a compatibility decision. See
[Compatibility and releases](03-compatibility.md) for how to choose a minimum.

## The chapters

| # | Chapter | What it answers |
|---|---|---|
| 1 | [Principles](01-principles.md) | What are we optimizing for? The durable design values behind the rules. |
| 2 | [API design](02-api-design.md) | Constructors, options, interfaces, ownership, context, generics in APIs. |
| 3 | [Compatibility and releases](03-compatibility.md) | Semver, modules, `go` and `toolchain` directives, v2, deprecation, release checks. |
| 4 | [Errors](04-errors.md) | Sentinels vs types, wrapping, `errors.Is`/`As`/`AsType`, panic policy, logging. |
| 5 | [Concurrency and context](05-concurrency.md) | Goroutine ownership, cancellation, channels vs mutexes, leak detection, `synctest`. |
| 6 | [Generics and iterators](06-generics.md) | When generics help, constraints as API, generic methods, `iter.Seq`. |
| 7 | [Modern Go reference](07-modern-go.md) | Every relevant change from Go 1.21 through 1.27, with adoption advice. |
| 8 | [Testing and fuzzing](08-testing.md) | Table tests, fuzzing, benchmarks, `synctest`, race detection, CI. |
| 9 | [Performance](09-performance.md) | Measurement, profiling, allocations, GC, PGO, memory retention. |
| 10 | [Security](10-security.md) | Safe defaults, input limits, filesystem and crypto safety, supply chain. |
| 11 | [Documentation](11-documentation.md) | Doc comments, package docs, examples, README, changelog. |
| 12 | [Project layout and tooling](12-project-layout.md) | Package boundaries, `internal`, generated code, formatting, lint, CI. |
| 13 | [Anti-patterns](13-anti-patterns.md) | Common library mistakes, why they hurt, and what to do instead. |
| 14 | [Review checklist](14-checklist.md) | A compact checklist for API, errors, concurrency, tests, security, release. |
| 15 | [Applying the guidelines to this repository](15-applying-to-recipe.md) | An optional worked example using `recipe`; observations, not code changes. |
| — | [Sources](SOURCES.md) | Annotated bibliography, tiers, and what each source is good for. |

Read [Principles](01-principles.md), [API design](02-api-design.md), and
[Compatibility and releases](03-compatibility.md) first. Use the
[checklist](14-checklist.md) during review, and the
[modern Go reference](07-modern-go.md) when deciding whether a newer feature is
worth adopting.

## How these guidelines were researched

The series was compiled from twelve parallel research workstreams. Each
workstream fetched primary sources, checked the Go version that introduced every
API, and recorded exact URLs. The findings were then synthesized into one voice
and cross-checked against the Go 1.27.4 toolchain.

Source weighting, highest first:

1. **Official Go documentation and source** — `go.dev/doc`, `go.dev/ref/spec`,
   `go.dev/ref/mod`, `go.dev/blog`, `pkg.go.dev` standard-library docs,
   `go.dev/wiki`, release notes, and the Go source tree.
2. **Google Go Style Guide** — official at Google, but not published by the Go
   team. Useful and detailed; some rules are specific to Google's monorepo.
3. **Maintainer and community material** — talks and posts by Go team members
   past and present, plus widely used community style guides. Clearly labeled
   when cited.
4. **Anecdotal experience** — used only where primary sources are silent.

Where official docs are silent, the text says so. Where community advice
conflicts with official guidance, official guidance wins and the conflict is
explained. Where community advice is simply outdated, [Anti-patterns](13-anti-patterns.md)
corrects it.

## Conventions used here

- **Do** — a rule with a strong default. Breaking it needs a reason.
- **Prefer** — the better default when there is no strong reason otherwise.
- **Consider** — a tradeoff worth evaluating; not a mandate.
- **Avoid** — a practice with known costs. There are exceptions, but they are
  rare and should be documented.
- Code blocks target Go 1.27 unless a comment says otherwise.
- `MUST`/`MUST NOT` are avoided because they imply a standards body. These are
  guidelines, not a specification.

Links to official sources are inline. A consolidated, annotated list is in
[Sources](SOURCES.md).

## Scope

In scope:

- Packages intended to be imported by other modules: SDKs, parsers, clients,
  frameworks, infrastructure libraries, internal platform libraries.
- Public API design and evolution.
- Documentation, testing, performance, and security as they affect library users.
- Module and release mechanics.

Out of scope:

- Application/service architecture, deployment, and operational runbooks.
- Framework-specific patterns (HTTP routers, ORMs, message queues) except where
  they illustrate a general library-design point.
- Exhaustive standard-library coverage. `go doc` is the reference.
- Style preferences with no observable effect on users. Use `gofmt`.

## Maintenance

Go ships a major release every six months. Revisit this series after each
release:

1. Read the release notes at <https://go.dev/doc/devel/release>.
2. Add new language and library features to [Modern Go](07-modern-go.md) with
   their minimum version and stability status.
3. Re-check deprecated APIs and security guidance.
4. Re-run the repository's checks: `make check`, `make test-race`, `make vuln`.

Corrections should cite a primary source and the Go version they apply to.

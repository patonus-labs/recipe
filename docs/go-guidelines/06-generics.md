# 6. Generics and iterators

Generics are stable, but they are not the default tool for every abstraction.
The Go team's guidance is conservative: add type parameters when you are writing
the same code for different types, not when an interface or a concrete type is
clearer. Iterators, added in Go 1.23, solve a different problem: streaming
sequences without materializing them.

This chapter covers both, with the API consequences that matter to library
authors.

## Rules at a glance

- Start concrete or interface-first. Add type parameters at the second real
  duplication, not the first.
- Use generics for containers and type-independent algorithms, not as a
  replacement for a one-method interface.
- Treat constraints as API: they define a type set and a set of allowed
  operations. Changing one can break callers.
- Prefer standard constraints (`cmp.Ordered`, `comparable`) and standard
  functions (`slices`, `maps`, `cmp`) over hand-rolled versions.
- Use `~` deliberately; it accepts named types and preserves the caller's type.
- Design the common call so type arguments are inferred; result-only parameters
  still need explicit arguments.
- Generic methods (Go 1.27) are for organization and fluent APIs. They cannot
  satisfy interfaces and are invisible to reflection.
- Use `iter.Seq`/`iter.Seq2` for lazy traversal; keep slice APIs and add `Seq`
  variants rather than replacing them.
- Clean up inside the iterator so early `break` and exhaustion both work.
- Document whether an iterator is single-use and how errors are observed.

## 6.1 Timeline and minimum versions

| Version | Change |
|---|---|
| 1.18 | Type parameters, `any`, `comparable`, `~`, union/type-set constraints, instantiation, argument inference |
| 1.20 | Interface types satisfy `comparable`; `==` on such a type parameter can panic at run time |
| 1.21 | Inference improvements; standard `slices`, `maps`, and `cmp` packages, including `cmp.Ordered` |
| 1.23 | Range-over-func, `iter.Seq`/`Seq2`, `iter.Pull`; iterator functions in `slices` and `maps`; generic alias preview |
| 1.24 | Generic type aliases generally available; `strings`/`bytes` iterator APIs |
| 1.25 | No language changes for generics |
| 1.26 | Self-referential constraints; `errors.AsType`; reflection iterators |
| 1.27 | Generic methods; generalized function type inference |

Minimums to remember: `iter.Seq` requires **Go 1.23**, generic aliases require
**Go 1.24**, self-referential constraints require **Go 1.26**, and generic
methods require **Go 1.27**.

## 6.2 When to use generics

The official test is simple:

> If you find yourself writing the exact same code multiple times, where the only
> difference between the copies is that the code uses different types, consider
> whether you can use a type parameter.
>
> — [When To Use Generics](https://go.dev/blog/when-generics)

That usually means containers and algorithms. It rarely means "replace this
interface." A function that only calls `Read` should take an `io.Reader`, not a
type parameter constrained to `io.Reader`; the interface is the abstraction and
the generic version adds ceremony without safety.

| Situation | Use generics? | Better choice |
|---|---|---|
| Container or data structure independent of element type | Yes | `Set[T]`, `Tree[T]`, `Cache[K,V]` |
| Algorithm over a slice, map, or channel with no element assumptions | Yes | Reuse `slices`/`maps` first |
| Identical method bodies for many types | Yes | Official `SliceFn[T]`-style example |
| Behavior differs by type | No | Interface; each type implements it |
| All you do is call one method | No | Interface parameter |
| Runtime dispatch, type switches, plugins | No | Interface or reflection |
| Types have no methods and behavior differs | No | Reflection (`encoding/json` is the model) |
| Only one concrete type is ever instantiated | No | Start concrete |
| Generic `Option[T]`, `Result[T]`, `Optional[T]`, repository, DSL | No | `(T, error)`, `(T, bool)`, or a domain type |
| Type parameter appears once and is unused in the body | No | Concrete type or `any` |
| You need interface satisfaction, mocks, or reflection | Avoid generic methods | Non-generic interface |

Generic code is not automatically faster. Replacing an interface **container**
with a type parameter can avoid boxing and type assertions because `T` is stored
directly. Replacing a method call with a type parameter generally is not faster;
the call still goes through the constraint interface. Benchmark against concrete
and interface versions before claiming a win.

## 6.3 Constraints are API

A constraint is an interface used as a meta-type. Its type set is the
intersection of its elements; a union is the union of its terms. An operation is
legal only if it is valid for every type in the set
([Go spec: General interfaces](https://go.dev/ref/spec#General_interfaces)).

```go
type Integer interface {
    ~int | ~int8 | ~int16 | ~int32 | ~int64 |
        ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func Sum[T Integer](xs []T) T {
    var total T
    for _, x := range xs {
        total += x
    }
    return total
}
```

Rules and consequences:

- **`any` is `interface{}`.** `comparable` is a constraint that admits strictly
  comparable types. It is not a guarantee of safe equality: since Go 1.20, an
  interface type satisfies `comparable`, and `==` can panic at run time if the
  dynamic values are not comparable.
- **`~T` means "all types whose underlying type is `T`."** `~int` accepts
  `type Celsius int`. `~MyInt` is illegal if `MyInt` is a defined type, and
  `~error` is illegal. Use `~` when you want named types and want to preserve the
  caller's type in results; use plain `T` when only the exact type is acceptable.
- **Methods must be explicitly declared in the constraint.** A union of two
  types that both happen to have `String()` does not allow `x.String()`; add
  `String() string` to the constraint. The same applies to field access.
- **A union cannot contain a type parameter.** Use an intersection for
  "int or string, and `String()`":
  `interface { ~int | ~string; String() string }`.
- **Exported constraints are API.** Users can name and embed them. Narrowing the
  type set rejects previously valid instantiations; widening it can remove
  operations that user code relied on. Treat the set and its methods as frozen.
- **Prefer a function parameter to a method constraint.** Requiring
  `Compare(T) int` forces callers to define methods on basic types; accepting
  `cmp func(T, T) int` lets them pass `cmp.Compare`. The standard library uses
  this pattern in `slices.SortFunc` and `slices.BinarySearchFunc`.
- **Export a constraint only when users must name it** (`cmp.Ordered`). Otherwise
  inline it. An unexported constraint with an unexported method effectively
  restricts instantiation to your own types.
- **Require only the operations you use.** `Contains[T comparable]` needs `==`;
  `Identity[T any]` needs nothing. Do not demand `io.ReadCloser` when `io.Reader`
  is enough.
- **Floats are not totally ordered.** `cmp.Ordered` allows `<`, but `cmp.Compare`
  defines a total order that places NaN before other values. If your algorithm
  needs a strict total order, use `cmp.Compare` rather than raw `<`.

## 6.4 Inference and API ergonomics

Go infers type arguments from function arguments and constraints. The `S ~[]E`
pattern lets `E` follow from `S`:

```go
func Clone[S ~[]E, E any](s S) S
```

Design the common call so it infers. Constructors that return only `T` cannot
infer `T` from arguments; callers must write `New[int](...)`. That is acceptable,
but document it and provide examples.

Inference timeline:

- **Go 1.18:** argument and constraint inference; explicit arguments are always
  allowed.
- **Go 1.21:** generic functions can be passed as arguments and used
  uninstantiated where inferable; method sets participate; untyped constants use
  operator rules. This enables `slices.SortFunc(xs, cmp.Compare)`.
- **Go 1.27:** function type inference applies wherever a generic function is
  assigned to or converted to a matching function type, including composite
  literals, conversions, and channel sends
  ([Go 1.27 release notes](https://go.dev/doc/go1.27#language)).

Partial instantiation is a **prefix**: `apply[[]int]` supplies the first type
parameter and infers the rest; `apply[]` is illegal. Parameter order is therefore
API design. Put the type parameter users must specify first, and the inferable
one later. Reordering exported type parameters is breaking.

Adding a type parameter to an existing function is breaking even if inferred
calls still compile: explicit instantiations and function values stop working.
Add a new function instead.

## 6.5 Generic types, functions, and methods

| Construct | Type parameters | Interface satisfaction | Reflection | Use |
|---|---|---|---|---|
| Generic type `Box[T]` | Fixed at instantiation; shared by methods | `Box[int]` can implement `Getter[int]` | Visible as an instantiated type | Element type is part of identity |
| Generic function `Map[T,U]` | Per call | The function cannot implement an interface | Visible as a function; uninstantiated form is not a value | Algorithms; keeps method sets small |
| Generic method `(Box[T]) Map[U]` (1.27) | Receiver plus method parameters | **Cannot** satisfy interfaces | **Not visible** (`NumMethod` is 0) | Fluent/chained APIs, namespace organization |

Before Go 1.27, methods could only use receiver type parameters, so library
authors wrote package-level helpers like `MapList[E,R](List[E], func(E) R)`.
Go 1.27 allows methods to declare their own type parameters, but the restrictions
are significant:

- **Interface methods cannot declare type parameters.** `interface{ M[T any](T) T }`
  is a compile error.
- **A generic method cannot implement a matching non-generic method.** A type
  with `M[T int|int64](T) T` does not satisfy `interface{ M(int) int }`.
- **Generic methods are absent from the reflective method set.** Code that uses
  reflection to discover methods will not see them.
- **A method cannot add a constraint to a receiver parameter.** If a method needs
  `==` on `T`, the type must declare `T comparable`, or the method must take an
  equality function.

The reason interface methods cannot be generic is structural: an interface value
must provide every method that any package might assert on, and a generic method
has unbounded instantiations. Go's ahead-of-time code generation cannot
enumerate them without boxing every call or adding a JIT. The Go team frames
generic methods as **organization**, not polymorphism
([Generic Methods](https://go.dev/blog/generic-methods)).

Practical rule: if users must mock, decorate, or dynamically dispatch your type,
provide a non-generic interface. Use generic methods as extras for fluent
convenience, not as the only useful surface.

## 6.6 Generic type aliases (Go 1.24)

An alias declaration may carry type parameters:

```go
type Set[T comparable] map[T]struct{}
type AnySet[T comparable] = Set[T]   // parameterized alias
type IntSet = Set[int]               // alias to an instantiation
```

The alias denotes the target exactly; it creates no new defined type, no new
methods, and no distinct identity. Generic aliases must be instantiated when
used (`var s AnySet` is invalid), cannot be receiver base types, and cannot have
methods.

Use them for:

- Re-exporting an internal generic type under a stable name.
- Migrating users between packages while preserving identity:
  `type OldSet[T comparable] = NewSet[T]`.
- Shortening a frequent instantiation: `type Handler = pkg.Handler[Request]`.
- Naming a constraint: `type SliceOf[T any] = interface{ ~[]T }`.

An alias promises identity. You cannot later turn it into a defined type, add
methods, or change the target without breaking users. If the type must evolve
independently, define a new type and pay the conversion cost. Exporting a generic
alias forces consumers onto **Go 1.24+**.

## 6.7 Self-referential constraints (Go 1.26)

Go 1.26 lifted the ban on a generic type referring to itself in its type
parameter list:

```go
type Adder[A Adder[A]] interface {
    Add(A) A
}

func Sum[A Adder[A]](x, y A) A { return x.Add(y) }
```

This enables F-bounded APIs: numeric or vector types whose operations return the
receiver type, fluent builders, and comparers. It is not inheritance. Promotion
does not help: embedding `MyInt` promotes `Add(MyInt) MyInt`, so a wrapper does
not satisfy `Adder[Wrapper]`. Pointer receivers matter, and there is no virtual
dispatch.

Use self-referential constraints only when the "self" relationship is the point.
Over-constraining to "self" forces wrappers and hurts inference. Mutually
recursive constraints (`A[T B[T]]` / `B[T A[T]]`) fail; keep the relationship
simple.

## 6.8 Iterators (Go 1.23)

Go 1.23 added range-over-func and the `iter` package:

```go
type Seq[V any]     func(yield func(V) bool)
type Seq2[K, V any] func(yield func(K, V) bool)
```

An iterator calls `yield` for each value and stops when `yield` returns `false`.
The loop body's `break`, `return`, or early termination causes `yield` to return
`false`; the iterator must stop and clean up. Calling `yield` again after it
returned `false` panics.

```go
type Set[E comparable] map[E]struct{}

// All returns an iterator over the elements of s.
func (s Set[E]) All() iter.Seq[E] {
    return func(yield func(E) bool) {
        for v := range s {
            if !yield(v) {
                return
            }
        }
    }
}

for v := range s.All() {
    if done(v) {
        break // the iterator stops
    }
}
```

### Naming and shape

- Use `iter.Seq`/`iter.Seq2` in signatures, not custom function types.
- Name the full traversal `All`; name other orders `Backward`, `Preorder`, and so
  on. The `iter` package documents this convention.
- Keep existing slice APIs and add `Seq` variants. `strings.SplitSeq` is the
  model: the old `Split` remains, and the new function streams.
- Materialize at the edge with `slices.Collect`, `slices.Sorted`, or
  `maps.Collect` when the caller needs indexing, length, or multiple passes.

### Cleanup and errors

Resource cleanup belongs **inside** the iterator, so it runs on exhaustion and
on early `break`:

```go
// Rows returns a single-use iterator over the query results.
// Drain it to observe a terminal error.
func (q *Query) Rows(ctx context.Context) iter.Seq2[Row, error] {
    return func(yield func(Row, error) bool) {
        rows, err := q.db.QueryContext(ctx, q.sql, q.args...)
        if err != nil {
            yield(Row{}, err)
            return
        }
        defer rows.Close() // runs on exhaustion and early break

        for rows.Next() {
            var r Row
            if err := rows.Scan(&r); err != nil {
                yield(Row{}, err)
                return
            }
            if !yield(r, nil) {
                return
            }
        }
        if err := rows.Err(); err != nil {
            yield(Row{}, err)
        }
    }
}
```

Error handling in iterators has no official prescription. `Seq2[V, error]` is a
community pattern; the standard library does not use it, because the happy path
is noisy and a caller who breaks early never sees the terminal error. If you use
it, document "drain to observe errors." Alternatives:

- `(T, error)` for one-shot operations.
- `func(yield func(V) bool) error` when an error must be returned but range
  syntax is not required.
- A callback that returns an error.

Never swallow errors or panic for expected failures. Never recover a panic from
`yield`; the runtime re-panics to preserve the call stack.

### Push and pull

Standard iterators are push-style. `iter.Pull` converts one to pull-style
(`next`, `stop`) for lookahead, parallel traversal, or non-range loops. Pull is
heavier and not concurrent-safe; callers must `defer stop()` if they do not
exhaust the sequence. Expose push iterators; let callers pull when they need to.

### Slice or iterator?

| Return | Choose when | Cost |
|---|---|---|
| `[]T` | Result is bounded/small; caller needs `len`, indexing, or multiple passes | Allocates; eager work |
| `iter.Seq[T]` | Lazy, streaming, large, or unbounded; early stop; adapters | Per-element call unless inlined; single-use/lifetime subtleties |
| Callback | Pre-1.23 API; callback must return an error; mutation by position | Not rangeable; less composable |

Do not wrap a slice in `iter.Seq` in a hot loop for no reason; it adds a call and
possibly an allocation. Use iterators at API boundaries where laziness or
streaming matters.

## 6.9 Performance

Go does not emit a separate copy of generic code for every type. It emits one
instantiation per **GC shape** (size, alignment, pointer layout; all pointer
types share a shape) and passes a **dictionary** with type descriptors and
itabs. Consequences:

- Named types with the same underlying type share code; `int` and `float64` do
  not.
- Method calls on a type parameter go through the constraint interface, so they
  are not devirtualized or inlined like concrete calls. Escape analysis is
  conservative.
- Code size and compile time grow with the number of shapes and type parameters.
- Recursive instantiation that cannot be monomorphized is rejected with an
  "instantiation cycle" error.

The documented performance benefit is for containers: `Tree[T]` stores `T`
directly instead of boxing it in an interface. Merely moving a method call behind
a type parameter is not a performance win. Benchmark with `-benchmem` against
concrete, interface, and `any` versions, using the types you actually ship
(value, pointer, large struct, interface).

Iterator cost is workload-dependent. The Go wiki says a range-over-func can
compile to the same code as a hand-written loop in principle, but the compiler
"may or may not" implement the full inlining chain in a given release. Measure
before assuming an iterator is free.

## 6.10 Testing generic code

- **Instantiate a matrix**: a builtin (`int`), a named type
  (`type Celsius float64`), a struct, a pointer, and — for `comparable` — an
  interface type (`any`) to exercise the Go 1.20 exception and possible panic.
- **Test functions cannot have type parameters.** `func TestX[T any](t *testing.T)`
  is illegal. Write a generic helper and concrete wrappers:
  `func TestInt(t *testing.T) { testSet(t, int(0)) }`.
- **Use compile-time assertions.** `var _ Iface = (*MyType)(nil)` is the standard
  idiom. For constraints, `func satisfies[T Constraint](T) {}` plus
  `var _ = satisfies[MyType]` works, but remember `any` satisfies `comparable`
  even though `==` can panic.
- **Fuzz targets cannot be generic.** Call a generic helper from a concrete fuzz
  target.
- **Test iterator contracts**: early `break` stops and cleans up; panic
  propagates; no `yield` after `false`; single-use behavior is documented;
  `iter.Pull` without `stop` is a caller bug.
- **Benchmark per type argument** with `b.Run`, `-benchmem`, and `B.Loop`.

## 6.11 Anti-patterns

| Anti-pattern | Failure | Better |
|---|---|---|
| `Option[T]`, `Result[T]`, `Optional[T]` | Emulates variant types Go deliberately omits; hides `errors.Is`/`As` and zero-value idioms | `(T, error)`, `(T, bool)`, documented `*T`, or a domain struct |
| Generic repository `Store[T]` | Operations are not uniform; the constraint collapses to `any` plus type switches | Concrete repositories or per-operation interfaces |
| Type parameter used once, ignored in the body | Equivalent to `any` but blocks `func(any)` assignment | Concrete type or `any` |
| Constraint leaks implementation | Requiring `io.ReadCloser` or a `Compare` method forces wrappers | Minimal constraint; function parameters |
| Over-generalized public API | Every parameter and constraint is a permanent compatibility and test commitment | Start concrete; add a generic API later |
| Emulating inheritance | No virtual dispatch; promoted methods bind statically | Interfaces for dynamic behavior; embedding for reuse only |
| Generic methods expected to satisfy interfaces | The compiler rejects it; mocks and reflection fail | Non-generic interface for the polymorphic surface |
| Iterator acquires resources eagerly | A caller who never ranges leaks | Acquire inside; `defer` close |
| `yield` retained or called after `false` | `iter` panics | Use only during the call; copy values |
| Recovering a `yield` panic | Runtime re-panics; masks bugs | Let it propagate; `defer` cleanup |
| `iter.Pull` without `stop` | Leaks the coroutine/resources | `defer stop()` |
| Wrapping slices in `iter.Seq` in hot loops | Adds a call/allocation boundary for no benefit | Direct `range`; iterators at API boundaries |

## 6.12 Checklist

- [ ] The generic version removes real duplication; an interface or concrete
      type would not be clearer.
- [ ] The common call infers its type arguments.
- [ ] Constraints require only the operations used and are exported only when
      users must name them.
- [ ] `~` is used intentionally, and named types are accepted where appropriate.
- [ ] `comparable` is not presented as safe equality for interface types.
- [ ] Generic methods are not the only way to satisfy the type's core protocol.
- [ ] Generic aliases are used only for migration, re-export, or opacity.
- [ ] Iterators use `iter.Seq`/`Seq2`, are named `All` for full traversal, and
      document single-use behavior.
- [ ] Cleanup runs on early `break` and exhaustion.
- [ ] The error contract for an iterator is documented, including whether the
      caller must drain it.
- [ ] Tests cover multiple instantiations, early break, panic, and cleanup.
- [ ] Performance claims are backed by benchmarks against concrete and interface
      versions.

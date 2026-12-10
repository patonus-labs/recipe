# 10. Security

A library that accepts bytes, paths, URLs, or network data is a security
boundary, whether or not it says so. Security is not a feature you add at the
end; it is a set of defaults, limits, and documented non-goals. This chapter
covers the threats a Go library author can actually control, and the places
where the standard library already provides the right primitive.

## Rules at a glance

- Treat the library boundary as a trust boundary; document it in a `# Security`
  section.
- Fail closed. Zero values and empty configs must mean the safe behavior, not
  "unlimited" or "verification disabled."
- Bound input size, nesting, element count, and output size. Resource
  exhaustion is a security issue.
- Use `http.MaxBytesReader` for request bodies, not a bare `io.LimitReader`.
- Use `os.Root` for path confinement; `filepath.Clean`, `IsLocal`, and
  `os.DirFS` are not sandboxes.
- Use `crypto/rand`, never `math/rand`, for secrets.
- Keep TLS defaults; never set `InsecureSkipVerify` on a caller's behalf.
- Set all HTTP server timeouts, header limits, and a body limit.
- Treat JSON v2 as the strict choice for new wire formats; gob is not hardened
  for adversarial input.
- Commit `go.sum`, keep the checksum database on, and run `govulncheck`.
- Redact secrets at the source; logging does not do it for you.
- Avoid `unsafe` and `//go:linkname` in libraries.

## 10.1 The library boundary is a trust boundary

The Go security policy covers the Go project, not your module. It defines
reporting, CVE handling, and a 90-day target for the Go project
([Go Security Policy](https://go.dev/security/policy)); your library needs its
own policy.

Threat modeling for a library starts with three questions:

1. **What input is untrusted?** Bytes from a network, files from a user, URLs,
   headers, environment variables, embedded data, or another service.
2. **What resources can an attacker exhaust?** CPU, memory, disk, file
   descriptors, goroutines, connections, or time.
3. **What is the impact of a failure?** A wrong answer, a crash, data loss, a
   path escape, a key leak, or a compromised host.

Document the answers in the package comment:

```go
// # Security
//
// Parse accepts untrusted bytes. It limits input to 1 MiB, nesting to 128
// levels, and output to 10,000 nodes. It does not fetch external entities or
// follow URLs. It is not a sandbox: callers must isolate the process if they
// need stronger guarantees.
```

The standard library is a good model. `encoding/gob` says it is not hardened for
adversarial input; `os.Root` lists its limits; `html/template` states its
security model. If your library has similar caveats, say so before a user
discovers them in production.

**Fail closed.** A zero value or empty config should mean the secure default:

- No timeout is not a safe default for a network server.
- An empty allowlist should deny, not allow everything.
- An empty `MinVersion` should use the library default, not TLS 1.0.
- A zero size limit should mean a small default, not unlimited.
- A verification option should default to on.

If insecure behavior is necessary, make it an explicit opt-in with a name that
says so, and document the risk.

## 10.2 Input and resource limits

Unbounded parsing of untrusted input is a denial-of-service vector. The Go
security team treats excessive CPU or memory use like a panic
([Security Decisions](https://go.dev/doc/security/decisions#quadratic)).

### Request bodies

Use `http.MaxBytesReader`:

```go
func handler(w http.ResponseWriter, r *http.Request) {
    r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MiB
    defer r.Body.Close()

    var req Request
    if err := jsonv2.UnmarshalRead(r.Body, &req,
        jsonv2.RejectUnknownMembers(true)); err != nil {
        http.Error(w, "invalid request", http.StatusBadRequest)
        return
    }
}
```

`MaxBytesReader` returns `*http.MaxBytesError` and closes the connection where
possible. `io.LimitReader` cannot distinguish truncation from EOF: a truncated
JSON document may look valid. If you use `LimitReader`, limit to `n+1` bytes and
reject if more than `n` arrived.

`Request.ParseForm` caps form bodies at 10 MB only if the body was not already
limited. `ParseMultipartForm(maxMemory)` bounds in-memory file parts, not the
total request.

### Depth, counts, numbers, compression

- **JSON nesting:** Go 1.27's `encoding/json` and `jsontext` cap nesting at
  10,000 to prevent stack exhaustion. That is too deep for most protocols and
  does not bound bytes, arrays, or maps. Enforce a lower application depth
  (32–128) with `jsontext.Decoder.StackDepth`.
- **Regular expressions:** Go's `regexp` is linear in input size, so there is no
  catastrophic backtracking. Large inputs still cost O(n), and
  attacker-controlled patterns can consume memory. Cap pattern length, input
  length, and match counts.
- **Numbers:** check `strconv` errors. `ParseInt` returns `ErrRange` and a
  clamped value on overflow; do not ignore the error. Check products like
  `width * height * 4` before allocating. Signed integer overflow is
  deterministic and does not panic, but the compiler is not allowed to assume it
  cannot happen.
- **Compression:** limit the **output**, not just the compressed input.
  `gzip.Reader.Multistream(false)` stops concatenated members but does not cap
  one member.
- **Images:** call `image.DecodeConfig` before `Decode`, and enforce a maximum
  width, height, and pixel count.

If your library has a grammar, expose limits as options with safe defaults, and
document what happens when a limit is hit (error, truncation, or skip).

## 10.3 Filesystem security

### `os.Root`

`os.Root` (Go 1.24) is the path-confinement primitive:

```go
root, err := os.OpenRoot(dir)
if err != nil {
    return err
}
defer root.Close()

f, err := root.Open(userPath) // rejects escapes from dir
```

It rejects paths whose components escape the root, including symlink targets
outside it; absolute symlinks are rejected. It follows symlinks within the root.
It is **not a sandbox**:

- It does not stop filesystem-boundary traversal, Linux bind mounts, `/proc`
  special files, or Unix device files.
- On Unix, `Chmod`/`Chown`/`Chtimes` have a TOCTOU race if the target is swapped
  for a symlink.
- On `GOOS=js`, symlink validation is TOCTOU-vulnerable.
- On Plan 9/js, a `Root` tracks a directory name rather than a descriptor across
  renames.

Use it for path confinement. If you need a sandbox, isolate the process
(container, VM, seccomp, or pledge).

### `os.DirFS` is not a boundary

`os.DirFS("/prefix").Open("file")` is essentially `os.Open("/prefix/file")`; a
symlink can point outside, and a relative root is affected by a later `Chdir`.
If an API accepts an `fs.FS` and claims containment, require `*os.Root` or
`Root.FS`, or state that you only validate path syntax.

```go
// Confined serving:
http.FileServerFS(root.FS())
```

### Lexical checks and TOCTOU

- `filepath.Clean` normalizes; it does not contain.
- `filepath.Join(root, name)` cleans `..` and can escape: `Join("/root", "../etc")`
  is `/etc`.
- `filepath.IsLocal` is lexical and ignores symlinks.
- `fs.ValidPath` allows backslash and colon as ordinary characters; filesystem
  implementations must never treat them as separators.
- `filepath.Localize` (Go 1.23) converts slash paths safely on the host.
- `os.Stat` followed by `os.Open` is a TOCTOU pair. Use `os.Root` or an
  `O_EXCL`/`O_NOFOLLOW`-style operation.

Validate early with `IsLocal`/`fs.ValidPath`, then access through `os.Root`.

### Permissions and atomic writes

- `os.OpenFile` applies `perm` only when creating, before umask. Opening an
  existing file does not tighten its mode. Use `0600` for secret-bearing files
  and `0700` for private directories; if a file may pre-exist, `Chmod` it or
  refuse it.
- `os.CreateTemp` creates `0600` before umask with a random suffix, but it is not
  an atomic-write API.
- On Unix, a durable replace is: temp file in the same directory with
  `O_EXCL`/`0600`, write, `Sync`, `Close`, `Rename`, optionally fsync the
  directory. `os.Rename` is atomic on Unix within a filesystem, not guaranteed on
  non-Unix.
- `os.Root` has no `CreateTemp`; generate a random name with `crypto/rand.Text`
  and use `Root.OpenFile` with `O_CREATE|O_EXCL`.

```go
func writeAtomic(root *os.Root, name string, data []byte) error {
    tmp := name + ".tmp-" + rand.Text()
    f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
    if err != nil {
        return err
    }
    defer func() {
        f.Close()
        root.Remove(tmp)
    }()

    if _, err := f.Write(data); err != nil {
        return err
    }
    if err := f.Sync(); err != nil {
        return err
    }
    if err := f.Close(); err != nil {
        return err
    }
    return root.Rename(tmp, name)
}
```

`embed.FS` is compile-time and immutable, but embedded bytes are extractable
from the binary. Never embed secrets.

## 10.4 Cryptography

### Randomness

- Use `crypto/rand`, never `math/rand` or `math/rand/v2`, for keys, tokens,
  nonces, salts, and anything security-sensitive.
- `crypto/rand.Read` fills the buffer and never returns an error; it crashes
  irrecoverably if the OS source fails.
- `crypto/rand.Text` (Go 1.24) returns a base32 token with at least 128 bits of
  entropy.
- Do not expose a seed or a `math/rand` source in a public API. Do not add a
  public randomness parameter just for tests; use
  `testing/cryptotest.SetGlobalRandom` in serial tests (Go 1.26+).
- Since Go 1.26, `ecdsa.GenerateKey`, `rsa.GenerateKey`, and
  `crypto/rand.Prime` ignore caller-provided readers.

### Constant time

`subtle.ConstantTimeCompare` returns 1 for equal slices and 0 otherwise. Timing
depends on length, not contents; unequal lengths return 0 immediately. Length is
therefore not hidden. Compare fixed-length values, or hash both to a fixed
length first.

`subtle.WithDataIndependentTiming` (Go 1.24) enables Arm64 `PSTATE.DIT`; it is a
no-op elsewhere and **does not make variable-time code constant-time**. Go 1.26
extends inheritance to goroutines and cgo calls. It is not a substitute for
constant-time coding.

### TLS and certificates

- `crypto/tls` defaults to TLS 1.2 minimum, TLS 1.3 maximum, and a safe cipher
  list. TLS 1.3 ciphers are not configurable.
- `InsecureSkipVerify` accepts any certificate and hostname; it is
  MITM-susceptible unless you provide custom verification.
- `VerifyPeerCertificate` is skipped on resumed connections;
  `VerifyConnection` is not.
- `Config.Clone` shares session ticket keys; clone carefully.
- Certificate verification does **not** include revocation. `x509.Certificate.Verify`
  explicitly says it does no revocation checking.
- Accept a `*tls.Config`, clone it, require `MinVersion >= TLS 1.2`, and never
  set `InsecureSkipVerify` on the caller's behalf.

### Post-quantum and FIPS

- `crypto/mlkem` (Go 1.24) implements ML-KEM (FIPS 203); ML-KEM-768 is the
  common choice.
- `crypto/hpke` (Go 1.26) implements HPKE (RFC 9180), including PQ hybrid KEMs.
- `crypto/mldsa` (Go 1.27) implements ML-DSA (FIPS 204); it is unavailable with
  FIPS module v1.0.0.
- TLS defaults to hybrid X25519MLKEM768 in Go 1.24 and adds more PQ schemes in
  1.26/1.27. Do not invent hybrid combiners; expose standard KEM/signature
  types, or accept `crypto.Encapsulator`/`crypto.Decapsulator`.
- FIPS 140-3 is a build/runtime mode: `GOFIPS140` and the `fips140` GODEBUG
  select it, and `crypto/fips140.Enabled` reports it.
  `GODEBUG=fips140=only` is explicitly not for production. Do not branch on FIPS
  mode to select a different protocol.

### Deprecated APIs and key handling

- `rsa.EncryptPKCS1v15`/`DecryptPKCS1v15` are deprecated as dangerous; use OAEP.
- `rsa.SignPKCS1v15` is not deprecated but is deterministic and weak for small
  message sets; prefer PSS.
- `ecdsa.PrivateKey.D` is deprecated because `big.Int` methods are unsuitable
  for cryptographic values.
- Direct `crypto/elliptic` use is deprecated beyond the curve values needed by
  `crypto/ecdsa`; use `crypto/ecdh` for ECDH.
- Prefer accepting `crypto.Signer`/`crypto.Decrypter` over concrete private keys,
  so callers can use HSMs.
- `rsa.GenerateKey` rejects keys below 1024 bits, but 1024 is a floor, not a
  recommendation.

## 10.5 Web and network security

### Servers

All four `net/http` server timeouts default to zero (no timeout):

```go
srv := &http.Server{
    ReadHeaderTimeout:   5 * time.Second,
    ReadTimeout:         15 * time.Second,
    WriteTimeout:        15 * time.Second,
    IdleTimeout:         60 * time.Second,
    MaxHeaderBytes:      64 << 10, // headers only
    MaxHeaderValueCount: 100,      // Go 1.27
    TLSConfig:           &tls.Config{MinVersion: tls.VersionTLS12},
}
```

- `ReadHeaderTimeout` is the main Slowloris defense.
- `ReadTimeout` covers the whole request, including the body.
- `WriteTimeout` covers response writes.
- `IdleTimeout` covers keep-alive idle time.
- `MaxHeaderBytes` defaults to 1 MiB and limits only headers.
- `MaxHeaderValueCount` (Go 1.27) defaults to 500. Comma-separated values in one
  line count once; multiple lines count separately.

### Clients, redirects, and SSRF

- `http.Client.Timeout` covers connection, redirects, and body; zero means no
  timeout. Always set a timeout or a context deadline.
- The zero `http.Transport` has no timeouts. Clone `http.DefaultTransport` to
  inherit dial, TLS, and response-header defaults.
- The default redirect policy stops after 10. Sensitive headers
  (`Authorization`, `WWW-Authenticate`, `Cookie`) are forwarded only to exact or
  subdomain matches of the original host. Cap redirects and revalidate
  scheme/host/port in `CheckRedirect`.
- `net/http` has **no SSRF protection**. A hostname can resolve to loopback,
  link-local (including `169.254.169.254`), private, or multicast addresses;
  redirects and DNS rebinding can change the destination.
  `netip.Addr.IsPrivate` explicitly warns it is not an access-control property.
- Validate URL scheme, userinfo, host, and port, then enforce at dial time with
  `net.Dialer.Control`, which receives the resolved address. Use an allowlist
  where possible; a deny-list is defense in depth.

### URLs and headers

- Go 1.26 made `url.Parse` reject malformed host colons such as `http://::1/` or
  `http://localhost:80:80/`; bracketed IPv6 still works.
  `GODEBUG=urlstrictcolons=0` reverts.
- `url.Parse` still accepts `javascript:`, `file:`, and other schemes. Filtering
  is the caller's job.
- Current `net/http` replaces CR/LF in header values with spaces and drops
  invalid header names when writing. That prevents CRLF injection but silently
  changes data. Validate yourself, and never put untrusted text into `Location`,
  `Set-Cookie`, or custom headers.

### HTML, CSRF, and templates

- `html/template` assumes trusted template authors and untrusted data; it
  applies contextual auto-escaping.
- `text/template` does not auto-escape and assumes trusted templates. Template
  injection can execute code.
- `template.HTML`, `template.JS`, `template.URL`, and `template.CSS` mark content
  trusted and bypass escaping. Never pass third-party input.
- `html.EscapeString` escapes only five characters and is not a sanitizer. No
  standard-library HTML sanitizer exists; use a parser-based sanitizer for rich
  HTML.
- `http.CrossOriginProtection` (Go 1.25) rejects non-safe cross-origin browser
  requests using `Sec-Fetch-Site` or `Origin` vs `Host`. GET/HEAD/OPTIONS are
  always allowed, and requests without those headers are assumed
  same-origin/non-browser. It is not CORS and not authorization. Do not mutate
  state on GET.

## 10.6 Serialization security

### JSON

`encoding/json/v2` is stable in Go 1.27 and rejects invalid UTF-8 and duplicate
object names by default. v1 preserves v1 behavior (invalid UTF-8 replaced,
duplicates allowed) even though it is now backed by v2.

Duplicate names and case-insensitive matching are parser-differential risks: an
authenticator and a backend can disagree about which value is authoritative. Use
v2 for new wire formats. For v1 compatibility, use `Decoder.DisallowUnknownFields`
and `Decoder.UseNumber` to avoid `float64` precision loss. In v2,
`RejectUnknownMembers(true)` and `Deterministic(true)` are the strict/canonical
choices.

Do not make security decisions from `map[string]any`; typed decoding plus
post-validation is safer.

### gob, XML, YAML

- `encoding/gob` is explicitly **not** hardened against adversarial input. It
  does only basic sanity checking on decoded sizes, and the limits are not
  configurable. Use it for trusted, same-process, versioned internal state, not
  as a public-internet wire format.
- `encoding/xml` is a non-validating parser. `Decoder.Strict` defaults to true;
  `Strict=false` permits malformed entities and invents end tags. It does not
  fetch external DTDs/entities; DTD directives are skipped, predefined entities
  and `Decoder.Entity` are substituted, and unknown entities error in strict
  mode. Keep `Strict=true`, never populate `Entity` from untrusted data, and
  bound size/nesting yourself.
- YAML is third-party. `go.yaml.in/yaml/v3` provides `Decoder.KnownFields(true)`
  to reject unknown keys, but anchors/aliases can amplify a small document into a
  large object graph. Bound YAML input and decoded sizes; the same applies to
  TOML, MessagePack, and CBOR.

## 10.7 Supply chain

- `go.sum` and the checksum database verify module content. The checksum
  database is a transparent Merkle log at `sum.golang.org` with inclusion and
  consistency proofs, which makes untrusted proxies viable.
- Checksums authenticate **bytes, not authors**. The go command does not verify
  Git commit or tag signatures.
- If a module matches `GOPRIVATE`/`GONOSUMDB`, or if `GOSUMDB=off`, the go
  command accepts the hash and caches the module without verifying it.
- `GOPRIVATE` defaults `GONOPROXY` and `GONOSUMDB`; `GONOPROXY` fetches directly
  from VCS; `GOINSECURE` permits HTTP. Use narrow `GOPRIVATE`, never
  `GOINSECURE` or `GONOSUMDB=*`, and prefer `GOPROXY=off` with a cache or vendor
  directory in hermetic CI.
- `go mod verify` hashes downloaded modules against hashes recorded when they
  were first downloaded; it does not use `go.sum` to verify content.
- `go mod vendor` does not check that vendored packages are unmodified. Re-run it
  and diff.
- `go version -m binary` prints Go version, main module, dependencies, sums,
  replacements, and VCS/build settings embedded by `-buildvcs` (default `auto`
  since Go 1.18). Ship release binaries with `-buildvcs=true` and `-trimpath`
  for provenance and reproducibility.
- `GOTOOLCHAIN=auto` may download a newer toolchain as a module; downloads are
  proxied and checksum-verified. Toolchain checksums are not written to
  `go.sum`, so downloads fail if `GOSUMDB=off`; `GOPRIVATE`/`GONOSUMDB` do not
  apply to toolchain downloads.
- Go 1.21 made the Go toolchain build reproducibly; `-trimpath` makes your
  binaries path-independent.
- Typosquatting is not detected automatically. Review new module paths; use a
  proxy allowlist for sensitive builds; keep the dependency graph small.
- SLSA and OpenSSF Scorecard are external conventions, not Go official. Useful,
  but do not claim they are part of the Go security promise.

## 10.8 `govulncheck`

`govulncheck` uses static analysis of source or a binary's symbol table to report
only vulnerabilities that could affect the code, backed by the Go vulnerability
database in OSV format.

- `-mode=source` analyzes named packages using the Go version on `PATH`.
- `-mode=binary` uses embedded build information and symbols, omitting call
  stacks.
- `-mode=extract` produces a minimal blob.
- `-scan=module|package|symbol` (default `symbol`) controls breadth; lowering it
  widens findings and loses call-stack precision.

Limitations are part of the contract:

- Function-pointer and interface calls are conservative: false positives or
  inaccurate stacks.
- `reflect` is invisible; `unsafe` can cause false negatives.
- Binaries lack call graphs, so unreachable code may be reported.
- There is no silencing mechanism.
- Pre-1.18 binaries get only standard-library reports.
- Stripped binaries fall back to module-level reporting.

A clean scan does not mean your **callers** are safe: if your library wraps a
vulnerable dependency but does not call the vulnerable symbol, symbol-level
reachability may miss the risk that callers invoke it through your API. Audit
dependencies at module level (`-scan=module`) as well.

`golang/govulncheck-action@v1` scans `./...` and exits non-zero on findings. It
exits **zero** for `-format=json`, `-format=sarif`, and `-format=openvex`; VEX is
output only, not a silencing input.

## 10.9 Disclosure and response

Write a `SECURITY.md` with:

- Supported versions.
- A private reporting channel (GitHub Security Advisories, email, or a form).
- A disclosure target (for example, 90 days).
- Whether you request CVEs.
- Scope: what counts as a vulnerability, and what does not.

Go's policy is a template, not your policy: its 7-day acknowledgement and
90-day target apply to the Go project, not third-party libraries. GitHub
recognizes `SECURITY.md`; that is convention, not a Go requirement.

The Go CNA covers the Go project and public vulnerabilities in importable Go
modules not already covered by another CNA. It excludes `package main` and
non-importable code. A public vulnerability in your module can be submitted to
the Go database, and you can request a CVE through the Go CNA.

Dependabot and Renovate are third-party tools. Review changelogs; do not merge
dependency updates blindly.

## 10.10 Fuzzing and sanitizers

Native fuzzing is covered in [Testing and fuzzing](08-testing.md). For security:

- Fuzz every parser and path/URL normalizer.
- Assert security properties: no panic, bounded allocation, no path escape, no
  invalid UTF-8 acceptance where the format forbids it.
- Keep minimized crash inputs as regression seeds.
- Use OSS-Fuzz for continuous fuzzing.

Fuzzing explores coverage, not all inputs; it cannot prove absence of bugs.
`-race` finds data races only on executed paths and requires cgo plus a C
compiler on non-Darwin systems. `-msan`/`-asan` are platform-limited (mostly
Linux/FreeBSD), require cgo and Clang/GCC, and primarily instrument C
interoperation. They are complements, not certificates.

## 10.11 Secrets and logging

`slog` does not redact by default.

- Implement `slog.LogValuer` (and `String`/`GoString`) on secret-bearing types.
- Use `slog.HandlerOptions.ReplaceAttr` as a deny-list (`password`, `token`,
  `authorization`, `cookie`).
- Do not log request/config structs, URLs with tokens, or errors that embed
  secrets.
- `ReplaceAttr` cannot redact a secret already formatted into the message or an
  error string; sanitize at the source.

Memory zeroing is best-effort: the GC may copy values, the compiler may
eliminate dead stores, and zeroing a `[]byte` does not guarantee no copy
survives. `runtime/secret` (Go 1.26, `GOEXPERIMENT=runtimesecret`) erases
registers, stack, and eventually heap allocations used by `secret.Do`, but only
on linux/amd64 and linux/arm64. It does not erase globals, may be delayed by GC,
and panicked values can retain allocations. Do not build a security claim on
zeroing. Minimize secret lifetimes, and treat `runtime/secret` as experimental.

Environment variables are inherited by children and may be readable via
`/proc/<pid>/environ`; that is OS behavior, not a Go guarantee. Prefer `0600`
files in `0700` directories or a secret manager. Do not read secrets from the
environment implicitly in a library, and never include values in errors. Errors
from `net/http` wrap `*url.Error`, which includes the URL; never put tokens in
query strings.

## 10.12 `unsafe` and `//go:linkname`

`unsafe` is outside the Go 1 compatibility promise. `unsafe.Pointer` can defeat
the type system and read or write arbitrary memory. The valid patterns are
enumerated, and `go vet`'s `unsafeptr` analyzer can help, but silence from
`go vet` is not a guarantee that the code is valid.

- Avoid `unsafe` in libraries.
- If it is unavoidable, isolate it behind a small internal package, test with
  `checkptr`/`go vet`, and document supported architectures.
- `-race`, `-msan`, and `-asan` imply `-d=checkptr`;
  `-gcflags=all=-d=checkptr=2` enables more checking.
- `//go:linkname` lets one package access another's symbol, even when that
  violates encapsulation or type safety. Since Go 1.23 the linker restricts
  references to unmarked standard-library internals. It is a private ABI and can
  break without notice.

## 10.13 Checklist

- [ ] The package doc has a `# Security` section: trust boundary, limits, crypto
      assumptions, platform caveats, non-goals.
- [ ] The zero value is secure; unsafe behavior needs an explicit opt-in.
- [ ] Parsers have byte, depth, element, and output limits.
- [ ] Bodies use `http.MaxBytesReader`; `io.LimitReader` truncation is handled.
- [ ] Paths are validated lexically and accessed through `os.Root`;
      `os.DirFS` is not treated as a sandbox.
- [ ] Files use `0600`, directories `0700`, `O_EXCL`, and temp + `Sync` +
      `Rename`.
- [ ] `crypto/rand` is used for secrets; MACs use `subtle.ConstantTimeCompare`.
- [ ] TLS `MinVersion` is at least 1.2 and `InsecureSkipVerify` is never set on
      a caller's behalf.
- [ ] Servers set all timeouts, `MaxHeaderBytes`, and `MaxHeaderValueCount`;
      clients set deadlines and cap redirects.
- [ ] HTML uses `html/template`; no trusted-type conversion of untrusted data.
- [ ] JSON uses v2 or strict v1 settings; gob is not accepted from untrusted
      sources.
- [ ] `go.sum` is committed; CI runs `go mod verify`, `govulncheck`, `-race`, and
      fuzz targets.
- [ ] `SECURITY.md` lists supported versions and a private channel.
- [ ] Secrets are redacted at the source; `unsafe`/`//go:linkname` are absent or
      isolated and documented.

# Security policy

## Supported versions

Security fixes are provided for the latest v0.1.x release. The module is
pre-v1; older minors may not receive fixes.

## Reporting a vulnerability

Please report vulnerabilities privately through GitHub Security Advisories for
`patonus-labs/recipe`:

<https://github.com/patonus-labs/recipe/security/advisories/new>

Do not open a public issue for a security problem. Include the affected
version, a minimal reproduction, and the impact. We aim to acknowledge reports
within 7 days and to publish a fix or mitigation within 90 days, coordinated
with the reporter.

## Scope

In scope: parser panics, denial-of-service from malformed HTML or URLs, unsafe
output URL handling, credential disclosure in errors, and supply-chain issues
in the Go module. The library is parse-only: it does not fetch URLs, execute
JavaScript, or provide SSRF protection for callers that fetch on its behalf.

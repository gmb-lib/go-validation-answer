# Changelog

Notable changes to this library, newest first. Versions are git tags; this file is written
for whoever bumps the dependency — what changed, and what it means for code that already
uses it.

## v2.0.1

**A report that counts more or fewer signatures than it lists is no longer `PASSED`.** The overall
verdict compared the report's two counts only with each other, so a report that counted two valid
signatures and listed one was answered `PASSED`, with one signer. `PASSED` (and `pass: true`) now
requires the number of listed signatures to equal both counts; otherwise the answer is
`INDETERMINATE`. A listed signature that failed still makes it `FAILED`.

What a consumer must do: no code change. A test report or stand-in validator must state
`signaturesCount` and `validSignaturesCount` equal to the number of entries in `signaturesExt`, or
its answer is now `INDETERMINATE`. Answers you stored before are not re-evaluated.

## v2.0.0

**`level` is now the validation provider's own code, not a label.** It is passed on unchanged, on each
signature and at the top. The labels `SEAL` and `AdES` are no longer produced, and `QES` no longer
stands for `QESIG`: four codes read `AdES`, which lost whether the certificate was qualified and
reported an advanced seal as a signature.

What a consumer must change:

- The module path is `github.com/gmb-lib/go-validation-answer/v2`; change the import and the `require`.
- You now receive `QESIG` where you received `QES`, `QESEAL` where you received `SEAL`, and `ADESIG`,
  `ADESIG_QC`, `ADESEAL` or `ADESEAL_QC` where you received `AdES`. The provider's other codes
  (`QES`, `QES_EDL`, `ADES`, `ADES_QC`, `INDETERMINATE_QESIG`, `NOT_ADES_QC_QSCD`, `NA`, ...) arrive as
  they did. `QES` still occurs: it is the provider's code for "qualified, signature or seal not stated".
- Anything that compares `level` with a label, or shows it to a person, needs the codes. Answers you
  stored before keep their old labels, so a reader of stored answers meets both.

No other field changed.

## v1.1.6

**Requires Go 1.27.5** (was 1.27.4), so a consumer on an older toolchain will not build this version. No source change and no dependency change: every exported symbol, signature and behaviour is as in v1.1.5.

## v1.1.5

**Requires Go 1.27.4** (was 1.27.3), so a consumer on an older toolchain will not build this version. No source change and no dependency change: every exported symbol, signature and behaviour is as in v1.1.4.

## v1.1.4

No library code changed. The module now requires Go 1.27.3 (was 1.27.2); CI follows the version
in `go.mod`.

## v1.1.3

No library code changed since v1.1.2, so nothing this library does behaves differently. There is
one thing to act on before you bump: **it now needs Go 1.27.2**.

### Changed

- **The module declares `go 1.27.2`** (was `1.27.0`), so your own module has to be on Go 1.27.2
  before it can build against this one. No vulnerability in Go 1.27.0 reached this library's code
  (`govulncheck` found none before the move either). The minimum moves with the other gmb-lib
  libraries, which do need the 1.27.2 security fixes, so a consumer has one Go version to meet.
  Raise your own module's `go` directive to `1.27.2`; from there the go command downloads and uses
  that toolchain by itself. CI that reads `go-version-file: go.mod` follows with no workflow edit.

### Notes

- CI's pinned GitHub Actions moved to their current commits. No code changed with it.

- **CI's linter moved to golangci-lint v2.14.0** (was v2.13.1). The earlier release cannot read Go 1.27.2's
  compiled standard library and stops before linting anything. No code changed with it.

- The gate is green on Go 1.27.2: `go mod verify`, `go mod tidy -diff`, build, vet, `gofmt`,
  golangci-lint v2.14.0, `go test -race` with **0 races**, and the fuzz target for 30 seconds with
  no failing input; `govulncheck` finds nothing.

## v1.1.2

No library code changed since v1.1.1, so the answer shape and the JSON wire contract are exactly
what they were. There is one thing to act on before you bump: **it now needs Go 1.27**.

### Changed

- **The module declares `go 1.27.0`** (was `1.26.6`), so your own module has to be on Go 1.27
  before it can build against this one. A dependency's `go` line does **not** make the go command
  fetch a newer toolchain for you — measured both ways: a consumer whose own `go` directive is
  lower stops with a `requires go >= 1.27.0 (running go 1.26.6)` error, and it stops there with
  `GOTOOLCHAIN` on its `auto` default just as it does under `local`. Raise your own `go` directive
  to `1.27.0` first; from there the go command downloads and uses the 1.27 toolchain by itself, so
  nobody has to install Go by hand. CI that reads `go-version-file: go.mod` follows the bump with
  no workflow edit — a workflow naming a Go version in the YAML needs that line changed.

  This library still has **no module dependencies at all**: the standard library is the whole
  dependency surface, as it has been since v1.0.0.

### Notes

- The gate is green on Go 1.27: `go mod verify`, `go mod tidy -diff`, build, vet, `gofmt`, and
  `go test -race` with **0 races**; `govulncheck` finds nothing.

---

The entries below were **reconstructed from git history** rather than written at the time, so they
say what each tag contains, not why it was decided. They cover what a consumer would have to act on;
releases that only moved build plumbing are named as such.

## v1.1.1

Housekeeping. No library code changed, so a bump from v1.1.0 asks nothing of you — the `go`
directive moved to 1.26.6, the CI workflows were reworked, and the repository gained the
open-source kit it was missing (`SECURITY.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, a
secret-scan configuration and the README sections pointing at them). The advisory DCO workflow was
removed now that the sign-off is enforced by the organisation's app together with a branch ruleset;
what a contribution has to carry is unchanged.

One thing worth a line for anyone reading the tests: the identity codes and the organisation
registration number in them are **assembled at test time rather than written as literals**, so a
secret scanner has no personal-number-shaped string to flag. The values they stand for are
unchanged.

The copyright holder was also named in full — `SIA "Go Make Bytes"` instead of `go-make-bytes`.
Same MIT licence, same terms; only the holder's legal name is spelled out.

## v1.1.0

Additive on the wire: a consumer that ignores unknown fields is unaffected, and nothing existing
moved or changed meaning.

### Added

- **`Validation.ValidatedAt`** (`validatedAt` on the wire, RFC 3339, omitted when empty) — when the
  validation actually ran. Validation is time-anchored: revocation can post-date it, so an answer
  served later than it was produced has to be presented *as of* that moment and never as current.
  The field is set by the serving side, like `SignatureID`, `DocumentID` and `ReportID` —
  `NormalizeReport` does not fill it.

## v1.0.0

Initial code. `NormalizeReport` reads the verbatim `{data:{…}}` report a qualified validation
service relays and produces one stable answer shape, resolving the layouts that vary across API
versions — signer identity nested under `signerExt` or flat, timestamps flat (`timeStamp`,
`ocspResponceTime` — upstream spelling) or nested under `info`, the included-file list as strings
or as objects, under `validatedDocument` or at the data level. Standard library only; the import
path's package name is `answer`.

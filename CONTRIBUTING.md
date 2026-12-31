# Contributing guidelines

Read EA's [C&C Modding FAQ](https://www.ea.com/games/command-and-conquer/command-and-conquer-remastered/modding-faq)
before contributing. All contributions must follow these rules.

## Implementation and dependencies

Implement new features in Go and keep all [porting targets](README.md#supported-platforms)
buildable with `CGO_ENABLED=0`. Existing C code and cgo fixtures support
ABI comparisons. Keep those checks separate from the product build.
Desktop clients use SDL2 and OpenAL at runtime.

If another external library is needed, such library MUST be open source under such a license which is compatible with the original code.
Examples of allowed licenses are MIT, BSD, MPL. Examples of disallowed licenses are GPL (including LGPL) and any commercial licenses.

## Compatibility

Preserve Nox 1.2b file formats, network protocols and observable behavior.
Extensions must allow a graceful fallback when the original client or server
lacks support. Keep original addresses and binary layouts traceable using
the [refactoring guide](docs/refactoring.md). A seemingly redundant call can
change the order of callbacks, random draws or memory accesses.

Document confirmed differences, their rationale and the verification scope
in the [behavior record](docs/original-differences.md). Discuss intentional
deviations and fixes to original bugs before implementing them.

## Verification and pull requests

Discuss significant changes in an issue first. Separate renames, layout
changes and behavior changes into independently reviewable commits.
Run the [Go regression tests](docs/refactoring.md#go-regression-tests)
and the [build checks](README.md#build-opennox) relevant to the change.
Report the target, variant, inputs, expected and observed results, and
any checks still outstanding. Keep original game data outside the repository.

For documentation changes, follow the [report update and validation steps](docs/porting-completion.md#검증-자료-관리).
The link check reads the Git index, so stage new files before running it.
For campaign edits, also run the [scenario checks](scripts/e2e/campaign/README.md#input-and-outcome-checks).

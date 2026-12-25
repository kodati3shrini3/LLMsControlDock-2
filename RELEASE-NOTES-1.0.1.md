# LLMsControlDock 1.0.1

> **A newer release is available.** Please use the newest release on the [Releases page](https://github.com/kodati3shrini3/LLMsControlDock-2/releases) (1.0.2 on 25 December 2026).

A small fix release for 1.0.0. It changes how two pages look; nothing else in the way the program works has changed, and your settings and results are kept.

## What is fixed

| Where | What changed |
|---|---|
| Find LLM | On wide windows the back arrow now reaches the right edge of the button row. |
| About | The back arrow lines up with the text, and the language flags keep a gap from it. |

To update, follow "Update to a newer release" in the README. For everything else, see the notes of 1.0.0.

## Downloads

Pick the file that matches your computer, and check it against `SHA256SUMS` before running it.

| System | File | Tested with this release |
|---|---|---|
| Linux, ARM64 (Ubuntu) | `LLMsControlDock-linux-arm64` | The two fixed pages checked by hand |
| Windows 11, x86-64 | `LLMsControlDock-windows-amd64.exe` | Not used by hand |
| Linux, x86-64 | `LLMsControlDock-linux-amd64` | Not used by hand |
| Windows, ARM64 | `LLMsControlDock-windows-arm64.exe` | Not used by hand |
| macOS, Apple silicon | `LLMsControlDock-darwin-arm64` | Not used by hand |
| macOS, Intel | `LLMsControlDock-darwin-amd64` | Not used by hand |

The executables are not code-signed.

## Verified so far

- The automated tests and `go vet` pass with Go 1.27.5.
- The six files are built on the author's own computer, not by the GitHub workflow.

## Licence

Apache License 2.0. Copyright 2026 termGate Consulting Limited.

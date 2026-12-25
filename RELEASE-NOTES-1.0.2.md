# LLMsControlDock 1.0.2

A small release on top of 1.0.1. It changes one picture and the browser tab icon; nothing else in the way the program works has changed, and your settings and results are kept.

## What is new

| Where | What changed |
|---|---|
| Main page | A new tombaCat picture in the header, and in the large view that opens when you click it. |
| All other pages | The program's icon now shows in the browser tab, as it already did on the main page. |

The tombaCat picture is not covered by the Apache License; all rights reserved. See `NOTICE`.

To update, follow "Update to a newer release" in the README. For everything else, see the notes of 1.0.0.

## Downloads

Pick the file that matches your computer, and check it against `SHA256SUMS` before running it.

| System | File | Tested with this release |
|---|---|---|
| Linux, ARM64 (Ubuntu) | `LLMsControlDock-linux-arm64` | The new picture and the tab icon checked by hand |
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

Apache License 2.0. Copyright 2026 termGate Consulting Limited. The tombaCat picture is excluded, as said above.

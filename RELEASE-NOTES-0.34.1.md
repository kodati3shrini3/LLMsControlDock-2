# LLMsControlDock 0.34.1 (pre-release)

> **A newer release is available.** Please use the newest release on the [Releases page](https://github.com/kodati3shrini3/LLMsControlDock-2/releases) (0.34.2 on 18 December 2026). This older release stays available for reference.

LLMsControlDock is a small program that watches an [Ollama](https://ollama.com) server and lets you control it from one web page: see which models are loaded, find and manage models, change their settings, test their speed and compare them. It runs on your own computer, needs nothing but Ollama and a web browser, and is one file with no other dependencies (Go standard library only).

This release builds on 0.34.0 and adds the program's **logo**. Nothing else in how the program works has changed. It is still a pre-release: early software, used by hand on two systems only (see "Known limits").

## What is new

| Where | What you see |
|---|---|
| Monitor page | The wide LLMsControlDock logo is now the main heading, next to the small icon. It sits on a white plate in the light and the dark theme, so the dark letters of the logo stay readable. The plate shrinks with the window. Screen readers still hear the program name as the heading. |
| About and Help pages | The logo appears above the heading of each page. |
| Comparison PDF | The report of the model comparison shows the logo at the top of its first page. |
| README | The README on GitHub starts with the logo (on a white background, so it also reads in GitHub's dark theme). |
| Behind the scenes | A new GitHub check runs the formatting check, `go vet` and all tests on Linux x64 for every pull request and every push to main (since 18 December 2026 it starts only by hand from the Actions tab). It builds nothing for download and publishes nothing. The manual build for all six systems is unchanged. |

## Things to know

- **The logo is part of the program.** It is a 45 KB picture stored inside the file and served by the program itself, so the program makes no extra internet request for it. The program file is about 0.3 MB larger than 0.34.0 (measured: 14.4 MB to 14.7 MB for the Linux build), because the PDF report now also has to read the picture. A comparison PDF is about 31 KB larger.
- **Nothing else changed.** Find LLM, the speed test, the comparison, the installer and the settings work as in 0.34.0.

## Downloads

Each file is one program for one system. Pick the one that matches your computer.

| System | File | Tested |
|---|---|---|
| Linux, ARM64 (Ubuntu) | `LLMsControlDock-linux-arm64` | **Used by hand**, including the logo on the monitor, About and Help pages in the light and the dark theme |
| Windows 11, x86-64 | `LLMsControlDock-windows-amd64.exe` | Used by hand with 0.33.0; the changes of 0.34.0 and 0.34.1 have **not** been tried by hand on Windows |
| Linux, x86-64 | `LLMsControlDock-linux-amd64` | Not used by hand |
| Windows, ARM64 | `LLMsControlDock-windows-arm64.exe` | Not used by hand |
| macOS, Apple silicon | `LLMsControlDock-darwin-arm64` | Not used by hand |
| macOS, Intel | `LLMsControlDock-darwin-amd64` | Not used by hand |

`SHA256SUMS` lists the checksum of every file. Check yours before running it:

```bash
# Linux and macOS: run in the folder with the downloaded files
sha256sum -c SHA256SUMS --ignore-missing      # macOS: shasum -a 256 -c SHA256SUMS
```

```powershell
# Windows (PowerShell): compare the printed value with the line in SHA256SUMS
(Get-FileHash .\LLMsControlDock-windows-amd64.exe -Algorithm SHA256).Hash
```

## First start

1. Linux and macOS only: make the file runnable once, for example `chmod +x LLMsControlDock-linux-arm64` (use the name of your file).
2. Start the program; it prints the address (default `http://127.0.0.1:8765/`) and you open it in your browser.
3. The System check page opens first. Press **Continue**.
4. The executables are **not code-signed**. Windows SmartScreen may warn that the publisher is unknown: choose "More info" and "Run anyway" only if the checksum matched. macOS may also block an unsigned program; this has not been tested.

To update from an earlier release, follow "Update to a newer release" in the README.

## Verified so far

- An automated suite of tests passes on Linux ARM64 for the final code of this release. The new tests cover the logo picture, its place on the monitor, About and Help pages, the white plate, and the logo in the comparison PDF (its pixels, its place on the first page only, and that the text starts under it).
- The GitHub workflow (go vet, build, start-up check and automated tests on each of the six systems) completed successfully on the final code of this release. The run link and commit ID of that first run no longer exist, because the repository was recreated on 17 December 2026 from cleaned history (the commit IDs changed and the old run history was deleted). The tests passed on all six systems (Linux, Windows and macOS, each for x86-64 and ARM64 or Apple silicon).
- The earlier runs of the new GitHub check were deleted with the old repository on 17 December 2026; the check can be started by hand from the Actions tab.
- The six files in this release were rebuilt from the release tag on a local machine after the repository was recreated on 17 December 2026 (the files first built by GitHub were replaced), and each is listed with its checksum in `SHA256SUMS`. Before the repository was recreated, building the same commit again on Linux ARM64 with Go 1.27.4, for all six systems, from a checkout without git tags (as the GitHub runner makes it) gives files that are byte-identical to the GitHub-built ones. From a clone that has the git tags the files differ, because Go then stamps a different version text into them.
- The logo on the comparison PDF is covered by the automated tests; a real report has not been inspected by hand.

## Known limits

- Used by hand on two systems only (table above). The other four have not been used with a real Ollama by anyone.
- The executables are unsigned (see "First start").
- `-install` has been tested by hand on Linux only.
- The speed-test limits (for example the 1000 ms response-time limit used in the load test) are the author's own choice, not a standard.

## Important

LLMsControlDock monitors and controls Ollama. It is not a medical device and it does not check what a model says. Anything a model writes that you use for health or other critical decisions must be checked against an official source. It is an independent tool, not affiliated with, endorsed by or sponsored by Ollama Inc.

## Licence

Apache License 2.0. Copyright 2026 termGate Consulting Limited. Developed by Shrinivas Kodati, termGate Consulting Limited, with Claude (Anthropic) as an assistant.

# LLMsControlDock 0.34.2 (pre-release)

> **A newer release is available.** Please use the newest release on the [Releases page](https://github.com/kodati3shrini3/LLMsControlDock-2/releases) (1.0.0 on 23 December 2026). This older release stays available for reference.

LLMsControlDock is a small program that watches an [Ollama](https://ollama.com) server and lets you control it from one web page: see which models are loaded, find and manage models, change their settings, test their speed and compare them. It runs on your own computer, needs nothing but Ollama and a web browser, and is one file with no other dependencies (Go standard library only).

This release builds on 0.34.1 and replaces the two logos with the new designs: the **LLMsControlDock** logo (new lettering with a silver border) and the **termGate Consulting** logo. Nothing else in how the program works has changed. It is still a pre-release: early software, used by hand on two systems only (see "Known limits").

## What is new

| Where | What you see |
|---|---|
| Monitor, About and Help pages | The new LLMsControlDock logo, at the same height as before. It still sits on a white plate in the light and the dark theme, so the dark letters stay readable. |
| Monitor footer and About card | The new termGate Consulting logo replaces the old one. It is still a link to termgate.com on the monitor page. |
| Comparison PDF | The first page now has a header strip: the LLMsControlDock logo at the left margin and the termGate Consulting logo at the right margin. The text starts under the strip. |
| README | The README on GitHub starts with the new logo (on a white background, so it also reads in GitHub's dark theme) and ends with the termGate Consulting logo. |

## Things to know

- **The logos are part of the program.** They are pictures stored inside the file and served by the program itself, so the program makes no extra internet request for them. The program file is about 21 KB larger than 0.34.1 (measured for the Linux x86-64 build: 14,675,502 to 14,696,918 bytes). A comparison PDF is about 25 KB larger, because it now holds two pictures.
- **Nothing else changed.** Find LLM, the speed test, the comparison, the installer and the settings work as in 0.34.1.

## Downloads

Each file is one program for one system. Pick the one that matches your computer.

| System | File | Tested |
|---|---|---|
| Linux, ARM64 (Ubuntu) | `LLMsControlDock-linux-arm64` | Used by hand with 0.34.1; the changes of 0.34.2 are only the logos |
| Windows 11, x86-64 | `LLMsControlDock-windows-amd64.exe` | Used by hand with 0.33.0; the changes of 0.34.0, 0.34.1 and 0.34.2 have **not** been tried by hand on Windows |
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

- An automated suite of tests (including go vet) passes on Linux ARM64 and on Linux x86-64 for the final code of this release. The tests cover both pictures (size and weight), their place on the monitor, About and Help pages, the white plate, and both logos in the comparison PDF (the pixels, the place on the first page only, the right margin, and that the text starts under the strip).
- The GitHub workflow (go vet, build, start-up check and automated tests on each of the six systems) completed successfully on the final code of this release, commit `ee05bd0`: [run 50261910641](https://github.com/kodati3shrini3/LLMsControlDock-2/actions/runs/50261910641). The tests passed on all six systems (Linux, Windows and macOS, each for x86-64 and ARM64 or Apple silicon).
- This GitHub workflow run was started on 18 December 2026, after the repository was recreated from cleaned history, so the commit ID differs from earlier versions of this note. The older check runs were deleted with the old repository. The check (formatting, go vet and all tests on Linux x64) can be started by hand from the Actions tab.
- The six files in this release were built by that workflow run from commit `ee05bd0`. Each file matched the checksum file made by the build, and each is listed with its checksum in `SHA256SUMS`. A byte-for-byte rebuild comparison, as done for 0.34.1, was not repeated for this release.
- The author looked at a build of this code by hand on Linux ARM64: the monitor, About and Help pages in the light and the dark theme, and a comparison PDF made from real saved tests, and reported them as fine. The first page of a PDF was also rendered and looked at during development: the LLMsControlDock logo at the left, the termGate Consulting logo at the right, the title under them.

## Known limits

- Used by hand on two systems only (table above). The other four have not been used with a real Ollama by anyone.
- The executables are unsigned (see "First start").
- `-install` has been tested by hand on Linux only.
- The speed-test limits (for example the 1000 ms response-time limit used in the load test) are the author's own choice, not a standard.

## Important

LLMsControlDock monitors and controls Ollama. It is not a medical device and it does not check what a model says. Anything a model writes that you use for health or other critical decisions must be checked against an official source. It is an independent tool, not affiliated with, endorsed by or sponsored by Ollama Inc.

## Licence

Apache License 2.0. Copyright 2026 termGate Consulting Limited. Developed by Shrinivas Kodati, termGate Consulting Limited, with Claude (Anthropic) as an assistant.

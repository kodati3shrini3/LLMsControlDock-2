# LLMsControlDock 1.0.0

> **A newer release is available.** Please use the newest release on the [Releases page](https://github.com/kodati3shrini3/LLMsControlDock-2/releases) (1.0.1 on 25 December 2026).

LLMsControlDock is a small program that watches an [Ollama](https://ollama.com) server and lets you control it from one web page: see which models are loaded, find and manage models, change their settings, test their speed and compare them. It runs on your own computer, needs nothing but Ollama and a web browser, and is one file with no other dependencies (Go standard library only).

This release builds on 0.34.2. It adds a German and a French version of the web pages, a new header and look, a choice of text size, a safer page (it can only be opened from the computer it runs on), and a check before every delete. Please read "Things to know" before you update.

## What is new

| Where | What changed |
|---|---|
| Languages | The web pages come in **English, German and French**. Choose with the flags at the top right of every page; English is the default and your choice is remembered. German uses Swiss spelling (ss instead of the letter ß). The PDF and CSV reports and the command-line messages stay in English. |
| Header and look | A new header: the icon and the name at the left (on the main page with the tombaCat picture before them), and at the right the text size, the language flags, the light and dark theme, Help, About and Close. Section headings sit in a coloured band, and the same header and flags are on every page. |
| Text size | Two sizes, **M** (the default, 15 pixels) and **L** (18.6 pixels), chosen with the M and L buttons. Your choice is remembered. |
| Logo | A transparent logo: it sits directly on the page in the light and the dark theme. In the dark theme the dark letters of "Control" are carried by a thin light outline. The comparison PDF and the README use it too. |
| Model source | Each installed model shows where it came from (for example the Ollama library, Hugging Face or an Ollama user) as a short label under its name, with a link to the model's page where one is known. |
| Delete | Deleting a model asks you to type the word `delete` first (the German and French words also work, and the English word works in every language). |
| Early unload | A model that left memory earlier than expected now shows a "Probable reason" or "Reason not known" line, also on the Load pages, and a notice at the top of the page. |
| Network access | **Removed.** The page can be opened from the computer it runs on only. The Settings row "Let other machines open this page" is gone, and `-listen` accepts only `127.0.0.1`, `localhost` or `::1` (any port). Any other address makes the program stop at start with a message and exit code 2. |
| Saved settings | A saved value of the removed setting (`allow_others`) in a settings file from an older version is ignored. The file is still read, and the old value is dropped the next time the settings are saved. |
| Host check | The page accepts requests addressed to this computer's own names only (`127.0.0.1`, `localhost`, `[::1]`, with the right port). |
| Web server limits | The web server limits how long it waits for a request and how large a request header may be, and sends three extra safety headers. |
| Model names | A model name with a part that is only `.` or `..` is refused before it is looked up in the Ollama library. |
| About and Help | The About page says in one sentence that the page can be opened from this computer only. The Help page has a topic about using it from another computer over an SSH tunnel. |
| Thinking | The settings (gear) page of a model that can think shows how to switch thinking off, because this setting cannot be saved in a Modelfile. |
| Find LLM | You can search the model list by name. |
| Dense or MoE | Models are labelled **Dense** or **MoE** (Mixture of Experts), in Find LLM and on the main page. |
| Deleted models | A deleted model stays on the Compare page and in the PDF and CSV, with its name struck through and a date. It is not ranked. Installing it again restores the name, and a changed copy is marked for a new test. |
| Header picture | Click the tombaCat picture to see it large; click anywhere to close. |
| Inside the program | The page code was split into smaller parts and every page is drawn in one shared place. This changes nothing you see; it makes the program easier to check and to change. |

## Why the network option was removed

The page has no password and its buttons can unload and delete models and stop the program. With the network option on, anyone who could reach the computer on the network could use them. The program is meant for one person on one computer, so the option was removed instead of being secured.

## Things to know

- **If you used the network option:** other machines could open the page after you switched the setting on. Now use an SSH tunnel (see "Local only by design" in the README). If you started the program with `-listen 0.0.0.0:...` or another network address, it now refuses to start; use `-listen 127.0.0.1:<port>`.
- **The default text size is M.** If you had no saved choice, the text is now a little smaller than in 0.34.2. Press L to get the larger size.
- **The German and French texts** have not been read by a native speaker yet. Please tell us what reads wrongly.

## Downloads

Each file is one program for one system. Pick the one that matches your computer.

| System | File | Tested |
|---|---|---|
| Linux, ARM64 (Ubuntu) | `LLMsControlDock-linux-arm64` | Used by hand with 1.0.0 |
| Windows 11, x86-64 | `LLMsControlDock-windows-amd64.exe` | Used by hand with 0.33.0; the changes since then have **not** been tried by hand on Windows |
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

- The automated suite of tests, `go vet` and the formatting check pass on Linux ARM64 for the final code of this release, built with Go 1.27.5.
- `govulncheck` found no known vulnerabilities, and `staticcheck` found nothing. `gosec` reported 121 findings. 119 of them had been read by hand, and one real weakness (the model-name check above) was fixed. The two added since are unchecked errors when the header pictures are sent to the browser, which do no harm.
- The author checked the pages and `-install` by hand on Linux ARM64 while the features were added, and started the released Linux ARM64 file and looked at its page.
- The six files were built on the author's own computer with Go 1.27.5 (`CGO_ENABLED=0`, `-trimpath`) from the commit tagged `v1.0.0`; they were not built by the GitHub workflow. `SHA256SUMS`, attached to this release, lists the checksum of every file: check your download against it before running it. Of the six files, only the Linux ARM64 file was run by the author with this build.

## Known limits

- Used by hand on two systems only (table above). The other four have not been used with a real Ollama by anyone.
- The executables are unsigned (see "First start").
- `-install` has been tested by hand on Linux only.
- The German and French texts have not been read by a native speaker.
- In the dark theme the dark letters of the logo rely on a thin light outline; they are less strong than on a white plate.
- The speed-test limits (for example the 1000 ms response-time limit used in the load test) are the author's own choice, not a standard.

## Important

LLMsControlDock monitors and controls Ollama. It is not a medical device and it does not check what a model says. Anything a model writes that you use for health or other critical decisions must be checked against an official source. It is an independent tool, not affiliated with, endorsed by or sponsored by Ollama Inc.

## Licence

Apache License 2.0. Copyright 2026 termGate Consulting Limited. Developed by Shrinivas Kodati, termGate Consulting Limited, with Claude (Anthropic) as an assistant.

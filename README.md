<h1 align="center"><img src="docs/logo-readme.png" alt="LLMsControlDock" width="500"></h1>

A small program that watches an [Ollama](https://ollama.com) server and lets you control it from one web page: see which models are loaded, load and unload them, change their settings, test their speed and compare them. It runs on your own computer and needs nothing but Ollama and a web browser.

> **Status: version 1.0.2.** Tested by hand on Ubuntu (Linux arm64) and on Windows 11 (x64) only; see "What is tested" below.

## What it does

- Shows whether Ollama is online, how fast it answers and which version it is, with charts and an event log.
- Shows the loaded and the installed models, with their memory use.
- Loads and unloads a model (it asks first, and warns about memory).
- Shows and changes a model's settings, and shows its Modelfile.
- Finds models: **Find LLM** reads the public Ollama model list, lets you search and sort it, and shows which models you already have. Each result says which of your choices it matched, warns when a model needs a newer Ollama than yours, and has a size comparison table. Each size is marked **Dense** or **MoE** (mixture of experts), read from the model file details; Not known means it could not be read. The home page shows the same label for installed models, asked from your own Ollama (nothing goes to the internet), and for models deleted from now on. A separate tick finds decision models (they classify or score text and do not chat), and a label that ollama.com shows and this program does not know yet is named in a notice. **Search by name** finds a family such as `qwen` or `mistral` (several separated by commas): the ticks are cleared and up to 30 matches are listed newest first, with those that do not fit marked.
- Tests a model's speed with one fixed built-in prompt, and compares the tested models (PDF and CSV). A deleted model stays in the comparison with its name struck through and the deletion date (or when it was first noticed missing), and is not ranked; installing it again restores the name, or marks it "older copy, re-test" if its contents changed. A built-in guide explains each figure in plain words.
- Has a Help page with 13 topics, each drawn as a swimlane diagram of who does what (You, LLMsControlDock, Ollama, ollama.com).
- Deletes a model and helps you restore it later (it shows the commands; you run them yourself).
- Checks your computer on the first start (processor, memory, graphics cards) and says plainly if it is not enough for running models.
- The web pages come in English, German and French (choose with the flags at the top right; English is the default). The text size has two choices, M and L, and there is a light and a dark theme. The PDF and CSV reports and the command-line messages stay in English.

## Privacy and safety

- The page listens on this computer only (`127.0.0.1:8765`), and there is no setting that changes that (see "Local only by design" below).
- Only the program's own page can use the Stop and Unload buttons.
- No prompt or response text is stored.
- The only internet requests are read-only: a look-up of a model name in the public Ollama library before a delete; the public model list, the version list and the page of each listed model (to read which Ollama version it needs), and for up to 8 sizes (and the latest version) of each listed model its version page and model file details (to tell Dense from MoE), read when you press Find LLM (your choices are not sent; the list is also kept in the program's data folder, so Find LLM can show it, dated, when the website cannot be reached); and the optional `-check-links` command.

## Local only by design

The page has no password, and its buttons can unload and delete models and stop the program. So the program can only be opened from the computer it runs on:

- It listens on `127.0.0.1`, `localhost` or `::1` only. `-listen` accepts those addresses with any port; any other address (for example `0.0.0.0`) is refused when the program starts, with a message.
- There is no setting to let other machines open the page. Versions before this change had one on the Settings page ("Let other machines open this page"); it is removed. A saved value from an older version is ignored and is dropped the next time the settings are saved.
- The page also refuses requests whose `Host` header is not one of this computer's own names, which keeps a web page elsewhere from steering your browser into it (DNS rebinding).

To use it from another machine, forward a port over SSH, so the traffic is encrypted and your SSH login is the password. On the other machine, run `ssh -L 8765:127.0.0.1:8765 <user>@<the-computer-that-runs-it>` and open `http://127.0.0.1:8765` in a browser there.

## What is tested

| System | Tested with | Status |
|---|---|---|
| Linux arm64 (ARM) | Ollama 0.34.4 | Tested |
| Windows 11 x64 | Ollama 0.21.2 | Tested by hand on three computers with version 0.33.0; the changes since then, and `-install`, have not been tried by hand on Windows |
| Linux x64, Windows arm64, macOS arm64 and x64 | none | Start-up check passed on GitHub's test machines; **not used by hand** |

## Start it

**Download:** each [release](https://github.com/kodati3shrini3/LLMsControlDock-2/releases) has one file per system and a `SHA256SUMS` file. Check the checksum before you run a file. On Linux and macOS, make the file runnable once with `chmod +x` and its file name. The programs are not code-signed, so Windows SmartScreen may warn (macOS has not been tested). Or build it yourself: you need [Go](https://go.dev/doc/install) (the version named in `go.mod`) only to build, not to run.

```bash
git clone https://github.com/kodati3shrini3/LLMsControlDock-2.git && cd LLMsControlDock-2
```

```bash
# Linux and macOS
CGO_ENABLED=0 go build -trimpath -o bin/LLMsControlDock .
./bin/LLMsControlDock
```

```powershell
# Windows (PowerShell)
$env:CGO_ENABLED = "0"
go build -trimpath -o bin\LLMsControlDock.exe .
.\bin\LLMsControlDock.exe
```

Then open http://127.0.0.1:8765/ in your browser. On the first start you see a System check of your computer.

Installing is optional: the program runs from wherever you put it and makes its folders when it first needs them. Run it once with `-install` to do everything up front, after it asks you: it shows the System check, makes its folders, copies itself to `~/.local/bin` (Windows: `%LocalAppData%\Programs\LLMsControlDock`) and creates the desktop icon. No administrator rights are needed. The About page shows where the files are.

## Update to a newer release

1. Download the file for your system and `SHA256SUMS` from the newest entry on the [releases page](https://github.com/kodati3shrini3/LLMsControlDock-2/releases), and check the checksum as described above.
2. Stop the running program (the Stop button on the page, or Ctrl+C in its terminal).
3. Run the new file once with `-install`. It shows the System check and a plan that names both versions, for example "Replace the installed program (version 0.33.0) with version 0.34.0 at ...; settings and results are kept", and it asks you to type `yes`. Your settings, results and history folders are kept, and Ollama and your models are not touched.
4. Start the program again (the desktop icon, or the installed file) and open the About page: it shows the new version.

If the installed copy is still running, Windows refuses to replace it; the installer says so, and you stop the program and run `-install` again. If the earlier copy was not placed by `-install`, the plan says "an unknown version" and replaces the copy at the standard place. If you never used `-install`, replace the file you start the program from. The update steps have been tested by hand on Linux only.

| Option | Effect |
|---|---|
| `-listen host:port` | Which port the page listens on, on this computer only (default `127.0.0.1:8765`); an address that is not `127.0.0.1`, `localhost` or `::1` is refused at start |
| `-ollama-url URL` | Which Ollama to watch (default `http://127.0.0.1:11434`) |
| `-launch` | Open the page, starting the program in the background first if needed |
| `-check` | One check, one line; exit code 0 = online, 1 = offline |
| `-models` | Print the installed and loaded models as tables |
| `-check-links` | Open every reference address of the comparison page once |
| `-install` | Install for the current user, after asking (see above) |

The Ollama address can also come from the `LLMSCONTROLDOCK_OLLAMA_URL` environment variable.

## Important

LLMsControlDock monitors and controls Ollama. It is not a medical device, and it does not check what a model says. Anything a model writes that you use for health or other critical decisions must be checked against an official source.

LLMsControlDock is an independent tool. It is not affiliated with, endorsed by or sponsored by Ollama Inc.

## Contributing

Questions, bug reports and ideas are welcome as [issues](https://github.com/kodati3shrini3/LLMsControlDock-2/issues). To report a problem, [open a new issue](https://github.com/kodati3shrini3/LLMsControlDock-2/issues/new) (a free GitHub account is needed) and tell us which version you use (the About page shows it), which system, which Ollama version, and what you did and what happened. Please do not paste passwords or private addresses. Code contributions are not accepted for now.

## Licence

Apache License 2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
Copyright 2026 termGate Consulting Limited. Developed by Shrinivas Kodati, termGate Consulting Limited, with Claude (Anthropic) as an assistant.

<p align="center"><img src="docs/termgate-readme.png" alt="termGate Consulting logo" width="160"></p>

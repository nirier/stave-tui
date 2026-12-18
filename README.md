# stave-tui

**English** | [简体中文](README.zh-CN.md)

Practice reading piano music in your terminal. Start with treble or bass clef,
then try the grand staff, ledger lines and accidentals. Scale exercises cover
major, natural minor, harmonic minor, melodic minor and key signatures.

Free mode shows elapsed time per question by default. Press **s** for settings, **t** to toggle countdown and **-** / **+** to adjust the limit (1–600 seconds, default 10). Press **Enter** to apply from the next question. Help, settings and the resize prompt pause the timer. A timeout counts as a mistake. Read the feedback and press Enter when ready.
Missed questions stay in Review until you answer them correctly.

Press **d** in the menu to see estimated recall, coverage, due cards and outstanding mistakes by skill. Press **d** again to refresh or **Enter** to practice the selected skill. FSRS models forgetting over time and spaces reviews. Among due cards, the lowest predicted recall comes first. Inspired by Jost’s law, ties to the nearest percentage point favor earlier learning dates. Older saves use the earliest available review date.

Answer from memory before seeing feedback. FSRS uses a 90% retention target and grades mistakes as Again and correct answers as Good. Each deck offers due reviews first, then unseen questions. When both run out, the menu shows the next local review time. Press **y** at the prompt to practice early until you leave the deck. This also works in the missed list. Early reviews start with the next scheduled card, count toward review scores and update FSRS.

## Download

Choose a binary from [GitHub Releases](https://github.com/nirier/stave-tui/releases)
for your OS and CPU. Each release includes SHA256SUMS for verification.
Choose amd64 for Intel or AMD x86-64 processors and arm64 for Apple silicon.

| System | amd64 | arm64 |
| --- | --- | --- |
| Linux | stave-tui-linux-amd64 | stave-tui-linux-arm64 |
| Linux static | stave-tui-linux-amd64-static | stave-tui-linux-arm64-static |
| macOS | stave-tui-darwin-amd64 | stave-tui-darwin-arm64 |
| Windows | stave-tui-windows-amd64.exe | stave-tui-windows-arm64.exe |

On Linux and macOS, make the download executable before starting it.
This example uses the static Linux build for amd64.

```sh
chmod +x stave-tui-linux-amd64-static
./stave-tui-linux-amd64-static
```

On Windows, run the downloaded .exe in a terminal.

## Command line

Run `stave-tui` to start practicing. Use `-h` or `--help` for help and `-v` or
`--version` for the release tag (`dev` for development builds).

## Controls

| Key | Action |
| --- | --- |
| Arrow keys | Navigate |
| A–G | Answer a letter-only question immediately |
| + / - / n | Sharp, flat or natural in spelling questions |
| Enter | Confirm or advance |
| Ctrl+L | Switch language |
| ? / Esc / q | Help, back or quit |

## Development

Run from the repository root with Go 1.27.3 or later.

```sh
go run ./cmd/stave-tui
```

With [just](https://just.systems/), run checks and build locally.

```sh
just check
just build
just release darwin arm64
just static linux amd64
```

Pushing a `v*` tag runs the [release workflow](.github/workflows/release.yml).
It runs checks, builds all eight binaries, verifies static linking on Linux
and publishes the files with checksums and generated release notes.

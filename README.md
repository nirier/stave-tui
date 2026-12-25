# stave-tui

**English** | [简体中文](README.zh-CN.md)

Practice reading piano music in your terminal. Start with treble or bass clef,
then try the grand staff, ledger lines and accidentals. Scale exercises cover
major, natural minor, harmonic minor, melodic minor and key signatures.

Free mode shows elapsed time per question by default. Press **s** for settings, **t** to toggle countdown and **-** / **+** to adjust the limit (1–600 seconds, default 10). Press **Enter** to apply from the next question. Help, settings and the resize prompt pause the timer. A timeout counts as a mistake. Read the feedback and press Enter when ready.
Missed questions stay in Review until you answer them correctly.

Press **d** in the menu to see estimated recall, coverage, due cards and outstanding mistakes by skill. Press **d** again to refresh or **Enter** to practice the selected skill. FSRS models forgetting over time and spaces reviews. Among due cards, the lowest predicted recall comes first. Inspired by Jost’s law, ties to the nearest percentage point favor earlier learning dates. Older saves use the earliest available review date.

Answer from memory before seeing feedback. FSRS uses a 90% retention target and grades mistakes as Again and correct answers as Good. Each deck offers due reviews first, then unseen questions. When both run out, the menu shows the next local review time. Press **y** at the prompt to practice early until you leave the deck. This also works in the missed list. Early reviews start with the next scheduled card, count toward review scores and update FSRS.

## Daily practice and study center

Press **t** in the main menu to plan today's practice or **p** to open the study center. Beginners can start with Guided lessons. Use a terminal of at least 56×24 cells.

- **Daily practice** prioritizes due reviews across all decks, then rotates through decks for new cards. Use the arrows to choose a daily new-card cap of 0, 5, 10, 20 or 50 (default 10). Choose 0 for reviews only. Press **n** for a session limit of 10, 20, 50 or all, then **Enter** to start. New cards studied in any scheduled mode count toward today's cap in local time. Sessions use a fixed set of cards and end with a report. Reciprocal new scale questions appear in separate sessions.
- **History & response time** lists attempts newest first. Compare all-time, 7-day and 30-day results for the same skill, input type and mode. Timing excludes pauses. Only correct answers contribute to the median. The **7-day forecast** groups current due dates by local day, including overdue cards today.
- **Staff heatmap** groups letter questions by clef and position. Press **c** to change clef and **Enter** to drill a position. **Frequent mix-ups** ranks incorrect responses per card and lets you drill each one. Timeouts count separately.
- **Custom practice** uses up/down to select a filter and left/right to change its value. Choose an exercise, clef, range, lines or spaces, accuracy below 80% or median correct time above 3 seconds. All notes must fit the range, and the first note determines line or space. Drills record history only. Scores, missed cards and FSRS stay unchanged. Switch to FSRS for eligible reviews and new cards.
- **Guided lessons** cover landmarks, adjacent notes, thirds, both clefs, ledger lines and the grand staff. Lessons and targeted retries use drill mode. Press **i** on feedback to see an explanation and **Enter** to return. Fast mode skips feedback on correct answers.
- **Circle of fifths** shows all 15 signatures and their major and relative minor scales. Use the arrows to explore and **Enter** to drill the selected signature.

## Keyboard and theory

Open **Keyboard & theory** from the study center. Press **f** to switch between scheduled practice and drills and **n** to change the session limit. All exercises use the computer keyboard.

| Exercise | How to answer |
|---|---|
| Keyboard | Move by semitone across two octaves with the arrows. ^ marks the selection and # marks black keys. Press Enter to submit |
| Octaves | Type A–G followed by the octave number. Middle C is C4 |
| Place note | Move the note up or down on the staff and press Enter |
| Staff signatures and accidental scope | Spell the tonic or final note and press Enter. Watch for naturals, octave changes and barlines |
| Intervals | Press 1–8 for the diatonic number including both endpoints. Explanations show quality and direction |
| Triads | Press 1–4 for major, minor, diminished or augmented root-position triads |
| Rhythm | Press 1–4 to count beats including rests in 4/4. W, H, Q and E mean whole, half, quarter and eighth notes. R is a quarter rest |
| Reading runs | Type 3–6 letters from left to right. Backspace edits and Enter submits the entire group |

Existing v0.4 progress loads without a migration. History starts with the first new attempt after upgrading. Normal exit saves `progress.json` and `settings.json` in `stave-tui` under the system user configuration directory. Older versions reject new fields. Back up both files before starting the new version if you plan to downgrade.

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

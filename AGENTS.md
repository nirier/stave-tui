# stave-tui contributor guide

Build a keyboard-driven Go terminal tutor for beginners learning piano notation
and basic theory. Keep practice untimed by default and let learners advance
after reading feedback.

## Package boundaries

Create packages as features need them. Use this layout as a starting point.

- `cmd/stave-tui/` wires dependencies, starts Bubble Tea and handles exit errors.
- `internal/theory/` owns notation, pitch arithmetic, scales and key signatures.
- `internal/practice/` generates questions, grades answers and tracks progress.
- `internal/ui/` owns screens, key bindings, staff rendering and Lip Gloss styles.
- `internal/storage/` loads and saves settings and progress using the standard library.

Practice depends on theory. Keep both packages independent of terminal APIs,
filesystem access and storage formats. Pass snapshots across the storage boundary.
Keep staff layout in the UI and musical calculations in theory.
Defer abstractions for intervals, chords, rhythm and sight reading until needed.

## Musical representation

- Use typed values for letters A through G, clefs, scale kinds and directions.
  Validate external values before constructing questions.
- Represent a written note by letter, signed semitone alteration and scientific
  octave. Middle C is C4. Use a letter and alteration alone for a spelled pitch
  class when the octave is irrelevant.
- Preserve spelling through generation, grading and display. C# and Db sound
  alike but occupy different staff positions. Derive sounding pitch separately.
- Distinguish an omitted accidental from an explicit natural. Resolve the key
  signature and any applicable local accidental before grading sounding pitch.
- Anchor treble to G4 on line 2 and bass to F3 on line 4, counting from below.
  A grand staff pairs these clefs. Record which staff carries each note.
- Describe intervals by diatonic number, quality and direction. Derive semitones
  from these values so an augmented fourth stays distinct from a diminished fifth.
- Define a scale by spelled tonic, kind and direction. Number degrees from 1
  at the tonic. Advance one letter per degree in seven-note scales.
- Use these ascending semitone offsets from the tonic, excluding the octave.

  | Scale | Offsets |
  | --- | --- |
  | Major | 0 2 4 5 7 9 11 |
  | Natural minor | 0 2 3 5 7 8 10 |
  | Harmonic minor | 0 2 3 5 7 8 11 |
  | Melodic minor | 0 2 3 5 7 9 11 |

- Use classical melodic minor by default. Descend with natural minor pitches.
  Harmonic minor keeps the raised seventh in both directions.
- Model standard key signatures as a signed count from -7 flats to +7 sharps.
  Apply sharps in F C G D A E B order and flats in reverse order.
  Keep tonic and mode separate. Raised minor degrees use local accidentals.
- A signature alone can identify a relative major/minor pair. Specify the mode
  or accept both valid keys when asking for a tonic.

## Staff rendering

- Lay out an unstyled grid of terminal cells before applying Lip Gloss styles.
  Use five horizontal lines with one space row between adjacent lines.
- Compute a diatonic index as seven times the octave plus the letter offset
  from C (0) through B (6). Subtract the difference from the anchor index
  from the anchor row. Higher notes move up. Alterations never change the row.
- Draw short ledger lines at every required line position outside the staff,
  including the note's row when it falls on a line. The first space needs none.
- Draw the notehead over the line. Reserve cells to its left for accidentals.
  Keep signature symbols separate and align both staves on the same time axis.
- Measure visible cell widths with ANSI-aware helpers. Avoid tabs and byte counts.
  Provide an ASCII fallback with clef labels, `o`, `#`, `b` and `n`.
- Recompute layout on resize. If the prompt or controls cannot fit, show a
  resize hint and suspend grading. Preserve the question and pending input.
- Support Linux, macOS and Windows terminals without special fonts or mouse input.
  Keep feedback understandable in monochrome and honor `NO_COLOR`.

## Practice and progress

- Generate from eligible candidates filtered by exercise, clef, range, key and
  difficulty. Report empty selections without retrying indefinitely.
- Inject a local random source for repeatable tests. Generate once per question.
  Store the musical prompt, expected answer and grading rule together.
- Support note reading on either clef and the grand staff, including ledger
  lines and accidentals. Scale prompts may target notes, tonic, degree or signature.
- State what the learner must identify. Grade only requested attributes.
  Require exact spelling for notation tasks and accept enharmonic equivalents
  only when the prompt asks for sounding equivalence.
- Grade each submitted answer once. Show immediate textual feedback and the
  correct answer. Queue missed questions for review with their original context.
- Track attempts and correct answers by exercise and skill. Separate review
  attempts from first attempts. Derive accuracy from totals and handle zero attempts.
  Help, cancellation, invalid keys and redraws never count as attempts.
- Use `os.UserConfigDir`, `filepath.Join` and `encoding/json` for separate settings
  and progress files under `stave-tui`. Default missing files safely.
- Validate loaded data. Report malformed files without silently overwriting them.
  Serialize saves, write a temporary sibling file and close it before replacement.
  Surface save errors and finish pending saves on normal exit.

## Bubble Tea and keyboard behavior

- Use Bubble Tea v2 (`charm.land/bubbletea/v2`) and Lip Gloss v2
  (`charm.land/lipgloss/v2`). Follow Model / Update / View.
- Keep the active screen, overlay, dimensions, selection, answer buffer and
  practice session in the model. Avoid mutable package globals.
- Use `Init` for startup commands. Handle messages and transitions in `Update`.
  Run I/O through `tea.Cmd` and return typed result messages. Commands must
  capture stable input and leave model mutation to the update loop.
- Keep `View() tea.View` deterministic and free of side effects.
- Handle `tea.KeyPressMsg` and `tea.WindowSizeMsg`. Route each key once.
  Give the active overlay priority over the underlying exercise.
- Share binding definitions between event handling, on-screen hints and help.
  Display every active shortcut on its screen. Keep every action keyboard accessible.
- Use `h/j/k/l` and corresponding arrows for navigation, `Enter` to confirm or
  advance, `?` for help, `Esc` to dismiss, cancel or go back, and `q` to quit.
- Accept upper- and lowercase A–G directly in note prompts. For letter-only
  questions, submit immediately. When spelling matters, show accidental controls
  and confirm the complete answer with `Enter`.

## English and Simplified Chinese

- Ship every new or changed feature with both English and Simplified Chinese
  text. Translate musical terms consistently across menus, staff labels,
  generated prompts, feedback, help, shortcut hints and error messages.
- Keep translations in the UI. Preserve note spelling, notation symbols,
  grading rules and saved progress identifiers across languages.
- Support `Ctrl+L` on every screen and overlay. Switch immediately while
  preserving the current question, selection, pending input and progress.
- Test affected views in both languages. Check for missing translations,
  alignment and clipping at the minimum supported terminal size.

## Verification and code quality

- Put table-driven Go tests beside the package under test. Use independently
  written expected values for musical examples.
- Check treble E4–F5 and bass G2–A3 as outer lines. Verify C4 one ledger line
  below treble and one above bass, plus multiple ledger lines in both directions.
- Verify F major has Bb, F# major has E#, and B#3 sounds like C4.
  Check A harmonic minor for G# and A melodic minor for F# and G# ascending
  and F and G natural descending. Cover explicit naturals against a signature.
- Test seeded generation, candidate limits, grading, review and accounting.
  Use `t.TempDir()` for storage round trips, missing files and corrupt data.
- Drive `Update` with synthetic key and resize messages. Assert transitions,
  feedback, help dismissal, cancellation, quit and prevention of duplicate grading.
- Check plain-text views at fixed sizes for alignment, shortcut visibility,
  ASCII fallback and narrow layouts. Smoke-test terminal changes across platforms
  and report any platforms left unverified.
- Prefer the standard library. Justify new dependencies and review changes to
  `go.mod` and `go.sum`. Follow the Go version declared in the module.
- For Go changes, format touched files with `gofmt` and run `go vet ./...`
  and `go test ./...`. Run `go test -race ./...` for concurrency changes
  where supported. Report skipped checks and their reasons.

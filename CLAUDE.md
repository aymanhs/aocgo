# aocgo

Advent of Code in plain Go. One module, KISS: `kit/` (the library) and `YEAR/dNN/main.go` (one `package main` per puzzle) live together. Run-once programs: ease of use beats hardening, so **panic on bad input, no error returns**.

## Layout
- `kit/` single flat package: `Grid[T]` (+`Out` value for out-of-bounds, `At/Get/Set/Wrap/Find/FindAll/Neighbors`), `Point`, `Dirs4/8`, `Reach` (BFS), `Path`, `Dijkstra` (+`DijkstraAll`/`Back` for all best routes; `Iterate`/`Cycle` for repeating state), `Span`/`MergeSpans` (inclusive ranges), `Point3` (+`Dirs6/26`), `Scan`/`TryScan` (Sscanf that panics / returns bool) over any `comparable` state, `Ints/Abs/Input/Part` (+`P1/P2`), readers `Lines/Fields/IntLines/Sections/Runes/Digits/InputGrid`, and `Init`/`Done`.
- `kit.Init()` + `defer kit.Done()` at the top of main own the flags and the `time:` line (`-i FILE`, `-gif OUT`, `-ui`, `-cell N`, `-fps N`) so mains never touch `flag`/`os.Args`. `g.Frame()` / `g.Flood(dist)` record viz frames and are no-ops without `-gif`/`-ui`. Go 1.27 generic methods are used (`Grid[T].Flood`).
- `./aoc` runs everything: `./aoc [-y Y] [DAY]` (default today; fetches problem.md + input.txt, scaffolds main.go, runs t*.txt then input.txt, compares with `DAY/ans`), `./aoc answers` scrapes your answers from the site into `ans` (the only thing that writes `ans`), `./aoc check` re-verifies all stored answers, `./aoc fetch`. Prints answers + `time:` per file (only `part N:` lines are compared). The first unknown flag and everything after it (`-gif x.gif`, `--ui`, `-cell N`) go to the program, run uncaptured on input.txt; day goes before them. Refetches problem.md once part 1 is stored and Part Two is missing. Session cookie: `.env` (`SESSION=...`) or `$AOC_SESSION`.
- `YEAR/dNN/`: `main.go`, `input.txt`, `problem.md`, `t1.txt` (sample), `ans` (lines `input.txt part N: value`). input, problem.md, ans and .env are git-ignored (personal, not for redistribution). 2015-2025 data and answers were imported from ~/code/aoc and the GridLang repo's `.ans` files.

## Rules (from the owner)
- All puzzles are solved by the owner (2026 included), so writing solutions for any year is fine. A year-scoped helper that only one year uses (e.g. an Intcode VM) is a normal package under that year, not part of `kit`: `2019/intcode`.
- Never commit or push unless asked. No CI / GitHub Actions; local checks only (`go vet ./... && go test ./... && ./aoc check`).
- Step at a time: do the narrow thing asked, offer adjacent work as follow-ups.
- Keep the kit simple; resist adding API for hypothetical days. CLI over GUI, `az`/shell first, minimal deps (stdlib only here).
- Sibling project: ~/code/gridlang (the GridLang interpreter, which has its own Value-typed grid/search). The kit is deliberately NOT shared with it; `.ans` values are the common truth.

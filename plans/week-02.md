# Week 2: Idiomatic Go + Project 1 `taskr` (Dec 14–20, 2026)

**Goal:** write Go the way Go programmers do: small interfaces, wrapped errors, clean packages, a first look at generics and goroutines, JSON files, and table-driven tests. The week ends with **`taskr`**, your first portfolio project in its own GitHub repo.

Drills go in `exercises/week02/<name>/main.go` as before. From Day 5 on, drills come with `_test.go` files: run `go test ./exercises/week02/...`.

---

## Day 1 (Mon): Interfaces

**Read:** [Tour: Interfaces](https://go.dev/tour/methods/9) (pages 9–25) · [Go by Example: Interfaces](https://gobyexample.com/interfaces)

- [x] Drill `shapes2`: define a `Shape` interface (`Area`, `Perimeter`), put Week 1's `Rect` and `Circle` in one `[]Shape`, and print the total area
- [x] Drill `stringer`: give `Rect` a `String() string` method and see how `fmt.Println(r)` changes
- [x] Drill `typeswitch`: `describe(v any)` prints different text for `int`, `string`, `Shape` and anything else
- [x] Drill `reader`: count the bytes from any `io.Reader`, then call it with a `strings.Reader` and an `*os.File`. Same function, two sources

**Check yourself:** Why don't Go types need to say `implements`? Why are small interfaces (1–2 methods) better?

## Day 2 (Tue): Errors done properly

**Read:** [Go blog: Working with errors in Go 1.13](https://go.dev/blog/go1.13-errors) · [Go by Example: Errors](https://gobyexample.com/errors), [Custom Errors](https://gobyexample.com/custom-errors)

- [x] Drill `wrap`: `loadConfig` calls `readFile`, and each one adds context with `fmt.Errorf("...: %w", err)`. Print the full chain
- [x] Drill `sentinel`: `ErrNotFound`, checked with `errors.Is` through 2 layers of wrapping
- [x] Drill `customerr`: a `ValidationError{Field, Reason}` type, pulled back out with `errors.As`
- [x] Drill `panicrecover`: see when `panic` is right (almost never) and how `recover` in a deferred function works

**Check yourself:** `%w` vs `%v` in `Errorf`? `errors.Is` vs `errors.As`?

## Day 3 (Wed): Packages, layout, generics

**Read:** [How to write Go code](https://go.dev/doc/code) · [Tour: Generics](https://go.dev/tour/generics/1) · [Go by Example: Generics](https://gobyexample.com/generics)

- [ ] Drill `mathx`: move Week 1's `stats` into its own package `exercises/week02/mathx`, used by a `main` package. Exported (`Stats`) vs unexported (`sum`) names
- [ ] Drill `internalpkg`: try importing an `internal/` package from outside its parent and read the compiler error
- [ ] Drill `generics`: `Map[T, U any]`, `Filter[T any]` and `Sum[T int | float64]`. Rewrite Week 1's `filter` generically
- [ ] Drill `stack`: a generic `Stack[T]` with `Push`, `Pop() (T, bool)` and `Len`

**Check yourself:** What does `internal/` enforce? When are generics worth it, and when is a plain function clearer?

## Day 4 (Thu): Goroutines intro, files, JSON, flags

**Read:** [Tour: Concurrency](https://go.dev/tour/concurrency/1) (pages 1–5) · [Go by Example: JSON](https://gobyexample.com/json), [Command-Line Flags](https://gobyexample.com/command-line-flags)

- [ ] Drill `goroutines`: fetch 3 URLs at the same time with `sync.WaitGroup` and print each one's time and the total time
- [ ] Drill `channels`: a producer sends 1–10 on a channel, and a consumer squares and prints them
- [ ] Drill `jsonfile`: save a `[]Task` to `tasks.json` with struct tags (`json:"title"`), load it back, and handle a missing file
- [ ] Drill `flags`: `-name`, `-count` and `-loud` with the `flag` package. Compare with Week 1's `os.Args`

**Check yourself:** What happens if `main` returns before the goroutines finish? Why must JSON struct fields be exported?

## Day 5 (Fri): Testing

**Read:** [Go by Example: Testing and Benchmarking](https://gobyexample.com/testing-and-benchmarking) · [Go wiki: Table-driven tests](https://go.dev/wiki/TableDrivenTests)

- [ ] Test `parseAge` (Week 1's quiz Q4) with a table of good and bad inputs, using `t.Run` subtests
- [ ] Test the `contacts` `Book` methods: Add, a duplicate, an empty name, Find a missing contact, Delete
- [ ] Test `mathx.Stats`, including the empty input case
- [ ] Coverage: `go test -cover ./...` and `go test -coverprofile=c.out` then `go tool cover -html=c.out`
- [ ] One benchmark: `fibLoop` vs `fibRecursive` with `go test -bench .`

**Check yourself:** Why table-driven tests? What does `t.Fatal` do that `t.Error` doesn't?

## Day 6 (Sat, 5–6 h): Build `taskr`

A command-line to-do app in **its own repo** (`~/www/taskr`, pushed to GitHub as `taskr`).

```
taskr add "Buy milk" --priority high
taskr list
taskr list --status pending
taskr done 3
taskr delete 3
```

- [ ] `go mod init github.com/<you>/taskr`, layout: `main.go` plus `internal/task` (the `Task` type and logic) and `internal/storage`
- [ ] `Task{ID, Title, Priority, Done, CreatedAt}`, priority is low / medium / high
- [ ] A `Storage` interface (`Load() ([]Task, error)`, `Save([]Task) error`) with a JSON implementation saving to `~/.taskr.json`
- [ ] A missing file means an empty list. A corrupt file gives a clear error, never a panic
- [ ] Subcommands with `os.Args[1]` plus a `flag.NewFlagSet` per command
- [ ] Commit in small steps

## Day 7 (Sun): Finish `taskr` + review

- [ ] Table-driven tests for the task logic (add, done, delete, filter) using an in-memory fake `Storage`. That's why it's an interface
- [ ] `go vet ./...` and `gofmt -l .` are clean, and `go test -cover ./...` shows 70% or more on `internal/task`
- [ ] README: what it does, how to install (`go install`), usage examples
- [ ] Push to GitHub
- [ ] Stretch: Cobra for commands, due dates with an overdue warning, cross-compiled binaries (`GOOS=windows go build`)
- [ ] Learning log: Week 2 entry

### Self-check before Week 3

- [ ] I can define an interface and explain why `*os.File` and `strings.Reader` both satisfy `io.Reader`
- [ ] I can wrap an error with `%w` and check it with `errors.Is` / `errors.As`
- [ ] I can write a table-driven test with subtests
- [ ] I can read and write a JSON file with struct tags
- [ ] I can explain what `sync.WaitGroup` is for

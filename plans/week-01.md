# Week 1: Core language (Dec 8–14, 2026)

**Goal:** read and write basic Go without looking up syntax. By Sunday you finish A Tour of Go (Basics + Methods) and about 20 small drills.

**Rhythm:** about 1 h reading, then 2–3 h typing drills. Every drill lives in its own folder with a `main.go`:

```bash
# one-time, at the repo root (Day 1)
go mod init github.com/<your-github-username>/nhutnq-roadmap-golang

# every drill
mkdir -p exercises/week01/fizzbuzz
# write exercises/week01/fizzbuzz/main.go
go run ./exercises/week01/fizzbuzz
```

Before you ask for a review: `gofmt -l . && go vet ./...` should print nothing.

---

## Day 1 (Mon): Setup and the toolchain

**Read:** [Tour of Go: Basics → Packages, variables, and functions](https://go.dev/tour/basics/1)

- [x] Install the latest stable Go from https://go.dev/dl (Linux tarball → `/usr/local/go`, then add `export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin` to `~/.bashrc`)
- [x] `go version` and `go env GOPATH` work in a new terminal
- [x] VS Code: install the **Go** extension, then run "Go: Install/Update Tools" from the Command Palette (installs `gopls`, `dlv`, `staticcheck`)
- [x] `go mod init` at the repo root (see above). Open `go.mod` and read what it contains
- [x] Drill `hello`: print "Hello, Go!" and today's date using `time.Now().Format("2006-01-02")`. Find out why Go uses 2006-01-02
- [ ] Try all 5 commands on `hello`: `go run`, `go build` (run the binary), `go fmt` (mess up the indentation first), `go vet`, `go doc fmt.Println`
- [x] Drill `greet`: read a name from `os.Args`. Print "Hello, <name>!" or a usage message if none was given
- [x] Commit: `week1 day1: toolchain + hello`

**Check yourself:** What is the difference between `go run` and `go build`? What does `go.mod` record?

## Day 2 (Tue): Types, zero values, control flow

**Read:** Tour Basics (types → constants) + [Flow control](https://go.dev/tour/flowcontrol/1)

- [x] Drill `zerovalues`: declare one variable of each type (`int`, `float64`, `string`, `bool`, pointer, slice, map) without assigning, and print them with `%v` and `%#v`
- [x] Drill `convert`: Celsius ↔ Fahrenheit converter. Read `-c 30` or `-f 86` from `os.Args`, parse with `strconv.ParseFloat`, handle a bad number
- [x] Drill `fizzbuzz`: 1–100, using a `switch` with no condition (`switch { case ...: }`)
- [x] Tour exercise: [Loops and Functions](https://go.dev/tour/flowcontrol/8) (Newton's square root). Stop when the change is smaller than 1e-10
- [x] Drill `deferorder`: `defer` 3 prints inside a loop and predict the order *before* running it. Then defer a function that reads a variable you change after the defer. Explain the result
- [x] Commit

**Check yourself:** What are the zero values of a map and a slice, and which one can you safely write to? Why does Go have only `for`?

## Day 3 (Wed): Functions

**Read:** [Go by Example: Functions → Closures](https://gobyexample.com/functions) (Functions, Multiple Return Values, Variadic, Closures, Recursion)

- [ ] Drill `divide`: `func divide(a, b float64) (float64, error)`. Return an error for division by zero, and handle it in `main` with `if err != nil`
- [ ] Drill `stats`: `func stats(nums ...float64) (min, max, avg float64)` with named returns. Call it with literals and with a slice (`nums...`)
- [ ] Drill `counter`: write `func makeCounter() func() int`. Show that two counters keep separate state
- [ ] Drill `fib`: Fibonacci done recursively and iteratively. Time both for n=40 with `time.Since`
- [ ] Commit

**Check yourself:** When do named returns help, and when do they hurt readability? What does a closure capture?

## Day 4 (Thu): Arrays, slices, maps

**Read:** [Tour: More types (slices, maps)](https://go.dev/tour/moretypes/7) + the blog post [Go Slices: usage and internals](https://go.dev/blog/slices-intro)

- [ ] Drill `slicecap`: append 20 ints to an empty slice and print `len` and `cap` after each append. Describe the growth pattern
- [ ] Drill `aliasing`: `a := []int{1,2,3,4,5}; b := a[1:3]`. Change `b[0]`, then `append` to `b`, printing `a` after each step. Explain why `a` changed. Fix it with `copy` or a full slice expression `a[1:3:3]`
- [ ] Drill `sliceutils`: `reverse([]int)`, `dedupe([]string) []string` (keep order), `filter(nums []int, keep func(int) bool) []int`
- [ ] Tour exercises: [Slices](https://go.dev/tour/moretypes/18) and [Maps](https://go.dev/tour/moretypes/23) (WordCount)
- [ ] Drill `wordfreq`: read a text file, then print the top 10 words by count. Sort with `sort.Slice` or `slices.SortFunc`
- [ ] Commit

**Check yourself:** What 3 fields make up a slice header? What happens when you read a missing key from a map? How do you tell "missing" from "zero" (`v, ok := m[k]`)?

## Day 5 (Fri): Pointers, structs, methods

**Read:** Tour: [Pointers & structs](https://go.dev/tour/moretypes/1) + [Methods](https://go.dev/tour/methods/1) (up to Interfaces)

- [ ] Drill `pointers`: write `func double(x int)` and `func doublePtr(x *int)`, then show which one changes the caller's value
- [ ] Drill `bank`: an `Account` struct with `Owner`, `Balance`. Add methods `Deposit(amount)` and `Withdraw(amount) error` (error if there isn't enough money)
  - First write `Deposit` with a **value** receiver and watch it "not work". Then fix it with a pointer receiver and explain why
- [ ] Drill `shapes`: `Rect` and `Circle` structs, each with `Area()` and `Perimeter()`. Store them in a slice (peek at interfaces; the deep dive is next week)
- [ ] Drill `embed`: a `Person` struct embedded in an `Employee`. Call a `Person` method on an `Employee`
- [ ] Commit

**Check yourself:** Rule of thumb for value vs pointer receivers? Can a nil pointer have a method called on it?

## Day 6 (Sat, 5–6 h): Finish the Tour + mini-project

- [ ] Finish the remaining Tour of Go pages you skipped in Basics and Methods (skip Generics and Concurrency, they come next week)
- [ ] 6–8 easy problems on [Exercism's Go track](https://exercism.org/tracks/go). Install the CLI so you run the tests locally
- [ ] **Mini-project `contacts`** (2–3 h): an in-memory contact book with a menu loop in the terminal (`bufio.Scanner` on stdin)
  - `Contact{Name, Phone, Email}`, stored in `map[string]Contact`
  - Commands: `add`, `list` (sorted by name), `find <name>`, `delete <name>`, `quit`
  - Validate input: an empty name returns an error, and so does a duplicate. Never panic
  - Split logic into functions and methods on a `Book` struct so `main` stays short
- [ ] Commit

## Day 7 (Sun): Review and reflect

- [ ] Re-read your code from Days 1–6. Fix anything you would now write differently
- [ ] Ask Claude to "review week 1" and work through the feedback
- [ ] Write the Week 1 entry in [LEARNING_LOG.md](../LEARNING_LOG.md)
- [ ] Skim next week's topics: interfaces, errors, packages, generics, goroutines, JSON, testing

### Self-check before Week 2 (answer without looking anything up)

- [ ] I can write a struct with pointer-receiver methods and explain why they're pointers
- [ ] I can explain why appending to a sub-slice can change the original slice
- [ ] I can return and handle an `error` the idiomatic way
- [ ] I can write a closure that keeps state
- [ ] I know what `go vet` and `gofmt` do, and my code passes both

Any box unticked → spend Monday redoing those drills before starting Week 2.

# nhutnq-roadmap-golang

My workspace for the 10-week **Go Backend & DevOps** roadmap ([roadmap doc](https://claude.ai/artifact/6vxXKMibkRHx49yDkVKGEi)).

Started: 2026-12-08 · Budget: ~25 h/week

## Progress

| Week | Topic | Project | Plan | Status |
| --- | --- | --- | --- | --- |
| 1 | Core language | drills | [week-01](plans/week-01.md) | Done (self-check skipped) |
| 2 | Idiomatic Go | `taskr` CLI | [week-02](plans/week-02.md) | Ready |
| 3 | HTTP and APIs | GoShop v1 | | Not started |
| 4 | PostgreSQL | GoShop v1 | | Not started |
| 5 | Auth, testing, clean architecture | GoShop v2 | | Not started |
| 6 | Concurrency + Redis | crawler, GoShop v3 | | Not started |
| 7 | Docker + CI/CD | GoShop v4 | | Not started |
| 8 | Microservices + gRPC | GoShop capstone | | Not started |
| 9 | Kubernetes + observability | GoShop capstone | | Not started |
| 10 | Cloud, Terraform, interview prep | GoShop live | | Not started |

## How a day works

1. Open `plans/week-XX.md` and find today's section (or ask Claude: "start day N").
2. Spend about 1 hour on the concept reading, then build the drills in `exercises/`.
3. Run `go vet ./... && gofmt -l .` and ask Claude to "review" your code.
4. Tick the boxes and commit: `git commit -m "week1 day2: control flow drills"`.

## Layout

```
plans/          one plan per week, day by day
exercises/      small drills: exercises/week01/fizzbuzz/main.go
LEARNING_LOG.md written every Sunday
```

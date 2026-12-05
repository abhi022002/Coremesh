# Coremesh

[![Go CI](https://github.com/abhi022002/Coremesh/actions/workflows/go-ci.yml/badge.svg?branch=main)](https://github.com/abhi022002/Coremesh/actions/workflows/go-ci.yml)

A hands-on path from Go fundamentals to distributed backend systems, built one reviewed pull request at a time.

Coremesh runs like a small engineering team. Every change starts as an issue, lands as a pull request, passes CI, and gets a code review before it reaches `main`. Working code is only part of the goal. The other part is learning to write code that someone else wants to approve.

## How work flows

```
issue ──▶ branch on your fork ──▶ pull request ──▶ CI (Go Tests) ──▶ review ──▶ merge
                                       ▲                                 │
                                       └────────── address comments ◀────┘
```

1. **Pick an issue.** Each assignment is a GitHub issue. Comment on it before you start.
2. **Branch on your fork.** Name it `<your-initials>/<issue-number>-<short-topic>`, for example `sr/12-worker-pool`.
3. **Build it.** Include code, tests and a module README (see [Every assignment includes](#every-assignment-includes)).
4. **Open a pull request** against `main` and fill in every section of the template. Write `Closes #<issue>` so the issue closes on merge; a PR with no linked open issue cannot merge.
5. **CI must pass.** `Go Tests` runs gofmt, `go vet`, race-enabled tests and a build. `Linked Issue` checks the PR closes an open issue.
6. **Review.** Expect comments. Push fixes to the same branch; resolve each thread once it's addressed.
7. **Merge.** The maintainer squash-merges once it's approved.

`main` is protected: nothing is pushed to it directly, and nothing merges without a linked issue, a green CI run and an approval.

## Getting started

You need [Go 1.24+](https://go.dev/dl/) and Git.

```sh
# Fork on GitHub first, then:
git clone git@github.com:<your-username>/Coremesh.git
cd Coremesh
git remote add upstream git@github.com:abhi022002/Coremesh.git

go run ./cmd/coremesh
```

Before every push, run the same checks CI runs:

```sh
gofmt -l .            # must print nothing
go vet ./...
go test -race ./...
```

Keep your fork current before starting new work:

```sh
git checkout main
git pull upstream main
git push origin main
```

## Roadmap

Four phases over roughly six and a half months. The pace bends around exams; finishing each module properly matters more than the calendar.

### Phase 1: Go foundations (weeks 1–5)

| Module | Topics | Deliverable |
|---|---|---|
| `00-go-basics` | Types, slices, maps, structs, methods, interfaces, errors, packages, modules, table-driven tests | CLI word-frequency counter with tests |
| `01-go-concurrency` | Goroutines, channels, `select`, `sync.Mutex`/`WaitGroup`/`Once`, `context`, the race detector | Concurrent file downloader with cancellation and timeouts |
| `02-data-structures` | Generics, linked list, stack, queue, heap, hash map, LRU cache, benchmarks | Generic LRU cache with benchmarks |

### Phase 2: Building services (weeks 6–14)

| Module | Topics | Deliverable |
|---|---|---|
| `03-http-server` | `net/http`, handlers, routing, middleware, JSON, structured logging (`log/slog`), graceful shutdown | HTTP server with logging and recovery middleware |
| `04-rest-apis` | Resource design, status codes, validation, pagination, versioning, `httptest` | CRUD API for a todo/notes service, fully tested |
| `05-aerospike` | Namespaces, sets, records and bins, primary-key reads and writes, TTLs, generation checks (optimistic concurrency), batch reads, secondary indexes, map and list operations, the Go client | Move the API from in-memory storage to Aerospike |
| `06-postgresql` | Relational modelling, migrations, `pgx`, joins, transactions, indexes, connection pools, `EXPLAIN` | Add relational data to the API in Postgres; write up when you'd pick Postgres over Aerospike and why |
| `07-redis` | Data types, TTLs, cache-aside, invalidation, atomic counters | Add caching in front of Postgres and measure the difference |

### Phase 3: Production readiness (weeks 15–19)

| Module | Topics | Deliverable |
|---|---|---|
| `08-kafka` | Topics, partitions, producers, consumer groups, offsets, at-least-once delivery, idempotent consumers | Event pipeline: API publishes events, a worker consumes them |
| `09-docker` | Dockerfiles, multi-stage builds, Docker Compose, health checks, config via env vars | Run the API, Aerospike, Postgres, Redis and Kafka with one `docker compose up` |

### Phase 4: Systems thinking (weeks 20–26)

| Module | Topics | Deliverable |
|---|---|---|
| `10-system-design` | Scalability, load balancing, caching layers, replication, sharding, CAP, writing design docs | Design docs for two systems before building them |
| `11-distributed-systems` | Consistency models, consistent hashing, leader election, Raft basics, retries, idempotency | Consistent-hashing ring with node add/remove |

### Projects

Projects pull several modules together. Each starts with a short design doc in its README before any code.

| Project | Builds on | What it teaches |
|---|---|---|
| `projects/concurrent-worker-pool` | 01 | Bounded concurrency, backpressure, graceful shutdown |
| `projects/url-shortener` | 03–05, 07 | End-to-end service: API, Aerospike storage with TTLs, caching |
| `projects/rate-limiter` | 01, 07 | Token bucket and sliding window, local and Redis-backed |
| `projects/job-queue` | 06, 08, 09 | Durable background jobs, retries, dead-letter handling |
| `projects/distributed-cache` | 10, 11 | Partitioning, replication, node failure |

## Every assignment includes

- **The implementation**, in its module or project folder.
- **Tests** covering normal cases, edge cases and failure paths. Concurrent code must pass `go test -race`.
- **A README** explaining the design: what you built, why you chose this approach, and what you'd change with more time.
- **Time and space complexity** wherever it applies.
- **Problems you hit and how you solved them.** This is often the most useful part of the PR.

## What review looks for

- **Correctness:** does it handle empty input, bad input and failures, not just the happy path?
- **Error handling:** errors returned with context (`fmt.Errorf("doing x: %w", err)`), never silently dropped.
- **Concurrency safety:** no data races, no leaked goroutines, cancellation respected.
- **API design:** clear names, sensible status codes, consistent request and response shapes.
- **Database use:** correct transactions, no N+1 queries, indexes where queries need them.
- **Code organisation:** small packages with clear responsibilities, nothing exported that doesn't need to be.
- **Tests:** they fail when the code is wrong, and they're readable.

## Repository layout

```
Coremesh/
├── cmd/coremesh/          # entry point
├── 00-go-basics/          # one folder per module, added as each module starts
├── …
├── 11-distributed-systems/
├── projects/              # capstone projects
└── .github/
    ├── workflows/
    │   ├── go-ci.yml
    │   └── pr-linked-issue.yml
    ├── pull_request_template.md
    └── CODEOWNERS
```

## Progress

- [ ] 00 · Go basics
- [ ] 01 · Concurrency
- [ ] 02 · Data structures
- [ ] 03 · HTTP server
- [ ] 04 · REST APIs
- [ ] 05 · Aerospike
- [ ] 06 · PostgreSQL
- [ ] 07 · Redis
- [ ] 08 · Kafka
- [ ] 09 · Docker
- [ ] 10 · System design
- [ ] 11 · Distributed systems
- [ ] Project · Concurrent worker pool
- [ ] Project · URL shortener
- [ ] Project · Rate limiter
- [ ] Project · Job queue
- [ ] Project · Distributed cache

## License

[MIT](LICENSE)

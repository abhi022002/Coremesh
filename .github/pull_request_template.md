## What does this PR do?

<!--
One or two sentences.
REQUIRED: link an open issue below (Closes / Fixes / Resolves #<number>).
The "Linked Issue" check blocks the merge without one.
-->

Closes #

## How does it work?

<!--
Explain the approach, not the line-by-line code.
- Key design decisions and why you made them
- Alternatives you considered and why you rejected them
- Any trade-offs (simplicity vs performance, memory vs speed, ...)
-->

## How to test

<!-- Exact commands a reviewer can run, plus expected output. -->

```sh
go test -race ./...
```

## Complexity (if applicable)

<!-- For algorithms / data structures. Delete this section otherwise. -->

- Time:
- Space:

## Checklist

- [ ] `gofmt -l .` prints nothing
- [ ] `go vet ./...` passes
- [ ] `go test -race ./...` passes locally
- [ ] `buf lint` passes (if any `.proto` changed)
- [ ] Added or updated tests for the new behaviour (including edge cases and failure paths)
- [ ] Every error is handled or returned with context (`fmt.Errorf("...: %w", err)`), none silently ignored
- [ ] No goroutine leaks; shared state is protected (mutex/channels) and the race detector is clean
- [ ] Updated the README / docs if behaviour or usage changed
- [ ] I reviewed my own diff before requesting review

## What I learned / problems I hit

<!-- What was new to you, what broke, how you debugged it. This is the most important part. -->

## Questions for the reviewer

<!-- Anything you're unsure about or want specific feedback on. -->

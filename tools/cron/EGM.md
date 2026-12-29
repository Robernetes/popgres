# Cron

## Overview
A scheduler that runs functions with crontab expressions. In a cluster, a claim function makes sure that each scheduled run happens in a single node.

## Interface
- `New() *Cron` (`cron.go`): ticks every minute, in UTC.
- `Cron`: `Add`, `MustAdd` (panics on error), `Remove`, `RemoveAll`, `Jobs`, `Total`, `Start`, `Stop`, `HasStarted`, `SetInterval`, `SetTimezone`, `SetClaimFunc`.
- `ClaimFunc func(jobId string, slot time.Time) bool`: called before each scheduled run.
- `Job` (`job.go`): `Id`, `Expression`, `Run`, `MarshalJSON`.
- `NewSchedule(cronExpr) (*Schedule, error)`, `Schedule.IsDue(*Moment)`, `NewMoment(time.Time)` (`schedule.go`).

## Invariants
- An expression has exactly 5 segments separated by one space, or is a macro: `@yearly`, `@annually`, `@monthly`, `@weekly`, `@daily`, `@midnight`, `@hourly`. Segments accept `*`, ranges, steps and lists. Names such as `MON` and the value 7 for Sunday are not valid.
- All five segments must match for a job to be due, the day of the month and the day of the week too.
- `Job.Expression` returns the expanded expression, not the macro.
- Adding a job with an existing id replaces it. A nil function is an error.
- The first tick is aligned with the interval, so `HasStarted` is false between `Start` and that tick.
- If a claim function is set, a scheduled job runs only if it returns true. The `slot` is the tick time truncated to the interval, so it is the same in all nodes. `Job.Run` does not use the claim.
- Each run has its own goroutine. A run does not wait for the previous one of the same job, and panics are recovered.

## Side Effects
- `Start` creates a timer, a ticker and a goroutine. `Stop` ends them but not the jobs that are already running.
- Runs the registered functions and the claim function in new goroutines.

## Verification
- Run: `go test ./tools/cron/...`

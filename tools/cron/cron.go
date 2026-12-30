// Package cron implements a crontab-like service to execute and schedule
// repeative tasks/jobs.
//
// Example:
//
//	c := cron.New()
//	c.MustAdd("dailyReport", "0 0 * * *", func() { ... })
//	c.Start()
package cron

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/Robernetes/popgres/tools/routine"
)

// Cron is a crontab-like struct for tasks/jobs scheduling.
//
// popgres: the claim field (see ClaimFunc)
type Cron struct {
	timezone   *time.Location
	ticker     *time.Ticker
	startTimer *time.Timer
	tickerDone chan struct{} // closed on stop (nil if not started)
	jobs       []*Job
	interval   time.Duration
	claim      ClaimFunc
	mux        sync.RWMutex
}

// ClaimFunc is called before running a scheduled job.
//
// slot is the scheduled tick time (truncated to the cron interval) and
// it is the same for all instances with the same schedule.
//
// The job execution is skipped if it returns false (eg. because the job
// was already executed for the same slot by another app instance).
//
// popgres: used to run each scheduled job by a single app instance (node)
type ClaimFunc func(jobId string, slot time.Time) bool

// New create a new Cron struct with default tick interval of 1 minute
// and timezone in UTC.
//
// You can change the default tick interval with Cron.SetInterval().
// You can change the default timezone with Cron.SetTimezone().
func New() *Cron {
	return &Cron{
		interval: 1 * time.Minute,
		timezone: time.UTC,
		jobs:     []*Job{},
	}
}

// SetInterval changes the current cron tick interval
// (it usually should be >= 1 minute).
func (c *Cron) SetInterval(d time.Duration) {
	// update interval
	c.mux.Lock()
	wasStarted := c.ticker != nil
	c.interval = d
	c.mux.Unlock()

	// restart the ticker
	if wasStarted {
		c.Start()
	}
}

// SetClaimFunc registers an optional function that is called before
// running each scheduled job (see [ClaimFunc]).
//
// It is not called for the jobs that are executed manually with [Job.Run].
func (c *Cron) SetClaimFunc(fn ClaimFunc) {
	c.mux.Lock()
	defer c.mux.Unlock()

	c.claim = fn
}

// SetTimezone changes the current cron tick timezone.
func (c *Cron) SetTimezone(l *time.Location) {
	c.mux.Lock()
	defer c.mux.Unlock()

	c.timezone = l
}

// MustAdd is similar to Add() but panic on failure.
func (c *Cron) MustAdd(jobId string, cronExpr string, run func()) {
	if err := c.Add(jobId, cronExpr, run); err != nil {
		panic(err)
	}
}

// Add registers a single cron job.
//
// If there is already a job with the provided id, then the old job
// will be replaced with the new one.
//
// cronExpr is a regular cron expression, eg. "0 */3 * * *" (aka. at minute 0 past every 3rd hour).
// Check cron.NewSchedule() for the supported tokens.
func (c *Cron) Add(jobId string, cronExpr string, fn func()) error {
	if fn == nil {
		return errors.New("failed to add new cron job: fn must be non-nil function")
	}

	schedule, err := NewSchedule(cronExpr)
	if err != nil {
		return fmt.Errorf("failed to add new cron job: %w", err)
	}

	c.mux.Lock()
	defer c.mux.Unlock()

	// remove previous (if any)
	c.jobs = slices.DeleteFunc(c.jobs, func(j *Job) bool {
		return j.Id() == jobId
	})

	// add new
	c.jobs = append(c.jobs, &Job{
		id:       jobId,
		fn:       fn,
		schedule: schedule,
	})

	return nil
}

// Remove removes a single cron job by its id.
func (c *Cron) Remove(jobId string) {
	c.mux.Lock()
	defer c.mux.Unlock()

	if c.jobs == nil {
		return // nothing to remove
	}

	c.jobs = slices.DeleteFunc(c.jobs, func(j *Job) bool {
		return j.Id() == jobId
	})
}

// RemoveAll removes all registered cron jobs.
func (c *Cron) RemoveAll() {
	c.mux.Lock()
	defer c.mux.Unlock()

	c.jobs = []*Job{}
}

// Total returns the current total number of registered cron jobs.
func (c *Cron) Total() int {
	c.mux.RLock()
	defer c.mux.RUnlock()

	return len(c.jobs)
}

// Jobs returns a shallow copy of the currently registered cron jobs.
func (c *Cron) Jobs() []*Job {
	c.mux.RLock()
	defer c.mux.RUnlock()

	copy := make([]*Job, len(c.jobs))
	for i, j := range c.jobs {
		copy[i] = j
	}

	return copy
}

// Stop stops the current cron ticker (if not already).
//
// You can resume the ticker by calling Start().
func (c *Cron) Stop() {
	c.mux.Lock()
	defer c.mux.Unlock()

	c.stop()
}

// stop is the same as Stop but it must be called with the locked mutex.
//
// popgres: it doesn't wait for the ticker goroutine, because
// it could be waiting for the same mutex to run the due jobs
func (c *Cron) stop() {
	if c.startTimer != nil {
		c.startTimer.Stop()
		c.startTimer = nil
	}

	if c.tickerDone != nil {
		close(c.tickerDone)
		c.tickerDone = nil
	}

	if c.ticker != nil {
		c.ticker.Stop()
		c.ticker = nil
	}
}

// Start starts the cron ticker.
//
// Calling Start() on already started cron will restart the ticker.
func (c *Cron) Start() {
	c.mux.Lock()
	defer c.mux.Unlock()

	c.stop()

	done := make(chan struct{})
	c.tickerDone = done

	// delay the ticker to start at 00 of 1 c.interval duration
	now := time.Now()
	next := now.Add(c.interval).Truncate(c.interval)
	delay := next.Sub(now)

	c.startTimer = time.AfterFunc(delay, func() {
		c.mux.Lock()
		if c.tickerDone != done {
			c.mux.Unlock()
			return // stopped or restarted in the meantime
		}
		ticker := time.NewTicker(c.interval)
		c.ticker = ticker
		c.mux.Unlock()

		// run immediately at 00
		c.runDue(time.Now())

		// run after each tick
		routine.FireAndForget(func() {
			for {
				select {
				case <-done:
					return
				case t := <-ticker.C:
					c.runDue(t)
				}
			}
		})
	})
}

// HasStarted checks whether the current Cron ticker has been started.
func (c *Cron) HasStarted() bool {
	c.mux.RLock()
	defer c.mux.RUnlock()

	return c.ticker != nil
}

// runDue runs all registered jobs that are scheduled for the provided time.
func (c *Cron) runDue(t time.Time) {
	c.mux.RLock()
	defer c.mux.RUnlock()

	moment := NewMoment(t.In(c.timezone))

	// popgres: the due jobs are claimed before running (see SetClaimFunc)
	slot := t.Truncate(c.interval)
	claim := c.claim

	for _, j := range c.jobs {
		if j.schedule.IsDue(moment) {
			if claim == nil {
				routine.FireAndForget(j.Run)
				continue
			}

			routine.FireAndForget(func() {
				if claim(j.id, slot) {
					j.Run()
				}
			})
		}
	}
}

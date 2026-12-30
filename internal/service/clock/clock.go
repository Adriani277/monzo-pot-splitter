// Package clock is the IO service for the current time.
package clock

import "time"

// Clock is the time-source trait.
type Clock interface {
	Now() time.Time
}

// SystemClock reads the process clock.
type SystemClock struct{}

// Now returns the current time.
func (SystemClock) Now() time.Time {
	return time.Now()
}

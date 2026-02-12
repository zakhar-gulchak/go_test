package clock

import "time"

type Clock interface {
	Now() time.Time
}

type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now() }

type FakeClock struct {
	FixedTime time.Time
}

func (c *FakeClock) Now() time.Time {
	t := c.FixedTime
	c.FixedTime = c.FixedTime.Add(time.Microsecond)
	return t
}

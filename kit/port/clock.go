package port

import "time"

// Clock returns the current time; the composition root passes time.Now, tests pass a fake.
type Clock func() time.Time

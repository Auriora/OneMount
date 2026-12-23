package graph

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// SaveError deliberately excludes the body and upload URL. The durable
// scheduler, not an HTTP retry loop, owns conditional write retries.
type SaveError struct {
	Status int
	Delay  time.Duration
}

func (e *SaveError) Error() string { return fmt.Sprintf("save HTTP %d", e.Status) }

func SaveResponseError(response *http.Response) error {
	e := &SaveError{Status: response.StatusCode}
	value := response.Header.Get("Retry-After")
	if seconds, err := strconv.ParseUint(value, 10, 32); err == nil {
		e.Delay = time.Duration(seconds) * time.Second
	} else if date, err := http.ParseTime(value); err == nil {
		e.Delay = time.Until(date)
	}
	return e
}

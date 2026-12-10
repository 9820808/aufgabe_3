package store

import "time"

// MethodStats sind die gesammelten Laufzeiten eines Verfahrens (S-A5).
type MethodStats struct {
	Requests       int           `json:"requests"`
	Iterations     int64         `json:"iterations"`
	TotalDuration  time.Duration `json:"totalDurationNs"`
	NsPerIteration float64       `json:"nsPerIteration"`
}

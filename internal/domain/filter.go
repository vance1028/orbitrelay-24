package domain

import "strings"

type TelemetryJobFilter struct {
	MissionID string
	Status    TelemetryJobStatus
	Search    string
}

func (f TelemetryJobFilter) Normalize() TelemetryJobFilter {
	f.MissionID = strings.TrimSpace(f.MissionID)
	f.Search = strings.TrimSpace(strings.ToLower(f.Search))
	return f
}

func (f TelemetryJobFilter) Matches(s TelemetryJob) bool {
	f = f.Normalize()
	if f.MissionID != "" && s.MissionID != f.MissionID {
		return false
	}
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	if f.Search != "" && !strings.Contains(strings.ToLower(s.TaskCode), f.Search) {
		return false
	}
	return true
}

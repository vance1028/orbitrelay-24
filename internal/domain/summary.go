package domain

func StatusCounts(telemetry_jobs []TelemetryJob) map[TelemetryJobStatus]int {
	counts := make(map[TelemetryJobStatus]int)
	for _, task := range telemetry_jobs {
		counts[task.Status]++
	}
	return counts
}

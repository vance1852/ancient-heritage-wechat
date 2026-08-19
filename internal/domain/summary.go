package domain

func StatusCounts(treatment_tasks []TreatmentTask) map[TreatmentTaskStatus]int {
	counts := make(map[TreatmentTaskStatus]int)
	for _, task := range treatment_tasks {
		counts[task.Status]++
	}
	return counts
}

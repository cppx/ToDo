package main

type Stats struct {
	Files      int
	Categories int
	Tasks      int
	Urgent     int
}

func BuildStats(items []Item, fileCount int) Stats {
	var s Stats
	s.Files = fileCount

	for _, item := range items {
		if item.Type == Category {
			s.Categories++
		}
		if item.Type == Task {
			s.Tasks++
		}
		if item.Status == StatusUrgent {
			s.Urgent++
		}
	}

	return s
}

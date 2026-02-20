package main

import (
	"bufio"
	"os"
	"strings"
)

func ParseFile(path string) ([]Item, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var items []Item
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		item := Item{
			File: path,
			Raw:  line,
		}

		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			item.Type = Task
		} else {
			item.Type = Category
		}

		switch {
		case strings.HasPrefix(trimmed, "+"):
			item.Status = StatusDone
		case strings.HasPrefix(trimmed, "-"):
			item.Status = StatusCancelled
		case strings.HasPrefix(trimmed, "~"):
			item.Status = StatusPaused
		case strings.HasPrefix(trimmed, "!"):
			item.Status = StatusUrgent
		default:
			item.Status = StatusNormal
		}

		items = append(items, item)
	}

	return items, scanner.Err()
}

package main

import (
	"fmt"
)

func main() {
	dir, err := ReadConfig("todo.ini")
	if err != nil {
		fmt.Println("Config error:", err)
		return
	}

	files, err := FindTodoFiles(dir)
	if err != nil {
		fmt.Println("Directory scan error:", err)
		return
	}

	var allItems []Item

	for _, f := range files {
		items, err := ParseFile(f)
		if err != nil {
			fmt.Println("File parse error:", err)
			return
		}
		allItems = append(allItems, items...)
	}

	stats := BuildStats(allItems, len(files))

	fmt.Println("Summary:")
	fmt.Println("Files:", stats.Files)
	fmt.Println("Categories:", stats.Categories)
	fmt.Println("Tasks:", stats.Tasks)
	fmt.Println("Urgent tasks:", stats.Urgent)
}

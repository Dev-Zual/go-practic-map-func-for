package main

import (
	"fmt"
)

func main() {

	students := map[string]int{
		"Rahim": 85,
		"Karim": 75,
		"Jamal": 90,
		"Kamal": 80,
		"Rana":  85,
	}

	displayStudents(students)
	average := getAverage(students)

	highestMark := findHighestMark(students)

	fmt.Println("highest mark", highestMark)
	fmt.Println("Aerage number: ", average)

}

func displayStudents(students map[string]int) {
	for student, mark := range students {
		fmt.Println(student, mark)
	}
}

func getAverage(students map[string]int) float64 {

	var sum int
	for _, mark := range students {
		sum += mark
	}

	average := sum / len(students)
	return float64(average)

}

func findHighestMark(students map[string]int) int {

	var highestMark int

	for _, mark := range students {
		if mark > highestMark {
			highestMark = mark
		}
	}
	return highestMark

}

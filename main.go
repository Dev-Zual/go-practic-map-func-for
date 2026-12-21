package main

import (
	"fmt"
	"strings"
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

	lowestMark := findLowestMark(students)

	passCount := countPass(students)

	fmt.Println("highest mark", highestMark)
	fmt.Println("Aerage number: ", average)
	fmt.Println("Lowest mark", lowestMark)
	fmt.Println("pass students", passCount)

	searhStudent(students)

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

	return float64(sum) / float64(len(students))

}

func findHighestMark(students map[string]int) int {

	highestMark := -1

	for _, mark := range students {
		if mark > highestMark {
			highestMark = mark
		}
	}
	return highestMark

}

func searhStudent(students map[string]int) {
	fmt.Print("enter a student name: ")
	var name string
	fmt.Scan(&name)
	// for student, mark := range students {
	// 	if strings.EqualFold(student, name) {
	// 		fmt.Println(student, mark)
	// 		return
	// 	}

	// }
	// fmt.Println("student does not exist!")

	name = strings.ToLower(name)

	normalizedStudents := make(map[string]string)

	for student := range students {
		normalizedStudents[strings.ToLower(student)] = student
	}

	originalName, exits := normalizedStudents[name]

	if exits {
		fmt.Println("students: ", originalName)
		fmt.Println("mark", students[originalName])

	} else {
		fmt.Println(" students does not exist!")
	}

}

func findLowestMark(students map[string]int) int {

	markArr := []int{}

	i := 0

	for _, mark := range students {
		markArr = append(markArr, mark)
		i++
	}

	lowestMark := markArr[0]

	for _, mark := range markArr {
		if mark < lowestMark {
			lowestMark = mark
		}
	}

	return lowestMark

}

func countPass(students map[string]int) int {

	count := 0

	for _, mark := range students {
		if mark >= 50 {
			count++
		}
	}
	return count
}

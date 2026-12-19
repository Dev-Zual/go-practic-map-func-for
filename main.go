package main

import "fmt"

func main() {

	students := map[string]int{
		"Rahim": 85,
		"Karim": 75,
		"Jamal": 90,
		"Kamal": 80,
		"Rana":  85,
	}

	displayStudents(students)

}

func displayStudents(students map[string]int) {
	for student, mark := range students {
		fmt.Println(student, mark)
	}
}

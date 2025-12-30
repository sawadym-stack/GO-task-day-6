package main

import (
	"errors"
	"fmt"
)

type Student struct {
	Name string
	Age  int
}

var students []Student

func AddStudent(name string, age int) error {
	if age <= 0 {
		return errors.New("age must be greater than 0")
	}
	students = append(students, Student{name, age})
	return nil
}

func ListStudents() {
	if len(students) == 0 {
		fmt.Println("No students found")
		return
	}

	for i, s := range students {
		fmt.Printf("%d) Name: %s, Age: %d\n", i, s.Name, s.Age)
	}
}

func UpdateStudent(index int, newName string, newAge int) error {
	if index < 0 || index >= len(students) {
		return errors.New("invalid student index")
	}
	if newAge <= 0 {
		return errors.New("age must be greater than 0")
	}

	students[index].Name = newName
	students[index].Age = newAge
	return nil
}

func DeleteStudent(index int) error {
	if index < 0 || index >= len(students) {
		return errors.New("invalid student index")
	}
	students = append(students[:index], students[index+1:]...)
	return nil
}

func main() {
	for {
		fmt.Println("\n--- Student To-Do App ---")
		fmt.Println("1. Add Student")
		fmt.Println("2. List Students")
		fmt.Println("3. Update Student")
		fmt.Println("4. Delete Student")
		fmt.Println("5. Exit")
		fmt.Print("Choose option: ")

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var name string
			var age int
			fmt.Print("Enter name: ")
			fmt.Scan(&name)
			fmt.Print("Enter age: ")
			fmt.Scan(&age)

			if err := AddStudent(name, age); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Student added successfully")
			}

		case 2:
			ListStudents()

		case 3:
			var index int
			var name string
			var age int
			fmt.Print("Enter student index: ")
			fmt.Scan(&index)
			fmt.Print("Enter new name: ")
			fmt.Scan(&name)
			fmt.Print("Enter new age: ")
			fmt.Scan(&age)

			if err := UpdateStudent(index, name, age); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Student updated successfully")
			}

		case 4:
			var index int
			fmt.Print("Enter student index: ")
			fmt.Scan(&index)

			if err := DeleteStudent(index); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Student deleted successfully")
			}

		case 5:
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}

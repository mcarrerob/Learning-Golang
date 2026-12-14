package main
import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sort"
)

func saveStudentsToFile(){
	data, err := json.MarshalIndent(students, "", "  ")
	if err != nil {
		fmt.Println("Error saving:", err)
		return
	}

	err = os.WriteFile("students.json", data, 0644)
	if err != nil {
		fmt.Println("Error writing to file:", err)
		return
	}

	fmt.Println("Students saved")

}

func loadStudents() {
    data, err := os.ReadFile("students.json")
    if err != nil {
        return // file doesn't exist yet
    }

    err = json.Unmarshal(data, &students)
    if err != nil {
        fmt.Println("Error loading:", err)
        return
    }

    // restore nextID
    for _, s := range students {
        if s.ID >= nextID {
            nextID = s.ID + 1
        }
    }
}


type student struct {
	
	ID int 
	Name string
	Surname string
	Age int
	Grades []float64
	Average float64
}


var students []student
var nextID = 1

func studentExists(students []student, addStudent student) bool {

	name := strings.TrimSpace(addStudent.Name)
	surname := strings.TrimSpace(addStudent.Surname)

	for _, student := range students {
		if strings.EqualFold(strings.TrimSpace(student.Name), name) && 
		   strings.EqualFold(strings.TrimSpace(student.Surname), surname) {

			return true
		}
	}
	return false
}


func addStudent() {
	var s student
	var grade float64
	var answer string

	s.ID = nextID
	nextID++

			fmt.Print("Name: ")
			fmt.Scan(&s.Name)

			fmt.Print("Surname: ")
			fmt.Scan(&s.Surname)

			s.Name = strings.TrimSpace(s.Name)
			s.Surname = strings.TrimSpace(s.Surname)

			if studentExists(students, s) {
				fmt.Println("Student already exists")
				return
			}
			
			fmt.Print("Age: ")
			fmt.Scan(&s.Age)

			fmt.Print("First grade: ")
			fmt.Scan(&grade)

			s.Grades = append(s.Grades, grade)

			for {
				fmt.Print("Add another grade? (y/n): ")
				fmt.Scan(&answer)
				if answer == "n" || answer == "N" {
					break
				}
				fmt.Print("Grade: ")
				fmt.Scan(&grade)
				s.Grades = append(s.Grades, grade)
			}

			s.Average = calculateAverage(s.Grades)

			students = append(students, s)

			fmt.Println("Saved!")
			fmt.Printf("%+v\n", s)
			
			
			saveStudentsToFile()
}

func calculateAverage(grades []float64) float64 {
	if len(grades) == 0 {
		return 0
	}

	var sum float64

	for _, grade := range grades {
		sum += grade
	}

	return sum / float64(len(grades))
}

func listStudents() {
	for _, student := range students {
		fmt.Println(student)
	}
	fmt.Printf("Total students: %d\n", len(students))
}

func totalstudents () {
	fmt.Println ("Total students: ", len(students))
}

func searchStudent(){

	var search string

			fmt.Print("Student name or surname: ")
			fmt.Scan(&search)

			search = strings.ToLower(search)

			found :=false

			for _, student := range students {

				if strings.Contains(strings.ToLower(student.Name), search) ||
					strings.Contains(strings.ToLower(student.Surname), search) {

					fmt.Printf("%+v\n", student)
					found = true
			}
		}
			
			if !found {
				fmt.Println ("Student not found")
			}

}

func editStudent() {
	var id int
	var option int
	
	fmt.Print("Student ID: ")
	fmt.Scan(&id)

	for i := range students {
		if students[i].ID == id {
			fmt.Println("Student found:")
			fmt.Printf("%+v\n", students[i])

			fmt.Println("What do you want to edit?")
			fmt.Println("1. Name")
			fmt.Println("2. Surname")
			fmt.Println("3. Age")
			fmt.Println("4. Grades")
			fmt.Println("5. Cancel")

			fmt.Print("Option: ")
			fmt.Scan(&option)

			switch option {
			case 1:
				fmt.Print("New name: ")
				fmt.Scan(&students[i].Name)
			case 2:
				fmt.Print("New surname: ")
				fmt.Scan(&students[i].Surname)
			case 3:
				fmt.Print("New age: ")
				fmt.Scan(&students[i].Age)
			case 4:
				
				var gradeIndex int
				var newGrade float64

				fmt.Println("Current grades:")

				for j, grade := range students[i].Grades {
					fmt.Printf("%d. %.2f\n", j+1, grade)
				}

				fmt.Print("Which grade do you want to edit? ")
				fmt.Scan(&gradeIndex)

				if gradeIndex < 1 || gradeIndex > len(students[i].Grades) {
					fmt.Println("Invalid grade number")
					return
				}

				fmt.Print("New grade: ")
				if _, err := fmt.Scan(&newGrade); err != nil {
					fmt.Println("Invalid grade")
					return
				}

				students[i].Grades[gradeIndex-1] = newGrade

				fmt.Println("Grade updated!")
			case 5:
				fmt.Println("Edit cancelled")
				return
			default:
				fmt.Println("Invalid option")
				return
			}

			saveStudentsToFile()
			fmt.Println("Student updated sucessfully!")
			fmt.Printf("%+v\n", students[i])
			return
		}
	}

	fmt.Println("Student not found")
}


func addGrade() {

	var id int
	var newgrade float64

			fmt.Print("Student ID:")
			fmt.Scan(&id)

			fmt.Print("New grade:")
			fmt.Scan(&newgrade)

			found := false

			for i := range students {

				if students[i].ID == id {
					students[i].Grades = append(students[i].Grades, newgrade)
					students[i].Average = calculateAverage(students[i].Grades)
					fmt.Println("Grade added")
					found = true
					break
				}
			}
			
			if !found {
				fmt.Println("Student not found")
			}
		}

func viewAverage() {

	if len(students) == 0 {
				fmt.Println("No students found")
				return
			}

			var sum float64

			for _, student := range students {
				for _, grade := range student.Grades {
					sum += grade
				}
			}

			average := sum / float64(len(students))
			fmt.Printf("Average grade: %.2f\n", average)


}

func highestAverage() {

	if len(students) == 0 {
				fmt.Println("No students found")
				return
			}	
	highest := -1.0
	var topStudent student

	for _, student := range students {

		if averageGrade(student) > highest {
			highest = averageGrade(student)
			topStudent = student
		}
	}
	

	fmt.Printf("Student with highest average: %+v\n", topStudent)
	fmt.Printf("Highest average: %.2f\n", highest)

}


func averageGrade(s student) float64 {
    var sum float64

    for _, grade := range s.Grades {
        sum += grade
    }

    return sum / float64(len(s.Grades))
}

/*func sortStudentsByGrade() {
	sort.Slice(students, func(i, j int) bool {
    return averageGrade(students[i]) > averageGrade(students[j])
})

    fmt.Println("Students sorted by average grade:")

    for _, s := range students {
        fmt.Printf(
            "ID:%d | %s %s | Average: %.2f\n",
            s.ID,
            s.Name,
            s.Surname,
            averageGrade(s),
        )
    }
}*/ 

func sortStudentsByAverage() {
	var order int

	fmt.Println("Sort order:")
	fmt.Println("1. Ascending")
	fmt.Println("2. Descending")
	fmt.Print("Choose: ")
	fmt.Scan(&order)

	if order == 1 {
		sort.Slice(students, func(i, j int) bool {
			return averageGrade(students[i]) < averageGrade(students[j])
		})
	} else if order == 2 {
		sort.Slice(students, func(i, j int) bool {
			return averageGrade(students[i]) > averageGrade(students[j])
		})
	}	else {
		fmt.Println("Invalid option")
		return
	}	

	fmt.Println("\nStudents sorted by average grade:")

	for _, s := range students {
		fmt.Printf(
			"ID:%d | %s %s | Average: %.2f\n",
			s.ID,
			s.Name,
			s.Surname,
			averageGrade(s),
		)
	}
}

func deleteStudent(){
	
			var name string

			fmt.Print("Student name: ")
			fmt.Scan(&name)

			found := false
			
			for i, student := range students {
				if student.Name == name {

					var confirm string
					fmt.Printf("Are you sure you want to deleted %s? (y/n): ", student.Name)
					fmt.Scan(&confirm)

					if confirm == "y" || confirm == "Y" {
					students = append(students[:i], students[i+1:]...)
					fmt.Println("Student deleted")
					} else {
						fmt.Println("Deletion cancelled")
					}
					found = true
					saveStudentsToFile()
					break
				}
			}

			if !found {
				fmt.Println("Student not found")
			}
}

func main () {

	loadStudents()

	for {

		fmt.Println("==== STUDENT MANAGER ====")
		fmt.Println("1. Add student")
		fmt.Println("2. List students")
		fmt.Println("3. Total students")
		fmt.Println("4. Search for a student")
		fmt.Println("5. Add Grade")
		fmt.Println("6. View Average")
		fmt.Println("7. Highest Average")
		fmt.Println("8. Sort Students by Average")
		fmt.Println("9. Delete Student")
		fmt.Println("10. Edit Student")
		fmt.Println("11. Exit")

		var option int
		fmt.Print("Option: ")
		fmt.Scan(&option)

		switch option {

		case 1:
			addStudent()
		case 2:
			listStudents()
		case 3: 
			totalstudents()
		case 4:
			searchStudent()
		case 5:
			addGrade()
		case 6:
			viewAverage()
		case 7:
			highestAverage()
		case 8:
			sortStudentsByAverage()
		case 9:
			deleteStudent()
		case 10:
			editStudent()
		case 11:
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Invalid option")
		}
				
	}

}

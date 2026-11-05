package main
import "fmt"
import ("encoding/json"
		"os"
)
import "strings"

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

			students = append(students, s)

			fmt.Println("Saved!")
			fmt.Printf("%+v\n", s)
			
			
			saveStudentsToFile()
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

	var name string

			fmt.Print("Student name: ")
			fmt.Scan(&name)

			found :=false

			for _, student := range students {

				if student.Name == name {
					fmt.Println(student)
					found = true
					break
				}

			}
			
			if !found {
				fmt.Println ("Student not found")
			}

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
		fmt.Println("7. Delete student")
		fmt.Println("8. Exit")
		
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
			deleteStudent()
		case 8: 
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Invalid option")
		}
				
	}

}

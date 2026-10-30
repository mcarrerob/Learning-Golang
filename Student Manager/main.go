package main
import "fmt"

type student struct {
	Name string
	Age int
	Grade float64
}


var students []student

func main () {

	for {

		fmt.Println("==== STUDENT MANAGER ====")
		fmt.Println("1. Add student")
		fmt.Println("2. List students")
		fmt.Println("3. Search for a student")
		fmt.Println("4. Add Grade")
		fmt.Println("5. View Average")
		fmt.Println("6. Delete student")
		fmt.Println("7. Exit")
		
		var option int
		fmt.Print("Option: ")
		fmt.Scan(&option)

		switch option {

		case 1:
			var s student

			fmt.Print("Name: ")
			fmt.Scan(&s.Name)
			
			fmt.Print("Age: ")
			fmt.Scan(&s.Age)

			fmt.Print("Grade: ")
			fmt.Scan(&s.Grade)

			fmt.Printf("%+v\n", s)

			students = append(students, s)

		case 2:
			for _, student := range students {
				fmt.Println(student)

			}
		case 3:
			for _, student := range students {

			}
		case 4:
			fmt.Println ("Add Grade")
		case 5:
			fmt.Println ("View Average")
		case 6:
			fmt.Println ("Delete student")
		case 7: 
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Invalid option")
		}
				
	}

}

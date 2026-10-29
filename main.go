package main
import "fmt"

func main () {

	for {

		fmt.Println("\n==== GESTOR ALUMNOS")
		fmt.Println("1. Añadir alumno")
		fmt.Println("2. Salir")
		
		var opcion int
		fmt.Print("Opción: ")
		fmt.Scan(&opcion)

		switch opcion {

		case 1:
			var nombre string
			fmt.Print("Ingrese el nombre del alumno: ")
			fmt.Scan(&nombre)
			fmt.Printf("Alumno %s añadido correctamente\n", nombre)
			var edad string
			fmt.Print("Ingrese la edad del alumno: ")
			fmt.Scan(&edad)
			fmt.Printf("Edad %s añadida correctamente\n", edad)
		case 2:
			fmt.Println("Adiós")
			return
		default:
			fmt.Println("Opción incorrecta")
		}
				
	}

}

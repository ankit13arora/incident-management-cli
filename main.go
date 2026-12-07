package main

import "fmt"

func main() {
	fmt.Println("IT INCIDENT MANAGEMENT SYSTEM!")
	fmt.Println()
	displayMenu()

	var choice int
	_, err := fmt.Scanln(&choice)

	if err != nil || choice < 1 || choice > 7 {
		fmt.Println("Invalid input. Please enter a number between 1 and 7.")
		return
	}
	fmt.Println("You selected option:", choice)

}

func displayMenu() {
	fmt.Println("1. Create an incident")
	fmt.Println("2. View all incidents")
	fmt.Println("3. Search for an incident")
	fmt.Println("4. Update incident status")
	fmt.Println("5. Delete an incident")
	fmt.Println("6. View incident summary")
	fmt.Println("7. Exit")
	fmt.Println()
	fmt.Print("Enter your choice: ")
}

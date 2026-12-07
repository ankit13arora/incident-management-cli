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

	switch choice {
	case 1:
		fmt.Println("Creating an incident...")
	case 2:
		fmt.Println("Viewing all incidents...")
	case 3:
		fmt.Println("Searching for an incident...")
	case 4:
		fmt.Println("Updating incident status...")
	case 5:
		fmt.Println("Deleting an incident...")
	case 6:
		fmt.Println("Viewing incident summary...")
	case 7:
		fmt.Println("Exiting the program...")
	}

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

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Incident struct {
	ID          string
	Title       string
	Description string
	Priority    string
	Status      string
}

func main() {
	fmt.Println("IT INCIDENT MANAGEMENT SYSTEM!")

	incident := Incident{
		ID:          "INC001",
		Title:       "Sample Incident",
		Description: "This is a sample incident description.",
		Priority:    "P2",
		Status:      "Open",
	}
	fmt.Printf("%+v\n", incident)
	fmt.Println("ID:", incident.ID)
	fmt.Println("Description:", incident.Description)
	fmt.Println("Status:", incident.Status)
	fmt.Println("Priority:", incident.Priority)
	fmt.Println("Title:", incident.Title)

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println()
		displayMenu()
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("Error reading input:", err)
			}
			return
		}

		input := strings.TrimSpace(scanner.Text())
		choice, err := strconv.Atoi(input)

		if err != nil || choice < 1 || choice > 7 {
			fmt.Println("Invalid input. Please enter a number between 1 and 7.")
			continue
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
			return
		}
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

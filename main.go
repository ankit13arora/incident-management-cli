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

	incidents := []Incident{}

	incident1 := Incident{
		ID:          "INC001",
		Title:       "Missing Files",
		Description: "There are few missing.",
		Priority:    "P2",
		Status:      "Open",
	}
	incident2 := Incident{
		ID:          "INC002",
		Title:       "Database error",
		Description: "There is a connection error.",
		Priority:    "P2",
		Status:      "Open",
	}
	incident3 := Incident{
		ID:          "INC003",
		Title:       "API request timeout",
		Description: "API requests are timing out..",
		Priority:    "P2",
		Status:      "Open",
	}

	incidents = append(incidents, incident1, incident2, incident3)

	nextIncidentNumber := 4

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
			incident, success := createIncident(scanner, nextIncidentNumber)

			if success {
				incidents = append(incidents, incident)
				nextIncidentNumber++
				fmt.Println("Incident stored successfully!")
				fmt.Println("Total incidents:", len(incidents))
			}
		case 2:
			viewAllIncidents(incidents)
		case 3:
			searchIncident(scanner, incidents)
		case 4:
			updateIncidentStatus(scanner, incidents)

		case 5:
			incidents = deleteIncident(scanner, incidents)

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

func createIncident(scanner *bufio.Scanner, number int) (Incident, bool) {
	fmt.Println("CREATE INCIDENT")
	fmt.Print("Enter incident Title: ")

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input:", err)
		}
		return Incident{}, false
	}
	title := strings.TrimSpace(scanner.Text())
	if title == "" {
		fmt.Println("Incident title cannot be empty.")
		return Incident{}, false

	}

	fmt.Print("Enter incident description: ")

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input:", err)
		}
		return Incident{}, false
	}

	description := strings.TrimSpace(scanner.Text())
	if description == "" {
		fmt.Println("Incident description cannot be empty.")
		return Incident{}, false
	}
	fmt.Print("Enter Incident Priority (P1/P2/P3/P4): ")

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input:", err)
		}
		return Incident{}, false
	}

	priority := strings.ToUpper(strings.TrimSpace(scanner.Text()))

	switch priority {
	case "P1", "P2", "P3", "P4":
		// Valid priority, proceed with incident creation
	default:
		fmt.Println("Invalid priority. Please enter a valid priority (P1, P2, P3, or P4).")
		return Incident{}, false
	}

	incident := Incident{
		ID:          generateIncidentID(number),
		Title:       title,
		Description: description,
		Priority:    priority,
		Status:      "Open",
	}

	fmt.Println("Incident details captured successfully!")
	fmt.Println("ID:", incident.ID)
	fmt.Println("Title:", incident.Title)
	fmt.Println("Description:", incident.Description)
	fmt.Println("Priority:", incident.Priority)
	fmt.Println("Status:", incident.Status)

	return incident, true

}

func generateIncidentID(number int) string {
	return fmt.Sprintf("INC%03d", number)

}

func viewAllIncidents(incidents []Incident) {

	fmt.Println("------ALL INCIDENTS------")
	if len(incidents) == 0 {
		fmt.Println("No incidents found.")
		return
	}

	for _, incident := range incidents {
		fmt.Println("ID:", incident.ID)
		fmt.Println("Title:", incident.Title)
		fmt.Println("Description:", incident.Description)
		fmt.Println("Priority:", incident.Priority)
		fmt.Println("Status:", incident.Status)
		fmt.Println("---------------------------------------------")
	}
	fmt.Println("Total incidents", len(incidents))

}

func searchIncident(scanner *bufio.Scanner, incidents []Incident) {
	fmt.Println("--- SEARCH INCIDENT ---")
	fmt.Print("Enter incident ID: ")

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input:", err)
		}
		return
	}
	id := strings.ToUpper(strings.TrimSpace(scanner.Text()))
	if id == "" {
		fmt.Println("Incident ID cannot be empty.")
		return
	}

	for _, incident := range incidents {
		if incident.ID == id {
			fmt.Println("Incident found:")
			fmt.Println("ID:", incident.ID)
			fmt.Println("Title:", incident.Title)
			fmt.Println("Description:", incident.Description)
			fmt.Println("Priority:", incident.Priority)
			fmt.Println("Status:", incident.Status)
			return
		}
	}
	fmt.Println("Incident not found.")
}

func updateIncidentStatus(scanner *bufio.Scanner, incidents []Incident) {
	fmt.Println("--- UPDATE INCIDENT STATUS ---")
	fmt.Print("Enter incident ID:")

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input:", err)
		}
		return
	}
	id := strings.ToUpper(strings.TrimSpace(scanner.Text()))
	if id == "" {
		fmt.Println("Incident ID cannot be empty.")
		return
	}
	for i, incident := range incidents {
		if incident.ID == id {
			fmt.Println("Incident found:")
			fmt.Println("ID:", id)
			fmt.Println("Title:", incident.Title)
			fmt.Println("Current Status:", incident.Status)
			fmt.Print("Enter new status (Open/In Progress//Closed):")
			if !scanner.Scan() {
				if err := scanner.Err(); err != nil {
					fmt.Println("Error reading input:", err)
				}
				return
			}
			newStatus := strings.ToUpper(strings.TrimSpace(scanner.Text()))
			if newStatus == "" {
				fmt.Println("Incident status cannot be empty.")

				return
			}

			switch newStatus {
			case "OPEN":
				newStatus = "Open"

			case "IN PROGRESS":
				newStatus = "In Progress"

			case "CLOSED":
				newStatus = "Closed"

			default:
				fmt.Println("Invalid status. Please enter a valid status (Open, In Progress, or Closed).")
				return
			}

			incidents[i].Status = newStatus
			fmt.Println("Incident status updated successfully!")
			fmt.Println("New Status:", incidents[i].Status)
			return
		}

	}
	fmt.Println("Incident not found.")
}

func deleteIncident(scanner *bufio.Scanner, incidents []Incident) []Incident {
	fmt.Println("--- DELETE INCIDENT ---")
	fmt.Print("Enter incident ID:")

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input:", err)
		}
		return incidents
	}
	id := strings.ToUpper(strings.TrimSpace(scanner.Text()))
	if id == "" {
		fmt.Println("Incident ID cannot be empty.")
		return incidents
	}
	for i, incident := range incidents {
		if incident.ID == id {
			fmt.Println("Incident found:")
			fmt.Println("ID:", incident.ID)
			fmt.Println("Title:", incident.Title)
			fmt.Println("Description:", incident.Description)
			fmt.Println("Priority:", incident.Priority)
			fmt.Println("Status:", incident.Status)
			fmt.Println("Incident Index:", i)
			fmt.Println("")
			fmt.Print("Are you sure, you want to delete this incident? (Y/N):")

			if !scanner.Scan() {
				if err := scanner.Err(); err != nil {
					fmt.Println("Error reading input:", err)
				}
				return incidents
			}
			confirmation := strings.ToUpper(strings.TrimSpace(scanner.Text()))

			if confirmation == "" {
				fmt.Println("Confirmation cannot be empty.")
				return incidents
			}
			switch confirmation {

			case "Y":
				incidents = append(incidents[:i], incidents[i+1:]...)
				fmt.Println("Incident deleted Succesfully:")
				fmt.Println("Deleted Incident ID:", id)
				fmt.Println("Total remaining incidents:", len(incidents))
				return incidents

			case "N":
				fmt.Println("Deletion cancelled!")
				return incidents
			default:
				fmt.Println("Invalid confirmation, please enter: Y or N")
				return incidents
			}

		}

	}
	fmt.Println("Incident not found.")
	return incidents

}

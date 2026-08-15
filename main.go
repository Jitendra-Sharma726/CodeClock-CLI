package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// 1. Define the blueprint for our JSON data
type Session struct {
	Task     string `json:"task"`
	Date     string `json:"date"`
	Duration string `json:"duration"`
}

const dataFile = "codeclock.json"

func main() {
	fmt.Println("========================================")
	fmt.Println("             CODECLOCK CLI              ")
	fmt.Println("========================================")
	
	// Phase 1: Start the clock
	fmt.Print("What task are you starting? : ")
	
	reader := bufio.NewReader(os.Stdin)
	taskInput, _ := reader.ReadString('\n')
	taskName := strings.TrimSpace(taskInput) 
	
	startTime := time.Now()
	fmt.Printf("\nClocked IN at %s\n", startTime.Format("15:04:05"))
	fmt.Println("Press [ENTER] when you are finished...")
	
	// This pauses the program until the user hits Enter.
	reader.ReadString('\n')
	
	// Phase 2: Stop the clock and calculate
	exactDuration := time.Since(startTime)

	// Clean it up by rounding it to the nearest whole second
	duration := exactDuration.Round(time.Second)

	fmt.Printf("Clocked OUT! Time Spent: %s\n", duration)

	// Create our new session record
	newSession := Session{
		Task:     taskName,
		Date:     time.Now().Format("2006-01-02"), 
		Duration: duration.String(),
	}

	// Phase 3: Save to the file
	saveSession(newSession)
}

func saveSession(newSession Session) {
	var sessions []Session

	// 1. Try to read the file to get existing data
	fileData, err := os.ReadFile(dataFile)
	
	// If err is nil, the file exists. Unmarshal the old data into our slice.
	if err == nil {
		json.Unmarshal(fileData, &sessions)
	}

	// 2. Add our new session to the list
	sessions = append(sessions, newSession)

	// 3. Convert the slice back into pretty JSON format
	updatedJSON, _ := json.MarshalIndent(sessions, "", "  ")

	// 4. Save it to the hard drive
	err = os.WriteFile(dataFile, updatedJSON, 0644)
	
	if err != nil {
		fmt.Printf("Error saving file: %v\n", err)
	} else {
		fmt.Printf("Session saved to %s!\n", dataFile)
	}
}



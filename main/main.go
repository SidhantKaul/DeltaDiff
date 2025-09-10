package main

import (
	"DeltaDiff/watch"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Prompt user for file path
	var filepath string
	fmt.Println("Enter the file path")
	fmt.Scanf("%s", &filepath)

	// Channel to receive OS signals (Ctrl+C, kill, etc.)
	sigChan := make(chan os.Signal, 1)

	// Notify channel on interrupt (Ctrl+C) and termination signals
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Create a new file watcher for the specified file
	// Pass sigChan to allow cleanup when program receives termination signal
	watcher, _ := watch.CreateNewWatcher(filepath, &sigChan)

	// Block until a signal is received on sigChan (program waits here)
	<-sigChan

	// Perform cleanup (close resources, delete delta file) before exiting
	watcher.CleanUpWatcher(nil, &sigChan)
}

package watch

import (
	"DeltaDiff/delcal"
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
)

// Watcher represents a file watcher that monitors a file for changes
// and writes differences to a separate delta file.
type Watcher struct {
	Filepath        string   // Path of the file being watched
	bytestream      [][]byte // Current content of the file as slice of lines
	writeFileHandle *os.File // Handle to the delta file for writing changes
}

// CreateNewWatcher initializes a new file watcher for the given file.
// It sets up fsnotify to monitor file changes and creates a delta file for storing differences.
// It also spawns a goroutine to process file system events.
// 'done' channel is used to signal termination when cleanup occurs.
func CreateNewWatcher(Filepath string, done *chan os.Signal) (*Watcher, error) {
	watcher := &Watcher{Filepath: Filepath}

	// Create new fsnotify watcher
	fswatch, err := fsnotify.NewWatcher()
	if err != nil {
		defer watcher.CleanUpWatcher(fswatch, done)
		return nil, fmt.Errorf("failed to create watcher: %w", err)
	}

	// Read initial content of the file and split into lines
	data, err := os.ReadFile(watcher.Filepath)
	if err != nil {
		defer watcher.CleanUpWatcher(fswatch, done)
		return nil, fmt.Errorf("failed to create/open file: %w", err)
	}

	watcher.bytestream = bytes.Split(data, []byte("\n"))

	// Create a new delta file where differences will be written
	deltaFileHandle, err := os.Create(NewDiffFilePath(Filepath))
	if err != nil {
		defer watcher.CleanUpWatcher(fswatch, done)
		return nil, fmt.Errorf("failed to create diff file: %w", err)
	}
	watcher.writeFileHandle = deltaFileHandle

	// Start watcher goroutine to monitor changes
	go func() {
		defer watcher.CleanUpWatcher(fswatch, done)
		for {
			select {
			case event, ok := <-fswatch.Events:
				if !ok {
					return
				}
				// If file was written to, detect changes and update delta file
				if event.Has(fsnotify.Write) {
					watcher.DetectModifiedData()
				}
			case err, ok := <-fswatch.Errors:
				if !ok {
					return
				}
				log.Println("error:", err)
			}
		}
	}()

	// Add file to fsnotify watcher
	if err := fswatch.Add(Filepath); err != nil {
		return nil, fmt.Errorf("failed to watch file: %w", err)
	}

	return watcher, nil
}

// CleanUpWatcher closes resources, deletes delta file, and signals completion through 'done' channel.
func (watcher *Watcher) CleanUpWatcher(filewatcher *fsnotify.Watcher, done *chan os.Signal) {
	if filewatcher != nil {
		filewatcher.Close()
	}

	// Delete the delta file before closing the file handle
	err := os.Remove(watcher.writeFileHandle.Name())
	if err != nil {
		fmt.Println("Error deleting file:", err)
		return
	}

	// Close delta file handle
	watcher.writeFileHandle.Close()

	// Close done channel to indicate cleanup completed
	close(*done)
}

// NewDiffFilePath generates the path for the delta file by appending "_diff" before the file extension.
func NewDiffFilePath(originalfile string) string {
	dir := filepath.Dir(originalfile)         // Directory path (e.g., a/b)
	filename := filepath.Base(originalfile)   // Base file name (e.g., c.txt)
	ext := filepath.Ext(originalfile)         // Extension (e.g., .txt)
	name := strings.TrimSuffix(filename, ext) // File name without extension (e.g., c)

	// Construct new file name: c_diff.txt
	newFilename := name + "_diff" + ext
	newPath := filepath.Join(dir, newFilename)

	return newPath
}

// DetectModifiedData checks if the file content has changed,
// computes the differences using LCS, and writes the delta to the delta file.
func (watcher *Watcher) DetectModifiedData() {
	// Read updated file content
	data, err := os.ReadFile(watcher.Filepath)
	if err != nil {
		log.Println("Failed to read file:", err)
		return
	}

	splitData := bytes.Split(data, []byte("\n"))

	// If no changes detected, return early
	if !DetectChange(watcher.bytestream, splitData) {
		return
	}

	// Clear delta file before writing new content
	if err := watcher.writeFileHandle.Truncate(0); err != nil {
		log.Println("Failed to truncate diff file:", err)
		return
	}
	if _, err := watcher.writeFileHandle.Seek(0, 0); err != nil {
		log.Println("Failed to reset file pointer:", err)
		return
	}

	// Compute LCS for diff calculation
	lcs := delcal.LCS(watcher.bytestream, splitData)

	// Get indices of modified lines
	linesDel := CollectLinesModified(watcher.bytestream, lcs)
	linesAdded := CollectLinesModified(splitData, lcs)

	// Generate formatted delta content
	deltaBuf := DisplayDelta(watcher.bytestream, linesDel, splitData, linesAdded)

	// Write delta to file
	if _, err := watcher.writeFileHandle.Write(deltaBuf); err != nil {
		log.Println("Failed to write diff:", err)
	}

	// Update stored content for next comparison
	watcher.bytestream = splitData
}

// DetectChange returns true if there is any difference between two slices of lines.
func DetectChange(before [][]byte, after [][]byte) bool {
	if len(before) != len(after) {
		return true
	}
	for i := 0; i < len(after); i++ {
		if !bytes.Equal(before[i], after[i]) {
			return true
		}
	}
	return false
}

// CollectLinesModified identifies lines that differ between a given slice and the LCS.
func CollectLinesModified(before [][]byte, lcs [][]byte) []int {
	idx := 0
	arr := make([]int, 0)

	for i := 0; i < len(before); i++ {
		// If current line matches LCS line, move to next
		if idx < len(lcs) && delcal.CheckIfSlicesEqual(before[i], lcs[idx]) {
			idx++
		} else {
			arr = append(arr, i)
		}
	}
	return arr
}

// stripNewline removes trailing newline or carriage return characters from a byte slice.
func stripNewline(b []byte) []byte {
	if len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r') {
		return b[:len(b)-1]
	}
	return b
}

// DisplayDelta creates a side-by-side diff view of the BEFORE and AFTER file content,
// highlighting added and deleted lines with '+' and '-' markers respectively.
func DisplayDelta(before [][]byte, deletedLines []int, after [][]byte, addedLines []int) []byte {
	beforeIdx := 0
	afterIdx := 0
	delIdx := 0
	addedIdx := 0
	diffBuff := make([]byte, 0)
	var beforePart, afterPart []byte

	// Header for the diff output
	diffBuff = append(diffBuff, []byte("───────────────────────────────────────────────────────────────\n")...)
	diffBuff = append(diffBuff, []byte(fmt.Sprintf("%-35s │ %-35s\n", "BEFORE", "AFTER"))...)
	diffBuff = append(diffBuff, []byte("───────────────────────────────────────────────────────────────\n")...)

	// Process both file contents line by line
	for beforeIdx < len(before) || afterIdx < len(after) {

		// Append line index for BEFORE
		beforePart = []byte(fmt.Sprintf("[%d]", beforeIdx+1))

		// Append line index for AFTER
		afterPart = []byte(fmt.Sprintf("[%d]", afterIdx+1))

		// Fetch next BEFORE line
		if beforeIdx < len(before) {
			beforePart = append(beforePart, stripNewline(before[beforeIdx])...)
			beforeIdx++
		}

		// Fetch next AFTER line
		if afterIdx < len(after) {
			afterPart = append(afterPart, stripNewline(after[afterIdx])...)
			afterIdx++
		}

		// Mark deleted lines with '-'
		if delIdx < len(deletedLines) && beforeIdx-1 == deletedLines[delIdx] {
			beforePart = append([]byte("-"), beforePart...)
			delIdx++
		} else {
			beforePart = append([]byte(" "), beforePart...)
		}

		// Mark added lines with '+'
		if addedIdx < len(addedLines) && afterIdx-1 == addedLines[addedIdx] {
			afterPart = append([]byte("+"), afterPart...)
			addedIdx++
		} else {
			afterPart = append([]byte(" "), afterPart...)
		}

		// Format both columns with fixed width
		line := fmt.Sprintf("%-35s │ %-35s\n", string(beforePart), string(afterPart))
		diffBuff = append(diffBuff, []byte(line)...)
	}

	// Handle remaining BEFORE lines
	for beforeIdx < len(before) {

		// Append line index for BEFORE
		beforePart = []byte(fmt.Sprintf("[%d]", beforeIdx+1))

		beforePart = append(beforePart, stripNewline(before[beforeIdx])...)
		beforePart = append(beforePart, []byte(fmt.Sprintf("[%d]", beforeIdx))...)

		if delIdx < len(deletedLines) && beforeIdx == deletedLines[delIdx] {
			beforePart = append([]byte("-"), beforePart...)
			delIdx++
		}
		line := fmt.Sprintf("%-35s │ \n", string(beforePart))
		diffBuff = append(diffBuff, []byte(line)...)
		beforeIdx++
	}

	// Handle remaining AFTER lines
	for afterIdx < len(after) {
		// Append line index for AFTER
		afterPart = []byte(fmt.Sprintf("[%d]", afterIdx+1))

		afterPart = append(afterPart, []byte(fmt.Sprintf("[%d]", addedIdx))...)

		if addedIdx < len(addedLines) && afterIdx == addedLines[addedIdx] {
			afterPart = append([]byte("+"), afterPart...)
			addedIdx++
		}
		line := fmt.Sprintf("%-35s │ %-35s\n", "", string(afterPart))
		diffBuff = append(diffBuff, []byte(line)...)
		afterIdx++
	}

	return diffBuff
}

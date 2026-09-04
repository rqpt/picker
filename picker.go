package picker

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Runs fzf using a string slice of possible options
// and returns the selected option.
func Run(menuItems []string) (string, error) {
	results, err := run(menuItems, false)
	if err != nil || len(results) == 0 {
		return "", err
	}

	return results[0], nil
}

// Runs fzf with multi select using a string slice of possible options
// and returns a string slice of selections.
func RunMulti(menuItems []string) ([]string, error) {
	return run(menuItems, true)
}

// Runs fzf, listing the subdirectories of a provided directory path, and
// returns the selected subdirectory path as a string.
func RunSubdirs(parentPath string) (string, error) {
	menuItems, err := getSubdirs(parentPath)
	if err != nil {
		return "", err
	}
	return Run(menuItems)
}

// Main run function responsible for calling fzf with it's arguments.
func run(menuItems []string, multi bool) ([]string, error) {
	var args []string
	if multi {
		args = append(args, "-m")
	}

	picker := exec.Command("fzf", args...)

	pickerStdin, err := picker.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	var outBuffer bytes.Buffer
	picker.Stdout = &outBuffer
	picker.Stderr = os.Stderr

	if err := picker.Start(); err != nil {
		return nil, fmt.Errorf("Failed to start picker: %w", err)
	}

	go func() {
		defer pickerStdin.Close()
		for _, option := range menuItems {
			io.WriteString(pickerStdin, option+"\n")
		}
	}()

	if err := picker.Wait(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 130 {
			return nil, nil
		}
		return nil, fmt.Errorf("Picker exited with error: %w", err)
	}

	output := strings.TrimSpace(outBuffer.String())
	if output == "" {
		return nil, nil
	}

	return strings.Split(output, "\n"), nil
}

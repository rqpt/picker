package picker

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Runs fzf, listing the files of a provided directory path, matching any of
// the provided file extensions, and returns a string slice of filenames.
func ListFiles(parentPath string, extensions []string) ([]string, error) {
	entries, err := os.ReadDir(parentPath)
	if err != nil {
		return nil, fmt.Errorf("Could not read directory %s: %w", parentPath, err)
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		ext := filepath.Ext(entry.Name())
		for _, validExt := range extensions {
			if strings.EqualFold(ext, validExt) {
				files = append(files, entry.Name())
				break
			}
		}
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("No media files found in %s", parentPath)
	}

	return files, nil
}

// Gets the subdirectories of a provided directory path, and returns
// a string slice of subdirectory paths.
func getSubdirs(parentPath string) ([]string, error) {
	entries, err := os.ReadDir(parentPath)
	if err != nil {
		return nil, fmt.Errorf("Could not read directory %s: %w", parentPath, err)
	}

	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, entry.Name())
		}
	}

	if len(dirs) == 0 {
		return nil, fmt.Errorf("No subdirectories found in %s", parentPath)
	}

	return dirs, nil
}

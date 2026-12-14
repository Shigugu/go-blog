package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// postFilenameRegex matches slugs of the form YYYY-MM-DD-name, where the
// name part is only alphanumeric groups separated by dashes.
var postFilenameRegex = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}-[a-zA-Z0-9]+(-[a-zA-Z0-9]+)*$`)

func TestPostFilenames(t *testing.T) {
	entries, err := os.ReadDir(POSTS_DIRNAME)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
			continue
		}
		slug := strings.TrimSuffix(entry.Name(), ".md")
		if !postFilenameRegex.MatchString(slug) {
			t.Errorf("%s: name must be YYYY-MM-DD-<name>.md, with <name> only alphanumeric groups separated by dashes", entry.Name())

			continue
		}
		if dateFromFilename(slug).IsZero() {
			t.Errorf("%s: date prefix is not a valid calendar date", entry.Name())
		}
	}
}

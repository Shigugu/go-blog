package main

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/yuin/goldmark"
)

type Post struct {
	Slug    string
	Title   string
	Date    time.Time
	Content template.HTML
}

const POSTS_DIRNAME string = "content"

// postIndex is an in-memory cache of the posts directory: the metadata of
// every post, sorted newest first, plus a slug to filename lookup table so
// that serving a post does not require scanning the directory.
type postIndex struct {
	Posts  []*Post
	bySlug map[string]string
}

// buildPostIndex reads the metadata of every post in POSTS_DIRNAME.
// It is meant to be called once at startup; call it again to refresh.
func buildPostIndex() (*postIndex, error) {
	entries, err := os.ReadDir(POSTS_DIRNAME)
	if err != nil {
		return nil, err
	}
	index := &postIndex{bySlug: make(map[string]string)}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
			continue
		}
		meta, err := loadPostMetadata(entry.Name())
		if err != nil {
			return nil, err
		}
		index.Posts = append(index.Posts, meta)
		index.bySlug[meta.Slug] = entry.Name()
	}
	sort.Slice(index.Posts, func(i, j int) bool {
		return index.Posts[i].Date.After(index.Posts[j].Date)
	})
	return index, nil
}

// parseFrontMatter splits a "---"-delimited header from the Markdown body
// and returns the header fields and the body.
func parseFrontMatter(data []byte) (map[string]string, []byte, error) {
	const fence = "---"
	rest, ok := bytes.CutPrefix(data, []byte(fence+"\n"))
	if !ok {
		return nil, data, fmt.Errorf("missing front matter")
	}
	header, body, ok := bytes.Cut(rest, []byte("\n"+fence))
	if !ok {
		return nil, nil, fmt.Errorf("unterminated front matter")
	}
	fields := make(map[string]string)
	for _, line := range strings.Split(string(header), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"`)
		fields[key] = value
	}
	return fields, body, nil
}

func loadPostMetadata(filename string) (*Post, error) {
	path := filepath.Join(POSTS_DIRNAME, filename)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	fields, _, err := parseFrontMatter(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	slug := strings.TrimSuffix(filename, ".md")
	title := fields["title"]
	if title == "" {
		title = slug
	}
	return &Post{Slug: slug, Title: title, Date: dateFromFilename(slug)}, nil
}

// dateFromFilename extracts a YYYY-MM-DD prefix from a slug, if any.
func dateFromFilename(slug string) time.Time {
	if len(slug) < 11 || slug[10] != '-' {
		return time.Time{}
	}
	date, err := time.Parse("2006-01-02", slug[:10])
	if err != nil {
		return time.Time{}
	}
	return date
}

func loadPost(filename string) (*Post, error) {
	path := filepath.Join(POSTS_DIRNAME, filename)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	fields, body, err := parseFrontMatter(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	var buf bytes.Buffer
	if err := goldmark.Convert(body, &buf); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	slug := strings.TrimSuffix(filename, ".md")
	title := fields["title"]
	if title == "" {
		title = slug
	}
	return &Post{Slug: slug, Title: title, Date: dateFromFilename(slug), Content: template.HTML(buf.String())}, nil
}

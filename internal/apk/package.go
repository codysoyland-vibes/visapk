package apk

import "time"

// Package represents a parsed entry from an APKINDEX.
type Package struct {
	Name        string
	Version     string
	Checksum    string // sha1 hex from APKINDEX C: field
	Origin      string
	Description string
	Depends     []string
	Provides    map[string]string
	BuildDate   time.Time
	Size        int64 // installed size
	APKFile     string
}

// FileEntry represents a file within an APK archive.
type FileEntry struct {
	Name    string
	Size    int64
	IsDir   bool
	Mode    int64
	ModTime time.Time
}

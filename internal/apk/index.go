package apk

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// ParseIndex reads an APKINDEX file (already extracted from tar.gz) and
// returns a deduplicated list of packages, keeping only the latest version
// of each package name.
func ParseIndex(r io.Reader) ([]Package, error) {
	scanner := bufio.NewScanner(bufio.NewReaderSize(r, 1<<16))
	// Allow 1MB lines (some APKINDEX entries are huge, e.g. community/coq provides).
	buf := make([]byte, 16*1024)
	scanner.Buffer(buf, 1024*1024)

	var pkgs []Package
	// Track latest version per package name for dedup.
	latestIdx := map[string]int{} // name -> index in pkgs

	var pkg Package

	for scanner.Scan() {
		line := scanner.Text()

		key, val, ok := strings.Cut(line, ":")
		if !ok {
			// Blank line = end of record.
			if pkg.Name != "" {
				pkg.APKFile = pkg.Name + "-" + pkg.Version + ".apk"
				if idx, exists := latestIdx[pkg.Name]; exists {
					if compareVersions(pkgs[idx].Version, pkg.Version) < 0 {
						pkgs[idx] = pkg
					}
				} else {
					latestIdx[pkg.Name] = len(pkgs)
					pkgs = append(pkgs, pkg)
				}
			}
			pkg = Package{}
			continue
		}

		switch key {
		case "C":
			chk := strings.TrimPrefix(val, "Q1")
			decoded, err := base64.StdEncoding.DecodeString(chk)
			if err != nil {
				return nil, fmt.Errorf("base64 decode checksum: %w", err)
			}
			pkg.Checksum = hex.EncodeToString(decoded)
		case "P":
			pkg.Name = val
		case "V":
			pkg.Version = val
		case "T":
			pkg.Description = val
		case "o":
			pkg.Origin = strings.TrimSpace(val)
		case "p":
			items := strings.Split(val, " ")
			pkg.Provides = make(map[string]string, len(items))
			for _, i := range items {
				k, v, ok := strings.Cut(i, "=")
				if ok {
					pkg.Provides[k] = v
				} else {
					pkg.Provides[i] = ""
				}
			}
		case "D":
			pkg.Depends = strings.Split(val, " ")
		case "I":
			if n, err := strconv.ParseInt(val, 10, 64); err == nil {
				pkg.Size = n
			}
		case "t":
			if sec, err := strconv.ParseInt(val, 10, 64); err == nil {
				pkg.BuildDate = time.Unix(sec, 0)
			}
		}
	}

	// Handle last record if file doesn't end with blank line.
	if pkg.Name != "" {
		pkg.APKFile = pkg.Name + "-" + pkg.Version + ".apk"
		if idx, exists := latestIdx[pkg.Name]; exists {
			if compareVersions(pkgs[idx].Version, pkg.Version) < 0 {
				pkgs[idx] = pkg
			}
		} else {
			pkgs = append(pkgs, pkg)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner: %w", err)
	}

	return pkgs, nil
}

// ParseIndexFromArchive reads an APKINDEX.tar.gz and extracts and parses the APKINDEX file.
func ParseIndexFromArchive(r io.Reader) ([]Package, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("gzip: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("APKINDEX not found in archive")
		}
		if err != nil {
			return nil, fmt.Errorf("tar: %w", err)
		}
		if hdr.Name == "APKINDEX" {
			return ParseIndex(tr)
		}
	}
}

// compareVersions does a simple version comparison.
// Returns -1 if a < b, 0 if equal, 1 if a > b.
// This is a simplified comparison that splits on "." and "-" and compares
// segments numerically when possible.
func compareVersions(a, b string) int {
	if a == b {
		return 0
	}

	aParts := splitVersion(a)
	bParts := splitVersion(b)

	for i := 0; i < len(aParts) || i < len(bParts); i++ {
		var ap, bp string
		if i < len(aParts) {
			ap = aParts[i]
		}
		if i < len(bParts) {
			bp = bParts[i]
		}

		// Try numeric comparison.
		an, aErr := strconv.ParseInt(ap, 10, 64)
		bn, bErr := strconv.ParseInt(bp, 10, 64)
		if aErr == nil && bErr == nil {
			if an < bn {
				return -1
			}
			if an > bn {
				return 1
			}
			continue
		}

		// Fall back to string comparison.
		if ap < bp {
			return -1
		}
		if ap > bp {
			return 1
		}
	}

	return 0
}

func splitVersion(v string) []string {
	var parts []string
	current := strings.Builder{}
	for _, c := range v {
		if c == '.' || c == '-' || c == '_' {
			if current.Len() > 0 {
				parts = append(parts, current.String())
				current.Reset()
			}
		} else {
			current.WriteRune(c)
		}
	}
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	return parts
}

package apk

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"strings"
)

// ExtractFileList reads an APK (tar.gz with concatenated gzip streams) and
// returns the list of files it contains. APK v2 files contain three
// concatenated gzip streams: signature, control, and data.
func ExtractFileList(r io.Reader) ([]FileEntry, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("reading APK: %w", err)
	}

	var entries []FileEntry
	reader := bytes.NewReader(data)

	for reader.Len() > 0 {
		gz, err := gzip.NewReader(reader)
		if err != nil {
			break // No more gzip streams.
		}

		tr := tar.NewReader(gz)
		for {
			hdr, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				break
			}

			name := strings.TrimPrefix(hdr.Name, "./")
			if name == "" {
				continue
			}

			// Skip signature files (.SIGN.*).
			if strings.HasPrefix(name, ".SIGN.") {
				continue
			}

			entries = append(entries, FileEntry{
				Name:    name,
				Size:    hdr.Size,
				IsDir:   hdr.Typeflag == tar.TypeDir,
				Mode:    int64(hdr.Mode),
				ModTime: hdr.ModTime,
			})
		}

		gz.Close()
	}

	return entries, nil
}

// ExtractFile reads an APK and extracts the content of a specific file by name.
func ExtractFile(r io.Reader, filename string) ([]byte, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("reading APK: %w", err)
	}

	reader := bytes.NewReader(data)

	for reader.Len() > 0 {
		gz, err := gzip.NewReader(reader)
		if err != nil {
			break
		}

		tr := tar.NewReader(gz)
		for {
			hdr, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				break
			}

			name := strings.TrimPrefix(hdr.Name, "./")
			if name == filename {
				content, err := io.ReadAll(tr)
				if err != nil {
					gz.Close()
					return nil, fmt.Errorf("reading %s: %w", filename, err)
				}
				gz.Close()
				return content, nil
			}
		}

		gz.Close()
	}

	return nil, fmt.Errorf("file %q not found in APK", filename)
}

package render

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// PKGINFORenderer renders .PKGINFO files with formatted key-value pairs.
type PKGINFORenderer struct{}

func (r *PKGINFORenderer) Render(content []byte, width int) string {
	var b strings.Builder
	scanner := bufio.NewScanner(bytes.NewReader(content))

	for scanner.Scan() {
		line := scanner.Text()

		key, val, ok := strings.Cut(line, "=")
		if !ok {
			b.WriteString(line)
			b.WriteString("\n")
			continue
		}

		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)

		// Format special values.
		switch key {
		case "builddate":
			if sec, err := strconv.ParseInt(val, 10, 64); err == nil {
				t := time.Unix(sec, 0)
				val = fmt.Sprintf("%s (%s)", val, t.Format("2006-01-02 15:04:05 MST"))
			}
		case "size":
			if n, err := strconv.ParseInt(val, 10, 64); err == nil {
				val = fmt.Sprintf("%s (%s)", val, humanBytes(uint64(n)))
			}
		}

		fmt.Fprintf(&b, "%s = %s\n", key, val)
	}

	return b.String()
}

func (r *PKGINFORenderer) Name() string {
	return "pkginfo"
}

func humanBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}

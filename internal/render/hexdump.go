package render

import (
	"fmt"
	"strings"
)

// HexdumpRenderer renders content as an xxd-style hex dump.
// Adapted from dagdotdev's internal/xxd package, with HTML escaping removed.
type HexdumpRenderer struct{}

func (r *HexdumpRenderer) Render(content []byte, width int) string {
	// Limit to 16KB for display.
	data := content
	truncated := false
	if len(data) > 16*1024 {
		data = data[:16*1024]
		truncated = true
	}

	var b strings.Builder
	var ascii []byte

	for i, r := range data {
		if i%16 == 0 {
			fmt.Fprintf(&b, "%08x:", i)
			ascii = nil
		}
		if i%2 == 0 {
			b.WriteByte(' ')
		}

		if r < 32 || r > 126 {
			ascii = append(ascii, '.')
		} else {
			ascii = append(ascii, r)
		}

		fmt.Fprintf(&b, "%02x", r)

		if (i+1)%16 == 0 {
			b.WriteString("  ")
			b.Write(ascii)
			b.WriteByte('\n')
		}
	}

	// Handle last incomplete line.
	rem := len(data) % 16
	if rem != 0 {
		for i := rem; i < 16; i++ {
			if i%2 == 0 {
				b.WriteByte(' ')
			}
			b.WriteString("  ")
		}
		b.WriteString("  ")
		b.Write(ascii)
		b.WriteByte('\n')
	}

	if truncated {
		fmt.Fprintf(&b, "\n... truncated (showing first 16384 of %d bytes)", len(content))
	}

	return b.String()
}

func (r *HexdumpRenderer) Name() string {
	return "hexdump"
}

// Package color provides RGB values and hex (#RRGGBB) conversion.
package color

import (
	"fmt"
	"strings"
)

// RGB is a 24-bit color.
type RGB struct{ R, G, B uint8 }

// ParseHex accepts "#rrggbb" or "rrggbb" (case-insensitive).
func ParseHex(s string) (RGB, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return RGB{}, fmt.Errorf("invalid hex color %q: want 6 hex digits", s)
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return RGB{}, fmt.Errorf("invalid hex color %q: non-hex digit %q", s, c)
		}
	}
	var r, g, b uint8
	if _, err := fmt.Sscanf(strings.ToLower(s), "%02x%02x%02x", &r, &g, &b); err != nil {
		return RGB{}, fmt.Errorf("invalid hex color %q: %w", s, err)
	}
	return RGB{r, g, b}, nil
}

// Hex returns the color as "#RRGGBB" (uppercase).
func (c RGB) Hex() string { return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B) }

// ClampInt clamps an int to the 0..255 range and returns it as uint8.
func ClampInt(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

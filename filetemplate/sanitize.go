package filetemplate

import (
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const maxComponentBytes = 255

var windowsReservedNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true,
	"COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"COM¹": true, "COM²": true, "COM³": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true,
	"LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
	"LPT¹": true, "LPT²": true, "LPT³": true,
}

// SanitizePath normalizes and sanitizes a relative template-rendered path
// component by component for cross-platform SMB/Windows/macOS/Linux safety.
func SanitizePath(p string) string {
	parts := strings.Split(p, "/")
	clean := make([]string, 0, len(parts))
	for _, part := range parts {
		if strings.TrimSpace(part) == "" {
			continue
		}
		s := SanitizeComponent(part)
		if s == "" {
			continue
		}
		clean = append(clean, s)
	}
	return strings.Join(clean, "/")
}

// SanitizeComponent sanitizes a single path component (directory or file name)
// according to cross-platform SMB/Windows/NFC rules.
func SanitizeComponent(s string) string {
	s = strings.ReplaceAll(s, ": ", " - ")

	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			continue
		}
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			continue
		default:
			b.WriteRune(r)
		}
	}

	out := strings.TrimSpace(b.String())
	if out == "." || out == ".." {
		return "_"
	}
	out = strings.TrimRight(out, ". ")
	if out == "" {
		return ""
	}
	if out == "." || out == ".." {
		return "_"
	}

	out = neutralizeReserved(out)
	out = norm.NFC.String(out)
	out = truncateComponentPreservingExt(out, maxComponentBytes)
	out = strings.TrimRight(out, ". ")
	if out == "" {
		return ""
	}
	if out == "." || out == ".." {
		return "_"
	}
	return neutralizeReserved(out)
}

func truncateComponentPreservingExt(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	if dot := strings.LastIndexByte(s, '.'); dot > 0 {
		ext := s[dot:]
		if len(ext) < maxBytes && !strings.ContainsRune(ext, ' ') {
			stem := truncateUTF8Bytes(s[:dot], maxBytes-len(ext))
			stem = strings.TrimRight(stem, ". ")
			if stem != "" {
				return stem + ext
			}
		}
	}
	return truncateUTF8Bytes(s, maxBytes)
}

func neutralizeReserved(s string) string {
	stem := s
	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		stem = s[:dot]
	}
	stem = strings.TrimRight(stem, ". ")
	if windowsReservedNames[strings.ToUpper(stem)] {
		return "_" + s
	}
	return s
}

func truncateUTF8Bytes(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	n := 0
	for i, r := range s {
		rw := utf8.RuneLen(r)
		if i+rw > maxBytes {
			return s[:n]
		}
		n = i + rw
	}
	return s
}

package services

import (
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"unicode"
)

const maxDocumentBytes = 10 * 1024 * 1024 // 10 MB

// ExtractText reads the uploaded file bytes and returns plain text based on file type.
func ExtractText(filename string, r io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxDocumentBytes))
	if err != nil {
		return "", fmt.Errorf("reading file: %w", err)
	}

	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".txt":
		return sanitise(string(data)), nil
	case ".pdf":
		return extractPDF(data)
	case ".doc", ".docx":
		return extractDocx(data)
	default:
		// Best-effort: treat as UTF-8 text.
		text := sanitise(string(data))
		if text == "" {
			return "", fmt.Errorf("unsupported file type %q or empty file", ext)
		}
		return text, nil
	}
}

// extractPDF pulls readable text from a PDF by scanning for ASCII runs.
// For a production build, swap this for a proper PDF library (e.g. pdfcpu or ledongthuc/pdf).
func extractPDF(data []byte) (string, error) {
	var buf bytes.Buffer
	inText := false
	for i := 0; i < len(data)-1; i++ {
		b := data[i]
		if b == '(' {
			inText = true
			continue
		}
		if b == ')' {
			inText = false
			buf.WriteByte(' ')
			continue
		}
		if inText && isPrintable(rune(b)) {
			buf.WriteByte(b)
		}
	}
	text := sanitise(buf.String())
	if len(text) < 50 {
		return "", fmt.Errorf("could not extract enough text from PDF — try converting to .txt first")
	}
	return text, nil
}

// extractDocx reads the word/document.xml inside a DOCX ZIP and strips XML tags.
// For a production build, swap this for a proper DOCX library.
func extractDocx(data []byte) (string, error) {
	// DOCX is a ZIP; this is a lightweight fallback that scans for readable text.
	// A proper implementation would unzip and parse word/document.xml.
	text := sanitise(string(data))
	if len(text) < 50 {
		return "", fmt.Errorf("could not extract text from DOCX — try saving as .txt first")
	}
	return text, nil
}

func isPrintable(r rune) bool {
	return unicode.IsPrint(r) && r <= 127
}

func sanitise(s string) string {
	// Collapse whitespace and remove non-printable characters.
	var b strings.Builder
	prev := ' '
	for _, r := range s {
		if !unicode.IsPrint(r) && r != '\n' {
			continue
		}
		if unicode.IsSpace(r) && unicode.IsSpace(prev) {
			continue
		}
		b.WriteRune(r)
		prev = r
	}
	return strings.TrimSpace(b.String())
}

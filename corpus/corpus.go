// Package corpus imports RIS and NBIB bibliographic records and reports
// conservative, explainable duplicate evidence. It performs no I/O.
package corpus

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"strings"
	"unicode/utf8"
)

const (
	FormatRIS  = "ris"
	FormatNBIB = "nbib"
)

var (
	ErrInvalidFormat  = errors.New("corpus format not recognised")
	ErrFormatMismatch = errors.New("corpus content contradicts its file extension")
	ErrInvalidUTF8    = errors.New("corpus file is not valid UTF-8")
	ErrSourceIdentity = errors.New("invalid source digest or record position")
)

const (
	IdentifierDOI  = "doi"
	IdentifierPMID = "pmid"
	IdentifierPII  = "pii"
)

// Field preserves the tag, unfolded value and inclusive source line range.
// Exact spelling, indentation and line endings remain in the caller's bytes.
type Field struct {
	Tag       string
	Value     string
	StartLine int
	EndLine   int
}

// Identifier carries a source value. Line is zero for caller-supplied records
// without file provenance.
type Identifier struct {
	Kind  string
	Value string
	Line  int
}

type Record struct {
	Position         int
	StartLine        int
	EndLine          int
	Title            string
	Authors          []string
	Year             *int
	Identifiers      []Identifier
	Abstract         string
	PublicationTypes []string
	Fields           []Field
}

type Diagnostic struct {
	Line     int
	Position int // Zero denotes a line outside a record.
	Code     string
	Message  string
}

type Parsed struct {
	Format       string
	SourceDigest string // SHA-256 of the exact input bytes, including any BOM.
	Records      []Record
	Diagnostics  []Diagnostic
}

// SourceRecordKey identifies a position in exact source bytes. Repeated imports
// of those bytes share this key. Supply a separate occurrence reference to
// Match when comparing multiple imports of the same record.
func SourceRecordKey(sourceDigest string, position int) (string, error) {
	raw, ok := strings.CutPrefix(sourceDigest, "sha256:")
	if !ok || len(raw) != sha256.Size*2 || position < 1 {
		return "", ErrSourceIdentity
	}
	if _, err := hex.DecodeString(raw); err != nil {
		return "", ErrSourceIdentity
	}
	return fmt.Sprintf("corpus-source-record-v1:sha256:%s:%d", strings.ToLower(raw), position), nil
}

// Parse reads one UTF-8 export, using a recognised file extension or a record
// start tag to select the format. Recoverable defects are reported alongside
// the records. A recognised extension can yield zero records.
func Parse(fileName string, content []byte) (Parsed, error) {
	if !utf8.Valid(content) {
		return Parsed{}, ErrInvalidUTF8
	}
	declared := ""
	switch strings.ToLower(path.Ext(strings.ReplaceAll(fileName, "\\", "/"))) {
	case ".ris":
		declared = FormatRIS
	case ".nbib":
		declared = FormatNBIB
	}

	raw := strings.TrimPrefix(string(content), "\ufeff")
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	lines := strings.Split(raw, "\n")
	sniffed := sniffFormat(lines)
	if declared != "" && sniffed != "" && declared != sniffed {
		return Parsed{}, fmt.Errorf("%w: extension says %s, record starts as %s", ErrFormatMismatch, declared, sniffed)
	}
	if declared == "" {
		declared = sniffed
	}
	if declared == "" {
		return Parsed{}, ErrInvalidFormat
	}

	return parseLines(declared, fmt.Sprintf("sha256:%x", sha256.Sum256(content)), lines), nil
}

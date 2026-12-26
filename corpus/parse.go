package corpus

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	DiagBadTag             = "IMPORT_BAD_TAG"
	DiagBadYear            = "IMPORT_BAD_YEAR"
	DiagNoTitle            = "IMPORT_NO_TITLE"
	DiagMissingEnd         = "IMPORT_MISSING_END"
	DiagUnexpectedEnd      = "IMPORT_UNEXPECTED_END"
	DiagInvalidIdentifier  = "IMPORT_INVALID_IDENTIFIER"
	DiagIdentifierConflict = "IMPORT_IDENTIFIER_CONFLICT"
	DiagMultipleValues     = "IMPORT_MULTIPLE_VALUES"
	DiagAuthorListMismatch = "IMPORT_AUTHOR_LIST_MISMATCH"

	// DiagRISAbstractContinuation is emitted once per recovered abstract field.
	DiagRISAbstractContinuation = "IMPORT_RIS_ABSTRACT_CONTINUATION"
)

var (
	tagPattern  = regexp.MustCompile("^([A-Z][A-Z0-9]{1,3})[ \t]*-[ \t]*(.*)$")
	yearPattern = regexp.MustCompile("(?:^|[^0-9])([0-9]{4})(?:[^0-9]|$)")
	// Indentation can mark prose such as CT: or CT-guided. Only clear
	// metadata forms override it. Recovery without indentation is stricter.
	risAbstractMetadata = regexp.MustCompile(
		`(?i)^(?:[a-z][a-z0-9]{1,3}(?:[ \t]+[-–—]|[-–—][ \t])|` +
			`(?:DOI?|AU|A1|AB|N2|TY|ER|TI|T1|PY|Y1|UR|ID|JO|JF|T2|VL|IS|SP|EP|PB|SN)(?:[ \t]*[:=]|[ \t]{2,}\S)|` +
			`DOI?[ \t]*[-–—]?[ \t]*(?:10\.|https?://)|(?:AU|A1)[ \t]+\p{L}[\p{L}\p{M} .'’\-]*,[ \t]*\p{L}|` +
			`(?:PY|Y1)[ \t]+[0-9]{4}\b|(?:ER|TY(?:[ \t]+[a-z0-9]{2,5})?)$)`,
	)
	risUnindentedTagLike = regexp.MustCompile(`^(?:[A-Z][A-Z0-9][ \t]*[:=]|[A-Z][A-Z0-9]{1,3}[ \t]*[-–—]|[A-Za-z][A-Za-z0-9][ \t]{2,}\S)`)
)

func sniffFormat(lines []string) string {
	for _, line := range lines {
		switch tag, _, _ := strings.Cut(line, "-"); strings.TrimRight(tag, " \t") {
		case "TY":
			if _, _, ok := splitTag(line, FormatRIS); ok {
				return FormatRIS
			}
		case "PMID":
			if _, _, ok := splitTag(line, FormatNBIB); ok {
				return FormatNBIB
			}
		}
	}
	return ""
}

func splitTag(line, format string) (string, string, bool) {
	match := tagPattern.FindStringSubmatch(line)
	if match == nil || (format == FormatRIS && len(match[1]) != 2) {
		return "", "", false
	}
	return match[1], strings.TrimSpace(match[2]), true
}

func parseLines(format, sourceDigest string, lines []string) Parsed {
	result := Parsed{Format: format, SourceDigest: sourceDigest}
	var record *Record
	var field Field
	var value strings.Builder
	var recoveredUnindented bool

	diagnose := func(line int, code, message string) {
		position := 0
		if record != nil {
			position = record.Position
		}
		result.Diagnostics = append(result.Diagnostics, Diagnostic{Line: line, Position: position, Code: code, Message: message})
	}

	flushField := func() {
		if field.Tag == "" {
			return
		}
		field.Value = value.String()
		record.Fields = append(record.Fields, field)
		field = Field{}
		value.Reset()
		recoveredUnindented = false
	}
	finish := func(explicitEnd bool) {
		if record == nil {
			return
		}
		flushField()
		if format == FormatRIS && !explicitEnd {
			diagnose(record.EndLine, DiagMissingEnd, "RIS record ended without ER")
		}
		fillRecord(record, format, diagnose)
		result.Records = append(result.Records, *record)
		record = nil
	}

	for index, line := range lines {
		lineNumber := index + 1
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if format == FormatNBIB {
				finish(false)
			}
			// A continuation must immediately follow its field.
			flushField()
			continue
		}
		tag, initialValue, ok := splitTag(line, format)
		if !ok {
			indented := line[0] == ' ' || line[0] == '\t'
			risAbstract := format == FormatRIS && (field.Tag == "AB" || field.Tag == "N2")
			looksLikeMetadata := risAbstract && (risAbstractMetadata.MatchString(trimmed) ||
				!indented && risUnindentedTagLike.MatchString(trimmed))
			if field.Tag != "" && (indented || risAbstract) && !looksLikeMetadata {
				if !indented && !recoveredUnindented {
					diagnose(lineNumber, DiagRISAbstractContinuation, "recovered unindented RIS abstract text")
					recoveredUnindented = true
				}
				if value.Len() > 0 {
					value.WriteByte(' ')
				}
				value.WriteString(trimmed)
				field.EndLine = lineNumber
				record.EndLine = lineNumber
				continue
			}
			flushField()
			if record != nil {
				record.EndLine = lineNumber
			}
			diagnose(lineNumber, DiagBadTag, "unrecognised import line")
			continue
		}
		if (format == FormatRIS && tag == "TY") || (format == FormatNBIB && tag == "PMID") {
			finish(false)
			record = &Record{
				Position: len(result.Records) + 1, StartLine: lineNumber,
			}
		}
		if record == nil {
			if format == FormatRIS && tag == "ER" {
				diagnose(lineNumber, DiagUnexpectedEnd, "RIS terminator outside a record")
			} else {
				diagnose(lineNumber, DiagBadTag, "field outside a record")
			}
			continue
		}
		flushField()
		record.EndLine = lineNumber
		field = Field{Tag: tag, StartLine: lineNumber, EndLine: lineNumber}
		value.WriteString(initialValue)
		if format == FormatRIS && tag == "ER" {
			finish(true)
		}
	}
	finish(false)
	slices.SortStableFunc(result.Diagnostics, func(a, b Diagnostic) int { return a.Line - b.Line })
	return result
}

func fillRecord(record *Record, format string, diagnose func(int, string, string)) {
	var titles, years, abstracts []Field
	var alternateTitles, alternateYears, alternateAbstracts []Field
	var authors, alternateAuthors []string
	for _, field := range record.Fields {
		if format == FormatRIS {
			switch field.Tag {
			case "TI", "T1":
				titles = append(titles, field)
			case "CT":
				alternateTitles = append(alternateTitles, field)
			case "PY":
				years = append(years, field)
			case "Y1":
				alternateYears = append(alternateYears, field)
			case "AB":
				abstracts = append(abstracts, field)
			case "N2":
				alternateAbstracts = append(alternateAbstracts, field)
			case "AU":
				authors = appendNonempty(authors, field.Value)
			case "A1":
				alternateAuthors = appendNonempty(alternateAuthors, field.Value)
			case "TY":
				record.PublicationTypes = appendNonempty(record.PublicationTypes, field.Value)
			case "DO":
				record.Identifiers = append(record.Identifiers, Identifier{IdentifierDOI, field.Value, field.StartLine})
			}
			continue
		}
		switch field.Tag {
		case "TI":
			titles = append(titles, field)
		case "DP":
			years = append(years, field)
		case "AB":
			abstracts = append(abstracts, field)
		case "FAU":
			authors = appendNonempty(authors, field.Value)
		case "AU":
			alternateAuthors = appendNonempty(alternateAuthors, field.Value)
		case "PT":
			record.PublicationTypes = appendNonempty(record.PublicationTypes, field.Value)
		case "PMID":
			record.Identifiers = append(record.Identifiers, Identifier{IdentifierPMID, field.Value, field.StartLine})
		case "AID", "LID":
			if marker := strings.LastIndexByte(field.Value, '['); marker >= 0 {
				value := strings.TrimSpace(field.Value[:marker])
				switch strings.ToLower(field.Value[marker:]) {
				case "[doi]":
					record.Identifiers = append(record.Identifiers, Identifier{IdentifierDOI, value, field.StartLine})
				case "[pii]":
					record.Identifiers = append(record.Identifiers, Identifier{IdentifierPII, value, field.StartLine})
				}
			}
		}
	}
	record.Title = firstValue(append(titles, alternateTitles...), "title", diagnose)
	if record.Title == "" {
		diagnose(record.StartLine, DiagNoTitle, "record has no title")
	}
	record.Abstract = firstValue(append(abstracts, alternateAbstracts...), "abstract", diagnose)
	for _, field := range append(years, alternateYears...) {
		match := yearPattern.FindStringSubmatch(field.Value)
		if match != nil {
			year, _ := strconv.Atoi(match[1])
			if year > 0 {
				if record.Year == nil {
					record.Year = &year
				} else if *record.Year != year {
					diagnose(field.StartLine, DiagMultipleValues, "different publication years; kept the first usable value")
				}
				continue
			}
		}
		diagnose(field.StartLine, DiagBadYear, "unusable publication year")
	}
	record.Authors = authors
	if len(alternateAuthors) > len(authors) {
		record.Authors = alternateAuthors
	}
	if len(authors) > 0 && len(alternateAuthors) > 0 && len(authors) != len(alternateAuthors) {
		diagnose(record.StartLine, DiagAuthorListMismatch, "author lists have different lengths; kept the longer list")
	}

	first := make(map[string]string)
	for _, id := range record.Identifiers {
		if id.Kind != IdentifierDOI && id.Kind != IdentifierPMID {
			continue
		}
		normalized := normalizeIdentifier(id)
		if normalized == "" {
			diagnose(id.Line, DiagInvalidIdentifier, "invalid "+id.Kind+" value")
		} else if previous, ok := first[id.Kind]; !ok {
			first[id.Kind] = normalized
		} else if normalized != previous {
			diagnose(id.Line, DiagIdentifierConflict, "distinct "+id.Kind+" values in one record")
		}
	}
}

func appendNonempty(values []string, value string) []string {
	if value != "" {
		return append(values, value)
	}
	return values
}

func firstValue(fields []Field, name string, diagnose func(int, string, string)) string {
	first := ""
	for _, field := range fields {
		if field.Value == "" {
			continue
		}
		if first == "" {
			first = field.Value
		} else if first != field.Value {
			diagnose(field.StartLine, DiagMultipleValues, "different "+name+" values; kept the first usable value")
		}
	}
	return first
}

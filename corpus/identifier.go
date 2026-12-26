package corpus

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var doiPattern = regexp.MustCompile("^10\\.[0-9]{4,}(\\.[0-9]+)*/.+$")

// NormalizeDOI accepts a bare DOI, a doi: prefix or an HTTP(S) DOI resolver
// URL. The empty result indicates an unsupported or invalid spelling.
// A syntactically valid value does not establish that a DOI is registered.
func NormalizeDOI(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 4 && strings.EqualFold(value[:4], "doi:") {
		value = strings.TrimSpace(value[4:])
	}
	lower := asciiLower(value)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		// Parse the original spelling so percent escapes and suffixes survive.
		parsed, err := url.Parse(value)
		if err != nil || parsed.User != nil {
			return ""
		}
		host := asciiLower(parsed.Host)
		if host != "doi.org" && host != "dx.doi.org" {
			return ""
		}
		value = strings.TrimPrefix(parsed.Path, "/")
	}
	if !utf8.ValidString(value) || strings.IndexFunc(value, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
	}) >= 0 {
		return ""
	}
	normalized := asciiLower(value)
	if !doiPattern.MatchString(normalized) {
		return ""
	}
	return normalized
}

// DOI equivalence folds ASCII letters only. Other Unicode code points may
// distinguish two registered identifiers.
func asciiLower(value string) string {
	return strings.Map(func(character rune) rune {
		if character >= 'A' && character <= 'Z' {
			return character + ('a' - 'A')
		}
		return character
	}, value)
}

func normalizeIdentifier(id Identifier) string {
	switch id.Kind {
	case IdentifierDOI:
		return NormalizeDOI(id.Value)
	case IdentifierPMID:
		value := strings.TrimSpace(id.Value)
		for _, character := range value {
			if character < '0' || character > '9' {
				return ""
			}
		}
		return strings.TrimLeft(value, "0")
	default:
		return ""
	}
}

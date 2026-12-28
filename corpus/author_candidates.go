package corpus

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	AuthorVariantProfile        = "corpus-match-author-variants-v1"
	RuleAuthorVariant           = "title_author_initial_year"
	authorVariantMaxComparisons = 100000
)

type variantKey struct {
	title, surname string
	initial        rune
	year           int
}

type variantRecord struct {
	indexedRecord
	key         variantKey
	abbreviated bool
}

func variantAuthor(value string) (string, rune, bool, bool) {
	value = strings.ToLower(strings.TrimSpace(value))
	var surname, given string
	if strings.Contains(value, ",") {
		var ok bool
		surname, given, ok = strings.Cut(value, ",")
		if !ok || strings.Contains(given, ",") {
			return "", 0, false, false
		}
		surname, given = strings.TrimSpace(surname), strings.TrimSpace(given)
	} else {
		parts := strings.Fields(value)
		if len(parts) != 2 {
			return "", 0, false, false
		}
		surname, given = parts[0], parts[1]
	}
	given = strings.TrimSuffix(given, ".")
	if surname == "" || given == "" {
		return "", 0, false, false
	}
	hasLetter := false
	for _, r := range surname {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if !unicode.IsLetter(r) && r != '-' && r != '\'' {
			return "", 0, false, false
		}
	}
	if !hasLetter {
		return "", 0, false, false
	}
	for _, r := range given {
		if !unicode.IsLetter(r) {
			return "", 0, false, false
		}
	}
	initial, _ := utf8.DecodeRuneInString(given)
	return surname, initial, utf8.RuneCountInString(given) == 1, true
}

// MatchWithAuthorVariants preserves Match candidates first and adds bounded,
// advisory initial-versus-full-name candidates. Initials express ambiguity,
// never identity. An incomplete result includes candidate-limit or work-limit
// exhaustion. Group membership remains governed by Match.
func MatchWithAuthorVariants(records []MatchRecord, options MatchOptions) (MatchResult, error) {
	result, err := Match(records, options)
	if err != nil {
		return MatchResult{}, err
	}
	result.Profile = AuthorVariantProfile
	if result.CandidatesTruncated {
		return result, nil
	}
	limit := options.MaxCandidates
	if limit == 0 {
		limit = DefaultMaxCandidates
	}
	byRef := make(map[string]indexedRecord, len(records))
	for _, item := range records {
		byRef[item.Ref] = indexRecord(item)
	}
	groupByRef := make(map[string]int, len(records))
	var ordered []variantRecord
	for groupIndex, group := range result.Groups {
		for _, ref := range group.Members {
			groupByRef[ref] = groupIndex
			indexed := byRef[ref]
			if len(indexed.Record.Authors) == 0 || indexed.Record.Year == nil || *indexed.Record.Year < 1 || *indexed.Record.Year > 9999 {
				continue
			}
			surname, initial, abbreviated, ok := variantAuthor(indexed.Record.Authors[0])
			title := foldComparison(indexed.Record.Title)
			if !ok || title == "" {
				continue
			}
			ordered = append(ordered, variantRecord{indexedRecord: indexed, key: variantKey{title, surname, initial, *indexed.Record.Year}, abbreviated: abbreviated})
		}
	}
	buckets := map[bool]map[variantKey][]int{true: {}, false: {}}
	for i, record := range ordered {
		bucket := buckets[record.abbreviated]
		bucket[record.key] = append(bucket[record.key], i)
	}
	existing := make(map[[2]string]bool, len(result.Candidates))
	for _, pair := range result.Candidates {
		existing[[2]string{pair.Left, pair.Right}] = true
	}
	comparisons := 0
	for _, left := range ordered {
		for year := left.key.year - 1; year <= left.key.year+1; year++ {
			key := left.key
			key.year = year
			bucket := buckets[!left.abbreviated][key]
			start := sort.Search(len(bucket), func(i int) bool {
				return groupByRef[ordered[bucket[i]].Ref] > groupByRef[left.Ref]
			})
			for _, index := range bucket[start:] {
				right := ordered[index]
				comparisons++
				if comparisons > authorVariantMaxComparisons {
					result.CandidatesTruncated = true
					orderCandidates(result.Candidates)
					return result, nil
				}
				a, b := left.Ref, right.Ref
				if a > b {
					a, b = b, a
				}
				if existing[[2]string{a, b}] {
					continue
				}
				if len(result.Candidates) == limit {
					result.CandidatesTruncated = true
					orderCandidates(result.Candidates)
					return result, nil
				}
				pair := explainCandidate(left.indexedRecord, right.indexedRecord, map[string]doiCohort{})
				delta := left.key.year - right.key.year
				if delta < 0 {
					delta = -delta
				}
				pair.Evidence = append(pair.Evidence, Evidence{Rule: RuleAuthorVariant, Title: left.key.title, FirstAuthor: fmt.Sprintf("%s %c", left.key.surname, left.key.initial), YearDelta: delta})
				result.Candidates = append(result.Candidates, pair)
				existing[[2]string{a, b}] = true
			}
		}
	}
	slices.SortFunc(result.Candidates, func(a, b Candidate) int {
		if x := strings.Compare(a.Left, b.Left); x != 0 {
			return x
		}
		return strings.Compare(a.Right, b.Right)
	})
	return result, nil
}

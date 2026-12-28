package corpus

import (
	"fmt"
	"slices"
	"strings"
)

// DOITitleAdvisoryVersion identifies the comparison used by
// AssessDOIGroupTitles independently of the matching profile.
const DOITitleAdvisoryVersion = "corpus-doi-title-advisory-v1"

// DOITitleEvidence identifies the source occurrence and its title.
type DOITitleEvidence struct {
	Ref             string
	Title           string
	ComparisonTitle string
}

// DOITitleAdvisory describes differing nonempty titles in a DOI group.
// The advisory is a prompt for review, not a determination of identity.
type DOITitleAdvisory struct {
	DOI    string
	Titles []DOITitleEvidence
}

// AssessDOIGroupTitles compares titles within DOI groups from Match. Supply
// the same records and result together. It never changes the match result.
// Whitespace-only titles are excluded. At least two distinct nonempty titles
// after foldComparison produce an advisory. Returned titles are ordered by
// occurrence reference, and advisories by DOI.
//
// This function validates references and DOI membership. It cannot verify
// that other record fields are unchanged since the Match call. Callers should
// retain their input and the library and advisory versions for replay.
func AssessDOIGroupTitles(records []MatchRecord, result MatchResult) ([]DOITitleAdvisory, error) {
	if result.Profile != MatchProfileVersion && result.Profile != AuthorVariantProfile {
		return nil, fmt.Errorf("%w: unexpected matching profile", ErrInvalidMatchInput)
	}
	byRef := make(map[string]Record, len(records))
	for _, input := range records {
		if strings.TrimSpace(input.Ref) == "" {
			return nil, fmt.Errorf("%w: missing occurrence reference", ErrInvalidMatchInput)
		}
		if _, exists := byRef[input.Ref]; exists {
			return nil, fmt.Errorf("%w: repeated occurrence reference", ErrInvalidMatchInput)
		}
		byRef[input.Ref] = input.Record
	}

	seenRefs := make(map[string]bool, len(records))
	seenDOIs := make(map[string]bool)
	var advisories []DOITitleAdvisory
	for _, group := range result.Groups {
		if len(group.Members) == 0 {
			return nil, fmt.Errorf("%w: empty group", ErrInvalidMatchInput)
		}
		if group.Rule == RuleDOI {
			if len(group.Members) < 2 || group.DOI == "" ||
				NormalizeDOI(group.DOI) != group.DOI || seenDOIs[group.DOI] {
				return nil, fmt.Errorf("%w: invalid DOI group", ErrInvalidMatchInput)
			}
			seenDOIs[group.DOI] = true
		}
		var titles []DOITitleEvidence
		distinct := make(map[string]bool)
		for _, ref := range group.Members {
			record, exists := byRef[ref]
			if !exists || seenRefs[ref] {
				return nil, fmt.Errorf("%w: invalid group member", ErrInvalidMatchInput)
			}
			seenRefs[ref] = true
			if group.Rule != RuleDOI {
				continue
			}
			indexed := indexRecord(MatchRecord{Ref: ref, Record: record})
			if len(indexed.dois) != 1 || indexed.dois[0] != group.DOI {
				return nil, fmt.Errorf("%w: DOI group does not match records", ErrInvalidMatchInput)
			}
			title := foldComparison(record.Title)
			if title == "" {
				continue
			}
			distinct[title] = true
			titles = append(titles, DOITitleEvidence{Ref: ref, Title: record.Title, ComparisonTitle: title})
		}
		if len(distinct) > 1 {
			slices.SortFunc(titles, func(a, b DOITitleEvidence) int { return strings.Compare(a.Ref, b.Ref) })
			advisories = append(advisories, DOITitleAdvisory{DOI: group.DOI, Titles: titles})
		}
	}
	if len(seenRefs) != len(records) {
		return nil, fmt.Errorf("%w: records missing from groups", ErrInvalidMatchInput)
	}
	slices.SortFunc(advisories, func(a, b DOITitleAdvisory) int { return strings.Compare(a.DOI, b.DOI) })
	return advisories, nil
}

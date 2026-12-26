package corpus

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
)

const (
	MatchProfileVersion   = "corpus-match-v1"
	DefaultMaxCandidates  = 10000
	RuleDOI               = "doi"
	RulePMID              = "pmid"
	RuleTitleAuthorYear   = "title_first_author_year"
	RuleSingleton         = "singleton"
	ConflictDOI           = "conflicting_doi"
	ConflictPMID          = "conflicting_pmid"
	ConflictDOICohortPMID = "shared_doi_blocked_by_pmid_conflict"
)

var ErrInvalidMatchInput = errors.New("invalid corpus match input")

type MatchRecord struct {
	Ref    string // Unique, stable reference to this input occurrence.
	Record Record
}

type MatchOptions struct {
	MaxCandidates int // Zero selects DefaultMaxCandidates.
}

type Group struct {
	Members         []string
	Representative  string
	Rule            string
	DOI             string // The normalized identifier used for a DOI group.
	DisplayAbstract string
	AbstractFrom    string
}

type Evidence struct {
	Rule        string
	Identifier  string // Normalized value for DOI or PMID evidence.
	Title       string // Normalized comparison value for title/author/year.
	FirstAuthor string // Normalized author comparison value.
	YearDelta   int
}

type Candidate struct {
	Left      string
	Right     string
	Evidence  []Evidence
	Conflicts []string
}

type MatchResult struct {
	Profile             string
	Groups              []Group
	Candidates          []Candidate
	CandidatesTruncated bool
}

type indexedRecord struct {
	MatchRecord
	dois, pmids []string
	title       string
	author      string
	year        int
	group       int
}

type doiCohort struct {
	pmid       string
	conflicted bool
}

type candidateKey struct {
	rule   string
	value  string
	author string
	year   int
}

// Match groups records only on a shared, syntactically valid DOI when the
// identifier evidence is consistent. PMID and title/author/year evidence
// can create candidates between groups. Membership and the bounded candidate
// traversal are deterministic for a fixed set of occurrence references.
func Match(records []MatchRecord, options MatchOptions) (MatchResult, error) {
	limit := options.MaxCandidates
	if limit < 0 {
		return MatchResult{}, fmt.Errorf("%w: negative candidate limit", ErrInvalidMatchInput)
	}
	if limit == 0 {
		limit = DefaultMaxCandidates
	}

	indexed := make([]indexedRecord, len(records))
	for index, record := range records {
		if strings.TrimSpace(record.Ref) == "" {
			return MatchResult{}, fmt.Errorf("%w: missing occurrence reference", ErrInvalidMatchInput)
		}
		indexed[index] = indexRecord(record)
	}
	slices.SortFunc(indexed, func(a, b indexedRecord) int { return strings.Compare(a.Ref, b.Ref) })
	for index := 1; index < len(indexed); index++ {
		if indexed[index-1].Ref == indexed[index].Ref {
			return MatchResult{}, fmt.Errorf("%w: repeated occurrence reference", ErrInvalidMatchInput)
		}
	}

	cohorts := map[string]doiCohort{}
	for _, record := range indexed {
		if len(record.dois) != 1 {
			continue
		}
		doi := record.dois[0]
		cohort := cohorts[doi]
		for _, pmid := range record.pmids {
			if cohort.pmid == "" {
				cohort.pmid = pmid
			} else if cohort.pmid != pmid {
				cohort.conflicted = true
			}
		}
		cohorts[doi] = cohort
	}

	result := MatchResult{Profile: MatchProfileVersion}
	byDOI := map[string]int{}
	members := make([][]int, 0, len(indexed))
	for index := range indexed {
		record := &indexed[index]
		doi := ""
		if len(record.dois) == 1 && !cohorts[record.dois[0]].conflicted {
			doi = record.dois[0]
		}
		groupIndex, found := byDOI[doi]
		if !found {
			groupIndex = len(result.Groups)
			result.Groups = append(result.Groups, Group{Representative: record.Ref, Rule: RuleSingleton})
			members = append(members, nil)
			if doi != "" {
				byDOI[doi] = groupIndex
			}
		}
		record.group = groupIndex
		members[groupIndex] = append(members[groupIndex], index)
		group := &result.Groups[groupIndex]
		group.Members = append(group.Members, record.Ref)
		if len(group.Members) > 1 {
			group.Rule = RuleDOI
			group.DOI = doi
		}
		if group.AbstractFrom == "" && strings.TrimSpace(record.Record.Abstract) != "" {
			group.DisplayAbstract = record.Record.Abstract
			group.AbstractFrom = record.Ref
		}
	}

	result.Candidates, result.CandidatesTruncated = findCandidates(indexed, members, cohorts, limit)
	return result, nil
}

func indexRecord(input MatchRecord) indexedRecord {
	record := indexedRecord{MatchRecord: input}
	for _, id := range input.Record.Identifiers {
		value := normalizeIdentifier(id)
		if value == "" {
			continue
		}
		switch id.Kind {
		case IdentifierDOI:
			record.dois = append(record.dois, value)
		case IdentifierPMID:
			record.pmids = append(record.pmids, value)
		}
	}
	slices.Sort(record.dois)
	record.dois = slices.Compact(record.dois)
	slices.Sort(record.pmids)
	record.pmids = slices.Compact(record.pmids)
	if len(input.Record.Authors) > 0 && input.Record.Year != nil &&
		*input.Record.Year >= 1 && *input.Record.Year <= 9999 {
		record.title = foldComparison(input.Record.Title)
		author, _, _ := strings.Cut(input.Record.Authors[0], ",")
		record.author = foldComparison(author)
		record.year = *input.Record.Year
	}
	return record
}

func foldComparison(value string) string {
	value = strings.TrimRight(strings.TrimSpace(value), " \t.,;:!?")
	return strings.Join(strings.Fields(strings.ToLower(value)), " ")
}

func (record indexedRecord) keys(yearWindow int) []candidateKey {
	keys := make([]candidateKey, 0, len(record.dois)+len(record.pmids)+3)
	for _, doi := range record.dois {
		keys = append(keys, candidateKey{rule: RuleDOI, value: doi})
	}
	for _, pmid := range record.pmids {
		keys = append(keys, candidateKey{rule: RulePMID, value: pmid})
	}
	if record.title != "" && record.author != "" {
		for year := record.year - yearWindow; year <= record.year+yearWindow; year++ {
			keys = append(keys, candidateKey{
				rule: RuleTitleAuthorYear, value: record.title, author: record.author, year: year,
			})
		}
	}
	return keys
}

func findCandidates(records []indexedRecord, members [][]int, cohorts map[string]doiCohort, limit int) ([]Candidate, bool) {
	buckets := map[candidateKey][]int{}
	for _, group := range members {
		for _, index := range group {
			for _, key := range records[index].keys(0) {
				buckets[key] = append(buckets[key], index)
			}
		}
	}

	var candidates []Candidate
	for _, group := range members {
		for _, index := range group {
			left := records[index]
			var seen map[int]bool
			for _, key := range left.keys(1) {
				bucket := buckets[key]
				// Buckets follow group order. Skip entire groups already
				// visited, including arbitrarily large automatic groups.
				start := sort.Search(len(bucket), func(i int) bool {
					return records[bucket[i]].group > left.group
				})
				for _, other := range bucket[start:] {
					if seen[other] {
						continue
					}
					if len(candidates) == limit {
						orderCandidates(candidates)
						return candidates, true
					}
					if seen == nil {
						seen = map[int]bool{}
					}
					seen[other] = true
					candidates = append(candidates, explainCandidate(left, records[other], cohorts))
				}
			}
		}
	}
	orderCandidates(candidates)
	return candidates, false
}

func orderCandidates(candidates []Candidate) {
	slices.SortFunc(candidates, func(a, b Candidate) int {
		if order := strings.Compare(a.Left, b.Left); order != 0 {
			return order
		}
		return strings.Compare(a.Right, b.Right)
	})
}

func explainCandidate(left, right indexedRecord, cohorts map[string]doiCohort) Candidate {
	if left.Ref > right.Ref {
		left, right = right, left
	}
	candidate := Candidate{Left: left.Ref, Right: right.Ref}
	blockedDOI := false
	for _, doi := range left.dois {
		if _, found := slices.BinarySearch(right.dois, doi); found {
			candidate.Evidence = append(candidate.Evidence, Evidence{Rule: RuleDOI, Identifier: doi})
			blockedDOI = blockedDOI || cohorts[doi].conflicted
		}
	}
	for _, pmid := range left.pmids {
		if _, found := slices.BinarySearch(right.pmids, pmid); found {
			candidate.Evidence = append(candidate.Evidence, Evidence{Rule: RulePMID, Identifier: pmid})
		}
	}
	delta := left.year - right.year
	if delta < 0 {
		delta = -delta
	}
	if left.title != "" && left.title == right.title && left.author != "" &&
		left.author == right.author && delta <= 1 {
		candidate.Evidence = append(candidate.Evidence, Evidence{
			Rule: RuleTitleAuthorYear, Title: left.title, FirstAuthor: left.author, YearDelta: delta,
		})
	}
	if identifiersConflict(left.dois, right.dois) {
		candidate.Conflicts = append(candidate.Conflicts, ConflictDOI)
	}
	if identifiersConflict(left.pmids, right.pmids) {
		candidate.Conflicts = append(candidate.Conflicts, ConflictPMID)
	}
	if blockedDOI {
		candidate.Conflicts = append(candidate.Conflicts, ConflictDOICohortPMID)
	}
	return candidate
}

func identifiersConflict(left, right []string) bool {
	return len(left) > 1 || len(right) > 1 || (len(left) > 0 && len(right) > 0 && left[0] != right[0])
}

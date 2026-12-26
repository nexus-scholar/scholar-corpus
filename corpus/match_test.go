package corpus

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func fixtureRecord(ref string, year int, doi, pmid string) MatchRecord {
	record := Record{
		Title: "Shared Publication Title.", Authors: []string{"Rossi, M."}, Year: &year,
	}
	if doi != "" {
		record.Identifiers = append(record.Identifiers, Identifier{Kind: IdentifierDOI, Value: doi})
	}
	if pmid != "" {
		record.Identifiers = append(record.Identifiers, Identifier{Kind: IdentifierPMID, Value: pmid})
	}
	return MatchRecord{Ref: ref, Record: record}
}

func TestMatchEvidenceAndRepresentative(t *testing.T) {
	a := fixtureRecord("a", 2024, "https://doi.org/10.1000/Same", "0012")
	b := fixtureRecord("b", 2024, "doi:10.1000/same", "12")
	b.Record.Abstract = "Abstract from source b."
	c := fixtureRecord("c", 2025, "", "12")
	d := fixtureRecord("d", 2024, "", "")
	d.Record.Title = "Different publication"
	d.Record.Authors = nil
	result, err := Match([]MatchRecord{c, d, b, a}, MatchOptions{})
	if err != nil || result.Profile != MatchProfileVersion || result.CandidatesTruncated || len(result.Groups) != 3 {
		t.Fatalf("result: %+v, %v", result, err)
	}
	group := result.Groups[0]
	if !slices.Equal(group.Members, []string{"a", "b"}) || group.Representative != "a" ||
		group.Rule != RuleDOI || group.DOI != "10.1000/same" || group.DisplayAbstract != b.Record.Abstract || group.AbstractFrom != "b" {
		t.Fatalf("DOI group: %+v", group)
	}
	wantEvidence := []Evidence{
		{Rule: RulePMID, Identifier: "12"},
		{Rule: RuleTitleAuthorYear, Title: "shared publication title", FirstAuthor: "rossi", YearDelta: 1},
	}
	if len(result.Candidates) != 2 {
		t.Fatalf("candidates: %+v", result.Candidates)
	}
	for index, left := range []string{"a", "b"} {
		candidate := result.Candidates[index]
		if candidate.Left != left || candidate.Right != "c" || !reflect.DeepEqual(candidate.Evidence, wantEvidence) || len(candidate.Conflicts) != 0 {
			t.Fatalf("candidate: %+v", candidate)
		}
	}
	assertPartition(t, result, []string{"a", "b", "c", "d"})
}

func TestWeakEvidenceDoesNotGroupOrChain(t *testing.T) {
	a := fixtureRecord("a", 2022, "", "")
	b := fixtureRecord("b", 2023, "", "")
	b.Record.Authors[0] = "Rossi, N."
	c := fixtureRecord("c", 2024, "", "99")
	d := fixtureRecord("d", 2024, "", "99")
	d.Record.Title = "Different document"
	d.Record.Year = nil
	result, err := Match([]MatchRecord{a, b, c, d}, MatchOptions{})
	if err != nil || len(result.Groups) != 4 {
		t.Fatalf("result: %+v, %v", result, err)
	}
	if len(result.Candidates) != 3 {
		t.Fatalf("unexpected candidate edges: %+v", result.Candidates)
	}
	wantEdges := [][2]string{{"a", "b"}, {"b", "c"}, {"c", "d"}}
	for index, edge := range wantEdges {
		candidate := result.Candidates[index]
		if candidate.Left != edge[0] || candidate.Right != edge[1] || len(candidate.Evidence) != 1 {
			t.Fatalf("candidate %d: %+v", index, candidate)
		}
	}
	if result.Candidates[2].Evidence[0].Rule != RulePMID {
		t.Fatalf("PMID-only candidate: %+v", result.Candidates[2])
	}
}

func TestCandidateLimitIsDeterministicAndPreservesCompleteEvidence(t *testing.T) {
	input := []MatchRecord{
		fixtureRecord("a", 2024, "", "10"), fixtureRecord("b", 2024, "", "10"),
		fixtureRecord("c", 2024, "", "10"), fixtureRecord("d", 2024, "", "10"),
	}
	options := MatchOptions{MaxCandidates: 2}
	first, err := Match(input, options)
	if err != nil || !first.CandidatesTruncated || len(first.Candidates) != 2 || len(first.Groups) != 4 {
		t.Fatalf("limited result: %+v, %v", first, err)
	}
	for _, candidate := range first.Candidates {
		if len(candidate.Evidence) != 2 {
			t.Fatalf("partial evidence: %+v", candidate)
		}
	}
	slices.Reverse(input)
	second, err := Match(input, options)
	if err != nil || !reflect.DeepEqual(first, second) {
		t.Fatalf("permutation changed bounded result: %+v, %v", second, err)
	}
	exact, err := Match(input, MatchOptions{MaxCandidates: 6})
	if err != nil || exact.CandidatesTruncated || len(exact.Candidates) != 6 {
		t.Fatalf("incorrect exact-limit signal: %+v, %v", exact, err)
	}
}

func TestMatchDoesNotTreatMalformedOrNonDOIValuesAsAuthority(t *testing.T) {
	a := fixtureRecord("a", 2024, "https://other.example/10.1000/shared", "")
	b := fixtureRecord("b", 2024, "https://other.example/10.1000/shared", "")
	for _, record := range []*MatchRecord{&a, &b} {
		record.Record.Title = ""
		record.Record.Identifiers = append(record.Record.Identifiers, Identifier{Kind: IdentifierPII, Value: "10.1000/shared"})
	}
	result, err := Match([]MatchRecord{a, b}, MatchOptions{})
	if err != nil || len(result.Groups) != 2 || len(result.Candidates) != 0 {
		t.Fatalf("result: %+v, %v", result, err)
	}
}

func TestMatchRejectsMissingAndRepeatedOccurrenceReferences(t *testing.T) {
	input := fixtureRecord("a", 2024, "", "")
	for _, test := range []struct {
		records []MatchRecord
		options MatchOptions
	}{
		{records: []MatchRecord{{Ref: " "}}},
		{records: []MatchRecord{input, input}},
		{options: MatchOptions{MaxCandidates: -1}},
	} {
		if _, err := Match(test.records, test.options); !errors.Is(err, ErrInvalidMatchInput) {
			t.Fatalf("invalid input %+v: %v", test, err)
		}
	}
}

func assertPartition(t *testing.T, result MatchResult, want []string) {
	t.Helper()
	var got []string
	for _, group := range result.Groups {
		got = append(got, group.Members...)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("partition members = %v, want %v", got, want)
	}
}

func BenchmarkMatch(b *testing.B) {
	for _, scenario := range []string{"sparse", "dense_candidates", "one_doi_group"} {
		b.Run(scenario, func(b *testing.B) {
			records := make([]MatchRecord, 10000)
			for index := range records {
				ref := fmt.Sprintf("%05d", index)
				records[index] = fixtureRecord(ref, 2024, "", "")
				switch scenario {
				case "sparse":
					records[index].Record.Title = ref
				case "one_doi_group":
					records[index].Record.Identifiers = []Identifier{{Kind: IdentifierDOI, Value: "10.1000/shared"}}
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Match(records, MatchOptions{}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

package corpus

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

func TestDOITitleAdvisoriesPreserveMatching(t *testing.T) {
	input := []MatchRecord{
		{Ref: "a", Record: Record{Title: "Abstract A: wheat", Identifiers: []Identifier{{Kind: IdentifierDOI, Value: "10.1000/proceedings"}}}},
		{Ref: "b", Record: Record{Title: " ", Identifiers: []Identifier{{Kind: IdentifierDOI, Value: "10.1000/proceedings"}}}},
		{Ref: "c", Record: Record{Title: "Abstract B: maize", Identifiers: []Identifier{{Kind: IdentifierDOI, Value: "https://doi.org/10.1000/PROCEEDINGS"}}}},
		fixtureRecord("d", 2024, "", ""),
		fixtureRecord("e", 2024, "", ""),
		fixtureRecord("f", 2024, "", ""),
	}
	matched, err := Match(input, MatchOptions{MaxCandidates: 1})
	if err != nil || !matched.CandidatesTruncated || len(matched.Candidates) != 1 {
		t.Fatalf("bounded matching: %+v, %v", matched, err)
	}
	before := matched
	want := []DOITitleAdvisory{{
		DOI: "10.1000/proceedings",
		Titles: []DOITitleEvidence{
			{Ref: "a", Title: "Abstract A: wheat", ComparisonTitle: "abstract a: wheat"},
			{Ref: "c", Title: "Abstract B: maize", ComparisonTitle: "abstract b: maize"},
		},
	}}
	got, err := AssessDOIGroupTitles(input, matched)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("advisories: %+v, %v", got, err)
	}
	after, err := Match(input, MatchOptions{MaxCandidates: 1})
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("matching changed: %+v, %v", after, err)
	}
	slices.Reverse(input)
	reversed, err := Match(input, MatchOptions{MaxCandidates: 1})
	if err != nil {
		t.Fatal(err)
	}
	reversedAdvisories, err := AssessDOIGroupTitles(input, reversed)
	if err != nil || !reflect.DeepEqual(reversedAdvisories, want) {
		t.Fatalf("advisory order changed: %+v, %v", reversedAdvisories, err)
	}
}

func TestDOITitleAdvisoriesMissingEquivalentAndInvalid(t *testing.T) {
	first := fixtureRecord("a", 2024, "10.1000/same", "")
	second := fixtureRecord("b", 2024, "10.1000/same", "")
	first.Record.Title = "  Shared title. "
	second.Record.Title = "SHARED   TITLE!"
	result, err := Match([]MatchRecord{first, second}, MatchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	advisories, err := AssessDOIGroupTitles([]MatchRecord{first, second}, result)
	if err != nil || len(advisories) != 0 {
		t.Fatalf("equivalent titles: %+v, %v", advisories, err)
	}
	second.Record.Title = ""
	advisories, err = AssessDOIGroupTitles([]MatchRecord{first, second}, result)
	if err != nil || len(advisories) != 0 {
		t.Fatalf("missing title: %+v, %v", advisories, err)
	}
	if _, err = AssessDOIGroupTitles([]MatchRecord{first}, result); !errors.Is(err, ErrInvalidMatchInput) {
		t.Fatalf("missing member: %v", err)
	}
	second.Record.Identifiers[0].Value = "10.1000/other"
	if _, err = AssessDOIGroupTitles([]MatchRecord{first, second}, result); !errors.Is(err, ErrInvalidMatchInput) {
		t.Fatalf("mismatched DOI: %v", err)
	}
}

func TestDOITitleAdvisoriesDoNotOverrideDOIConflictProtection(t *testing.T) {
	a := fixtureRecord("a", 2024, "10.1000/shared", "12")
	b := fixtureRecord("b", 2024, "10.1000/shared", "13")
	b.Record.Title = "Different title"
	input := []MatchRecord{a, b}
	result, err := Match(input, MatchOptions{})
	if err != nil || len(result.Groups) != 2 || len(result.Candidates) != 1 ||
		!slices.Contains(result.Candidates[0].Conflicts, ConflictPMID) {
		t.Fatalf("conflict protection changed: %+v, %v", result, err)
	}
	advisories, err := AssessDOIGroupTitles(input, result)
	if err != nil || len(advisories) != 0 {
		t.Fatalf("separate DOI conflict groups: %+v, %v", advisories, err)
	}
}

func TestDOITitleAdvisoryUsesExistingTitleFold(t *testing.T) {
	first := fixtureRecord("a", 2024, "10.1000/a", "")
	second := fixtureRecord("b", 2024, "10.1000/a", "")
	first.Record.Title = "Café: an overview"
	second.Record.Title = "Cafe: an overview"
	input := []MatchRecord{first, second}
	result, err := Match(input, MatchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	advisories, err := AssessDOIGroupTitles(input, result)
	if err != nil || len(advisories) != 1 {
		t.Fatalf("accent difference must remain visible: %+v, %v", advisories, err)
	}
}

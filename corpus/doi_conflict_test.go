package corpus

import (
	"reflect"
	"slices"
	"testing"
)

func TestRegressionDOIConflictsStaySeparate(t *testing.T) {
	records := []MatchRecord{
		fixtureRecord("a", 2023, "10.1000/alpha", ""),
		fixtureRecord("bridge", 2024, "", ""),
		fixtureRecord("z", 2025, "10.1000/beta", ""),
	}
	want, err := Match(records, MatchOptions{})
	if err != nil || len(want.Groups) != 3 || len(want.Candidates) != 2 {
		t.Fatalf("bridge result: %+v, %v", want, err)
	}
	if want.Candidates[0].Left != "a" || want.Candidates[0].Right != "bridge" ||
		want.Candidates[1].Left != "bridge" || want.Candidates[1].Right != "z" {
		t.Fatalf("bridge edges: %+v", want.Candidates)
	}
	for _, order := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		input := []MatchRecord{records[order[0]], records[order[1]], records[order[2]]}
		got, err := Match(input, MatchOptions{})
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("permutation %v changed result: %+v, %v", order, got, err)
		}
	}
}

func TestSharedDOIWithConflictingPMIDs(t *testing.T) {
	records := []MatchRecord{
		fixtureRecord("a", 2024, "10.1000/shared", "12"),
		fixtureRecord("b", 2024, "https://doi.org/10.1000/SHARED", "13"),
		fixtureRecord("c", 2024, "DOI:10.1000/shared", ""),
		fixtureRecord("d", 2024, "10.1000/shared", "12"),
	}
	result, err := Match(records, MatchOptions{})
	if err != nil || len(result.Groups) != 4 || len(result.Candidates) != 6 {
		t.Fatalf("cohort with PMID conflict: %+v, %v", result, err)
	}
	ab := result.Candidates[0]
	if ab.Left != "a" || ab.Right != "b" ||
		!slices.Equal(ab.Conflicts, []string{ConflictPMID, ConflictDOICohortPMID}) ||
		!slices.Contains(ab.Evidence, Evidence{Rule: RuleDOI, Identifier: "10.1000/shared"}) {
		t.Fatalf("pair conflict evidence: %+v", ab)
	}
	ac := result.Candidates[1]
	if ac.Left != "a" || ac.Right != "c" || !slices.Equal(ac.Conflicts, []string{ConflictDOICohortPMID}) {
		t.Fatalf("cohort conflict evidence: %+v", ac)
	}
}

func TestConflictingDOIWithinRecordCannotBridgeCohorts(t *testing.T) {
	mixed := fixtureRecord("b", 2024, "10.1000/alpha", "")
	mixed.Record.Identifiers = append(mixed.Record.Identifiers, Identifier{Kind: IdentifierDOI, Value: "10.1000/beta"})
	result, err := Match([]MatchRecord{
		fixtureRecord("a", 2024, "10.1000/alpha", ""), mixed,
		fixtureRecord("c", 2024, "10.1000/beta", ""), fixtureRecord("d", 2024, "10.1000/alpha", ""),
	}, MatchOptions{})
	if err != nil || len(result.Groups) != 3 ||
		!slices.Equal(result.Groups[0].Members, []string{"a", "d"}) || len(result.Candidates) != 5 {
		t.Fatalf("ambiguous DOI record: %+v, %v", result, err)
	}
	for _, candidate := range result.Candidates {
		if !slices.Contains(candidate.Conflicts, ConflictDOI) {
			t.Fatalf("missing DOI conflict: %+v", candidate)
		}
	}
}

func TestSharedPMIDDoesNotOverrideDifferentDOIs(t *testing.T) {
	a := fixtureRecord("a", 2024, "10.1000/a", "17")
	b := fixtureRecord("b", 2024, "10.1000/b", "17")
	b.Record.Title = "A different title"
	result, err := Match([]MatchRecord{b, a}, MatchOptions{})
	if err != nil || len(result.Groups) != 2 || len(result.Candidates) != 1 {
		t.Fatalf("result: %+v, %v", result, err)
	}
	candidate := result.Candidates[0]
	if !slices.Equal(candidate.Evidence, []Evidence{{Rule: RulePMID, Identifier: "17"}}) ||
		!slices.Equal(candidate.Conflicts, []string{ConflictDOI}) {
		t.Fatalf("candidate: %+v", candidate)
	}
}

func TestNonASCIIDOICaseRemainsDistinct(t *testing.T) {
	upper := fixtureRecord("upper", 2024, "10.1000/ÉABC", "")
	lower := fixtureRecord("lower", 2024, "10.1000/éABC", "")
	result, err := Match([]MatchRecord{upper, lower}, MatchOptions{})
	if err != nil || len(result.Groups) != 2 || len(result.Candidates) != 1 ||
		!slices.Equal(result.Candidates[0].Conflicts, []string{ConflictDOI}) {
		t.Fatalf("non-ASCII DOI case affected grouping: %+v, %v", result, err)
	}
}

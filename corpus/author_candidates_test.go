package corpus

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func TestAuthorVariantCandidates(t *testing.T) {
	a := fixtureRecord("a", 2024, "10.1000/first", "")
	b := fixtureRecord("b", 2024, "10.1000/second", "")
	a.Record.Authors = []string{"Lee J"}
	b.Record.Authors = []string{"Lee, Jane"}
	got, err := MatchWithAuthorVariants([]MatchRecord{a, b}, MatchOptions{})
	if err != nil || len(got.Groups) != 2 || len(got.Candidates) != 1 {
		t.Fatalf("variant candidate: %+v %v", got, err)
	}
	if !slices.Contains(got.Candidates[0].Conflicts, ConflictDOI) ||
		got.Candidates[0].Evidence[len(got.Candidates[0].Evidence)-1].Rule != RuleAuthorVariant {
		t.Fatalf("missing provenance or identifier conflict: %+v", got.Candidates[0])
	}
}

func TestAuthorVariantConservativeCases(t *testing.T) {
	for _, tc := range []struct {
		left, right string
		want        bool
	}{
		{"Lee J", "Lee, Jane", true}, {"García M", "García, María", true},
		{"李 明", "李, 明华", true}, {"Lee, Jane", "Lee, John", false},
		{"Lee J", "Lee J", false}, {"Lee J", "Li, Jane", false},
		{"Lee JM", "Lee, Jane Marie", false}, {"Jane Lee", "Lee, Jane", false},
		{"-- J", "--, Jane", false}, {"'' J", "'', Jane", false},
	} {
		t.Run(tc.left+"/"+tc.right, func(t *testing.T) {
			a := fixtureRecord("a", 2024, "", "")
			b := fixtureRecord("b", 2024, "", "")
			a.Record.Authors, b.Record.Authors = []string{tc.left}, []string{tc.right}
			result, err := MatchWithAuthorVariants([]MatchRecord{b, a}, MatchOptions{})
			if err != nil || len(result.Groups) != 2 {
				t.Fatalf("result: %+v %v", result, err)
			}
			found := false
			for _, c := range result.Candidates {
				for _, e := range c.Evidence {
					if e.Rule == RuleAuthorVariant {
						found = true
					}
				}
			}
			if found != tc.want {
				t.Fatalf("variant evidence=%v want %v: %+v", found, tc.want, result)
			}
		})
	}
}

func TestAuthorVariantPreservesBaselineAtLimit(t *testing.T) {
	a := fixtureRecord("a", 2024, "", "")
	b := fixtureRecord("b", 2024, "", "")
	a.Record.Authors, b.Record.Authors = []string{"Lee J"}, []string{"Lee, Jane"}
	c := fixtureRecord("c", 2024, "", "")
	d := fixtureRecord("d", 2024, "", "")
	c.Record.Title, d.Record.Title = "Different title", "Different title"
	input := []MatchRecord{a, b, c, d}
	baseline, err := Match(input, MatchOptions{MaxCandidates: 1})
	if err != nil || baseline.CandidatesTruncated || len(baseline.Candidates) != 1 {
		t.Fatalf("baseline: %+v %v", baseline, err)
	}
	result, err := MatchWithAuthorVariants(input, MatchOptions{MaxCandidates: 1})
	if err != nil || !result.CandidatesTruncated || !reflect.DeepEqual(result.Candidates, baseline.Candidates) || !reflect.DeepEqual(result.Groups, baseline.Groups) {
		t.Fatalf("result: %+v %v", result, err)
	}
	slices.Reverse(input)
	reversed, err := MatchWithAuthorVariants(input, MatchOptions{MaxCandidates: 1})
	if err != nil || !reflect.DeepEqual(result, reversed) {
		t.Fatalf("order changed: %+v %v", reversed, err)
	}
}

func TestAuthorVariantsBoundWorkAndSupportTitleAdvisories(t *testing.T) {
	var input []MatchRecord
	for i := 0; i < 500; i++ {
		r := fixtureRecord(fmt.Sprintf("%04d", i), 2024, "", "")
		r.Record.Authors = []string{"Lee J"}
		input = append(input, r)
	}
	result, err := MatchWithAuthorVariants(input, MatchOptions{MaxCandidates: 1})
	if err != nil || !result.CandidatesTruncated || len(result.Candidates) != 1 {
		t.Fatalf("baseline limit: %+v %v", result, err)
	}
	a := fixtureRecord("a", 2024, "10.1000/shared", "")
	b := fixtureRecord("b", 2024, "10.1000/shared", "")
	b.Record.Title = "Different title"
	result, err = MatchWithAuthorVariants([]MatchRecord{a, b}, MatchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	advisories, err := AssessDOIGroupTitles([]MatchRecord{a, b}, result)
	if err != nil || len(advisories) != 1 {
		t.Fatalf("advisory: %+v %v", advisories, err)
	}
}

func TestAuthorVariantsReportComparisonBudget(t *testing.T) {
	var input []MatchRecord
	for i := 0; i < 317; i++ {
		short := fixtureRecord(fmt.Sprintf("a%04d", i), 2024, "10.1000/shared", "")
		short.Record.Authors = []string{"Lee J"}
		full := fixtureRecord(fmt.Sprintf("b%04d", i), 2024, "", "")
		full.Record.Authors = []string{fmt.Sprintf("Lee J%c%c", 'a'+rune(i/26), 'a'+rune(i%26))}
		input = append(input, short, full)
	}
	baseline, err := Match(input, MatchOptions{MaxCandidates: 200000})
	if err != nil || len(baseline.Candidates) != 0 || baseline.CandidatesTruncated {
		t.Fatalf("baseline: %+v %v", baseline, err)
	}
	result, err := MatchWithAuthorVariants(input, MatchOptions{MaxCandidates: 200000})
	if err != nil || !result.CandidatesTruncated || len(result.Candidates) != authorVariantMaxComparisons {
		t.Fatalf("comparison limit: %+v %v", result, err)
	}
}

func TestAuthorVariantUnrelatedFullNamesDoNotExhaustBudget(t *testing.T) {
	var input []MatchRecord
	for i := 0; i < 450; i++ {
		r := fixtureRecord(fmt.Sprintf("a%04d", i), 2024, "", "")
		r.Record.Authors = []string{fmt.Sprintf("Lee J%c%c", 'a'+rune(i/26), 'a'+rune(i%26))}
		input = append(input, r)
	}
	a := fixtureRecord("z1", 2024, "", "")
	b := fixtureRecord("z2", 2024, "", "")
	a.Record.Title, b.Record.Title = "Other publication", "Other publication"
	a.Record.Authors, b.Record.Authors = []string{"Doe J"}, []string{"Doe, Jane"}
	input = append(input, a, b)
	result, err := MatchWithAuthorVariants(input, MatchOptions{})
	if err != nil || result.CandidatesTruncated || len(result.Candidates) != 1 ||
		result.Candidates[0].Left != "z1" || result.Candidates[0].Right != "z2" {
		t.Fatalf("late valid candidate: %+v %v", result, err)
	}
}

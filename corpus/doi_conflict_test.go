package corpus

import (
	"slices"
	"testing"
)

func TestRegressionDOIConflictsStaySeparate(t *testing.T) {
	parseRecords := func(t *testing.T, ris string) []DedupRecord {
		t.Helper()
		parsed, err := Parse("synthetic.ris", []byte(ris))
		if err != nil {
			t.Fatalf("parse synthetic RIS: %v", err)
		}
		if len(parsed.Records) == 0 {
			t.Fatal("synthetic RIS produced no records")
		}
		records := make([]DedupRecord, len(parsed.Records))
		for i, record := range parsed.Records {
			records[i] = DedupRecord{Record: record, SourceSHA256: "synthetic"}
		}
		return records
	}

	assertIndexes := func(t *testing.T, clusters []Cluster, want ...[]int) {
		t.Helper()
		if len(clusters) != len(want) {
			t.Fatalf("got %d clusters (%+v), want %d with indexes %v", len(clusters), clusters, len(want), want)
		}
		for i := range want {
			if !slices.Equal(clusters[i].Indexes, want[i]) {
				t.Errorf("cluster %d indexes = %v, want %v; all clusters: %+v", i, clusters[i].Indexes, want[i], clusters)
			}
		}
	}

	t.Run("different known DOIs with matching bibliographic fields", func(t *testing.T) {
		records := parseRecords(t, "TY  - JOUR\nAU  - Rossi, M.\nTI  - Shared study title.\nPY  - 2024\nDO  - 10.1000/alpha\nER  - \n"+
			"TY  - JOUR\nAU  - Rossi, N.\nTI  - Shared study title\nPY  - 2024\nDO  - 10.1000/beta\nER  - \n")
		clusters := Dedup(records)
		assertIndexes(t, clusters, []int{0}, []int{1})
	})

	t.Run("different known DOIs cannot merge through a DOI-less bridge", func(t *testing.T) {
		records := parseRecords(t, "TY  - JOUR\nAU  - Rossi, M.\nTI  - Bridge study title.\nPY  - 2023\nDO  - 10.1000/alpha\nER  - \n"+
			"TY  - JOUR\nAU  - Rossi, N.\nTI  - Bridge study title\nPY  - 2024\nER  - \n"+
			"TY  - JOUR\nAU  - Rossi, P.\nTI  - Bridge study title\nPY  - 2025\nDO  - 10.1000/beta\nER  - \n")
		if len(records) != 3 || records[0].Record.DOINormalized == nil || records[1].Record.DOINormalized != nil || records[2].Record.DOINormalized == nil {
			t.Fatal("expected two identified publications and an unidentified middle record")
		}
		// The outer years are two apart. Only the middle record can link them,
		// so it must remain separate from both identified publications.
		for _, order := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
			permuted := []DedupRecord{records[order[0]], records[order[1]], records[order[2]]}
			assertIndexes(t, Dedup(permuted), []int{0}, []int{1}, []int{2})
		}
	})

	t.Run("conflict preserves exact DOI matches and unrelated fuzzy matches", func(t *testing.T) {
		records := parseRecords(t, "TY  - JOUR\nAU  - Rossi, M.\nTI  - Shared title\nPY  - 2024\nDO  - 10.1000/alpha\nER  - \n"+
			"TY  - JOUR\nAU  - Rossi, N.\nTI  - Shared title\nPY  - 2024\nDO  - 10.1000/beta\nER  - \n"+
			"TY  - JOUR\nTI  - Alternate title\nDO  - 10.1000/ALPHA\nER  - \n"+
			"TY  - JOUR\nAU  - Chen, J.\nTI  - Other publication\nPY  - 2020\nDO  - 10.1000/other\nER  - \n"+
			"TY  - JOUR\nAU  - Chen, J.\nTI  - Other publication\nPY  - 2020\nER  - \n")
		assertIndexes(t, Dedup(records), []int{0, 2}, []int{1}, []int{3, 4})
	})

	t.Run("identical normalized DOI still deduplicates", func(t *testing.T) {
		records := parseRecords(t, "TY  - JOUR\nAU  - Rossi, M.\nTI  - First title\nPY  - 2024\nDO  - 10.1000/Shared\nER  - \n"+
			"TY  - JOUR\nAU  - Other, N.\nTI  - Unrelated title\nPY  - 2021\nDO  - 10.1000/shared\nER  - \n")
		clusters := Dedup(records)
		assertIndexes(t, clusters, []int{0, 1})
		if clusters[0].Rule != RuleDOI {
			t.Fatalf("identical normalized DOI cluster rule = %q, want %q", clusters[0].Rule, RuleDOI)
		}
	})

	t.Run("matching records without DOI still use fuzzy rule", func(t *testing.T) {
		records := parseRecords(t, "TY  - JOUR\nAU  - Rossi, M.\nTI  - No DOI study title.\nPY  - 2024\nER  - \n"+
			"TY  - JOUR\nAU  - Rossi, N.\nTI  - No DOI study title\nPY  - 2025\nER  - \n")
		clusters := Dedup(records)
		assertIndexes(t, clusters, []int{0, 1})
		if clusters[0].Rule != RuleFuzzy {
			t.Fatalf("no-DOI matching cluster rule = %q, want %q", clusters[0].Rule, RuleFuzzy)
		}
	})
}

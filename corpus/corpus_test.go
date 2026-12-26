package corpus

import (
	"errors"
	"reflect"
	"testing"
)

func TestParseRISFixtureDiagnosticsAndFields(t *testing.T) {
	content := "Exported from IEEE Xplore\n" +
		"TY  - CONF\nAU  - García,\n      Ana María\nTI  - Deep Learning Weed Detection\nPY  - 2024\n" +
		"DO  - 10.1000/M5C-1\nX1  - retained tag\nER  - \n" +
		"TY  - JOUR\nA1  - Okafor, N.\nT1  - Field notes\nPY  - in press\nN2  - Notes\nER  - \n"
	parsed, err := Parse("ieee.ris", []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Records) != 2 {
		t.Fatalf("records: %+v", parsed.Records)
	}
	wantDiagnostics := []Diagnostic{
		{Line: 1, Code: DiagBadTag, Message: "unrecognised import line"},
		{Line: 13, Position: 2, Code: DiagBadYear, Message: "unusable publication year"},
	}
	if !reflect.DeepEqual(parsed.Diagnostics, wantDiagnostics) {
		t.Fatalf("diagnostics: %+v", parsed.Diagnostics)
	}
	first, second := parsed.Records[0], parsed.Records[1]
	if first.Position != 1 || first.StartLine != 2 || first.EndLine != 9 || first.Year == nil || *first.Year != 2024 ||
		first.Title != "Deep Learning Weed Detection" || !reflect.DeepEqual(first.Authors, []string{"García, Ana María"}) ||
		!reflect.DeepEqual(first.PublicationTypes, []string{"CONF"}) {
		t.Fatalf("first record: %+v", first)
	}
	if got := first.Fields[1]; got != (Field{Tag: "AU", Value: "García, Ana María", StartLine: 3, EndLine: 4}) {
		t.Fatalf("author provenance: %+v", got)
	}
	if got := first.Fields[5]; got.Tag != "X1" || got.Value != "retained tag" {
		t.Fatalf("unknown tag: %+v", got)
	}
	if got := first.Identifiers; len(got) != 1 || got[0] != (Identifier{IdentifierDOI, "10.1000/M5C-1", 7}) {
		t.Fatalf("DOI provenance: %+v", got)
	}
	if second.Year != nil || second.Title != "Field notes" || second.Abstract != "Notes" ||
		!reflect.DeepEqual(second.Authors, []string{"Okafor, N."}) {
		t.Fatalf("second record: %+v", second)
	}
}

func TestParseNBIBWrappedFieldsAndTypedIdentifiers(t *testing.T) {
	content := "PMID- 40000001\nDP  - 2024 Mar 15\nTI  - Deep learning weed detection from UAV imagery in maize:\n" +
		"      a comparison of convolutional architectures.\nFAU - Rossi, Marco\n      Antonio\nAU  - Rossi MA\n" +
		"AID - S0895-4356(24)00001 [pii]\nAID - https://doi.org/10.1000/M5C-1 [doi]\n" +
		"LID - 10.1000/m5c-1 [DOI]\nAID - 10.1000/untyped\nPT  - Journal Article\nPT  - Review\n\n" +
		"PMID- 40000002\nTI  - PII only\nAID - 10.1000/m5c-1 [pii]\n"
	parsed, err := Parse("pubmed-set.nbib", []byte(content))
	if err != nil || len(parsed.Records) != 2 || len(parsed.Diagnostics) != 0 {
		t.Fatalf("parsed: %+v, error: %v", parsed, err)
	}
	record := parsed.Records[0]
	if record.Title != "Deep learning weed detection from UAV imagery in maize: a comparison of convolutional architectures." ||
		record.Year == nil || *record.Year != 2024 || !reflect.DeepEqual(record.Authors, []string{"Rossi, Marco Antonio"}) ||
		!reflect.DeepEqual(record.PublicationTypes, []string{"Journal Article", "Review"}) {
		t.Fatalf("NBIB metadata: %+v", record)
	}
	want := []Identifier{
		{IdentifierPMID, "40000001", 1}, {IdentifierPII, "S0895-4356(24)00001", 8},
		{IdentifierDOI, "https://doi.org/10.1000/M5C-1", 9}, {IdentifierDOI, "10.1000/m5c-1", 10},
	}
	if !reflect.DeepEqual(record.Identifiers, want) || NormalizeDOI(record.Identifiers[2].Value) != "10.1000/m5c-1" {
		t.Fatalf("typed identifiers: %+v", record.Identifiers)
	}
	pii := parsed.Records[1].Identifiers
	if len(pii) != 2 || pii[1].Kind != IdentifierPII {
		t.Fatalf("PII-only record: %+v", pii)
	}
	result, err := Match([]MatchRecord{{"first", record}, {"second", parsed.Records[1]}}, MatchOptions{})
	if err != nil || len(result.Groups) != 2 || len(result.Candidates) != 0 {
		t.Fatalf("PII affected match: %+v, %v", result, err)
	}
}

func TestParseFormatAndSourceIdentity(t *testing.T) {
	ris := []byte("TY  - CONF\r\nTI  - Title\rER  - \n")
	bom := append([]byte{0xef, 0xbb, 0xbf}, ris...)
	a, err := Parse("C:\\imports\\export.RIS", bom)
	if err != nil || a.Format != FormatRIS || len(a.Records) != 1 || a.Records[0].EndLine != 3 {
		t.Fatalf("BOM parse: %+v %v", a, err)
	}
	b, err := Parse("export", ris)
	if err != nil || !reflect.DeepEqual(a.Records, b.Records) {
		t.Fatalf("RIS sniff or line endings: %+v %v", b, err)
	}
	key, err := SourceRecordKey(a.SourceDigest, 1)
	if err != nil {
		t.Fatal(err)
	}
	repeat, err := Parse("renamed.ris", bom)
	if err != nil {
		t.Fatal(err)
	}
	repeatedKey, _ := SourceRecordKey(repeat.SourceDigest, 1)
	changedBytes, _ := SourceRecordKey(b.SourceDigest, 1)
	changedPosition, _ := SourceRecordKey(a.SourceDigest, 2)
	if repeatedKey != key || changedBytes == key || changedPosition == key {
		t.Fatalf("source key did not bind exact bytes and position: %q %q %q %q", key, repeatedKey, changedBytes, changedPosition)
	}
	for _, invalid := range []string{"", "garbage", "sha256:ff"} {
		if _, err := SourceRecordKey(invalid, 1); !errors.Is(err, ErrSourceIdentity) {
			t.Fatalf("source digest %q: %v", invalid, err)
		}
	}
	if _, err := SourceRecordKey(a.SourceDigest, 0); !errors.Is(err, ErrSourceIdentity) {
		t.Fatalf("invalid source position: %v", err)
	}
	if _, err := Parse("wrong.nbib", bom); !errors.Is(err, ErrFormatMismatch) {
		t.Fatalf("contradiction: %v", err)
	}
	if _, err := Parse("bad.ris", []byte{0xff, 0x41}); !errors.Is(err, ErrInvalidUTF8) {
		t.Fatalf("invalid UTF-8: %v", err)
	}
	if _, err := Parse("export", []byte("Neither format")); !errors.Is(err, ErrInvalidFormat) {
		t.Fatalf("unknown format: %v", err)
	}
	nbib, err := Parse("export", []byte("Provider preamble\nPMID - 1\nTI  - Title\n"))
	if err != nil || nbib.Format != FormatNBIB {
		t.Fatalf("NBIB sniff: %+v %v", nbib, err)
	}
}

func TestParseKeepsLongerAuthorListWhenAlternativesAreIncomplete(t *testing.T) {
	parsed, err := Parse("x.nbib", []byte("PMID- 1\nTI  - Title\nFAU - Rossi, Marco\nAU  - Rossi M\nAU  - Lai J\n"))
	if err != nil || len(parsed.Records) != 1 {
		t.Fatalf("parse: %+v, %v", parsed, err)
	}
	if !reflect.DeepEqual(parsed.Records[0].Authors, []string{"Rossi M", "Lai J"}) || len(parsed.Records[0].Fields) != 5 {
		t.Fatalf("author evidence: %+v", parsed.Records[0])
	}
	if len(parsed.Diagnostics) != 1 || parsed.Diagnostics[0].Code != DiagAuthorListMismatch {
		t.Fatalf("diagnostics: %+v", parsed.Diagnostics)
	}
}

func TestParseDiagnosesMalformedRecordsWithoutFoldingGarbage(t *testing.T) {
	content := "ER  - \nTY  - CONF\nAU  - Solo, A.\nnot a continuation\n" +
		"      orphaned continuation\nTY  - JOUR\nTI  - Retained title\nDO  - broken\n" +
		"DO  - 10.1000/a\nDO  - 10.1000/b\nER  - \n"
	parsed, err := Parse("x.ris", []byte(content))
	if err != nil || len(parsed.Records) != 2 {
		t.Fatalf("parsed: %+v, %v", parsed, err)
	}
	if first := parsed.Records[0]; first.Title != "" || len(first.Authors) != 1 || first.Authors[0] != "Solo, A." || first.EndLine != 5 {
		t.Fatalf("malformed lines changed the first record: %+v", first)
	}
	if parsed.Records[1].Title != "Retained title" || len(parsed.Records[1].Identifiers) != 3 {
		t.Fatalf("second record: %+v", parsed.Records[1])
	}
	var codes []string
	for _, diagnostic := range parsed.Diagnostics {
		codes = append(codes, diagnostic.Code)
	}
	want := []string{DiagUnexpectedEnd, DiagNoTitle, DiagBadTag, DiagBadTag, DiagMissingEnd, DiagInvalidIdentifier, DiagIdentifierConflict}
	if !reflect.DeepEqual(codes, want) {
		t.Fatalf("diagnostics: %+v", parsed.Diagnostics)
	}
}

func TestParseRISRecoversUnindentedAbstracts(t *testing.T) {
	content := "TY  - JOUR\r\nTI  - Field evaluation\r\nAB  - We evaluated five models.\r\n" +
		"Case: Performance was measured across three farms.\r\n    The farms were held out.\r\n" +
		"CT is useful for a separate measurement.\r\nPY  - 2025\r\nER  -\r\n" +
		"TY  - JOUR\r\nTI  - Another study\r\nN2  - First sentence.\r\nAIM: Second sentence.\r\nER  -\r\n"
	parsed, err := Parse("sample.ris", []byte(content))
	if err != nil || len(parsed.Records) != 2 {
		t.Fatalf("parse: %+v, %v", parsed, err)
	}
	first, second := parsed.Records[0], parsed.Records[1]
	want := "We evaluated five models. Case: Performance was measured across three farms. The farms were held out. CT is useful for a separate measurement."
	if first.Abstract != want || first.Fields[2] != (Field{Tag: "AB", Value: want, StartLine: 3, EndLine: 6}) ||
		first.Year == nil || *first.Year != 2025 || first.EndLine != 8 {
		t.Fatalf("first record or abstract provenance: %+v", first)
	}
	if second.Abstract != "First sentence. AIM: Second sentence." || second.Fields[2].StartLine != 11 || second.Fields[2].EndLine != 12 {
		t.Fatalf("second record or abstract provenance: %+v", second)
	}
	if len(parsed.Diagnostics) != 2 || parsed.Diagnostics[0].Code != DiagRISAbstractContinuation ||
		parsed.Diagnostics[0].Position != 1 || parsed.Diagnostics[0].Line != 4 ||
		parsed.Diagnostics[1].Code != DiagRISAbstractContinuation ||
		parsed.Diagnostics[1].Position != 2 || parsed.Diagnostics[1].Line != 12 {
		t.Fatalf("recovery diagnostics: %+v", parsed.Diagnostics)
	}
}

func TestParseRISAbstractRecoveryStopsAtMalformedFieldsAndBoundaries(t *testing.T) {
	for _, malformed := range []string{
		"PY  2025", "PY 2025", "DO: 10.1000/invalid", "DOI  - 10.1000/invalid",
		"DOI: 10.1000/invalid", "do - 10.1000/invalid", "do-10.1000/invalid", "DO 10.1000/invalid",
		"\tau: Lee, Ada", "AU Lee, Ada", "  VL = 17", "  JO  Sample Journal",
		"  TY  - JOUR", "ER", "TY JOUR", "",
	} {
		t.Run(malformed, func(t *testing.T) {
			content := "TY  - JOUR\nTI  - First\nAB  - Kept abstract.\n" + malformed +
				"\nOrphaned text.\nER  -\nTY  - JOUR\nTI  - Second\nAB  - Another abstract.\nER  -\n"
			parsed, err := Parse("sample.ris", []byte(content))
			if err != nil || len(parsed.Records) != 2 {
				t.Fatalf("parse: %+v, %v", parsed, err)
			}
			if parsed.Records[0].Abstract != "Kept abstract." || parsed.Records[0].Fields[2].EndLine != 3 ||
				parsed.Records[1].StartLine != 7 || parsed.Records[1].Abstract != "Another abstract." {
				t.Fatalf("abstract absorbed a malformed field or crossed a boundary: %+v", parsed.Records)
			}
			wantCount := 2
			if malformed == "" {
				wantCount = 1
			}
			if len(parsed.Diagnostics) != wantCount {
				t.Fatalf("expected %d bad-tag diagnostics: %+v", wantCount, parsed.Diagnostics)
			}
			for index, diagnostic := range parsed.Diagnostics {
				if diagnostic.Code != DiagBadTag || diagnostic.Position != 1 || diagnostic.Line != 6-wantCount+index {
					t.Fatalf("unexpected diagnostic: %+v", diagnostic)
				}
			}
		})
	}
}

func TestParseRISPreservesIndentedScientificProse(t *testing.T) {
	const text = "Baseline. CT: Images were reviewed. HR: 1.8 (95% CI 1.1–2.9). " +
		"CT-guided sampling was used. CT  scans were repeated. MRI-based measurements agreed."
	const content = "TY  - JOUR\nTI  - Findings\nAB  - Baseline.\n" +
		"  CT: Images were reviewed.\n\tHR: 1.8 (95% CI 1.1–2.9).\n" +
		"  CT-guided sampling was used.\n  CT  scans were repeated.\n  MRI-based measurements agreed.\nER  -\n"
	parsed, err := Parse("prose.ris", []byte(content))
	if err != nil || len(parsed.Records) != 1 || len(parsed.Diagnostics) != 0 {
		t.Fatalf("indented prose produced an unexpected record or diagnostic: %+v, %v", parsed, err)
	}
	got := parsed.Records[0]
	if got.Abstract != text || got.Fields[2] != (Field{Tag: "AB", Value: text, StartLine: 3, EndLine: 8}) {
		t.Fatalf("indented prose or its provenance changed: %+v", got)
	}
}

func TestParseRISAbstractRecoveryWithMixedLineEndings(t *testing.T) {
	const content = "TY  - JOUR\rTI  - First\r\nAB  - Baseline.\nFirst continuation.\r" +
		"\tSecond continuation.\r\nER  -\nTY  - JOUR\rTI  - Second\nN2  - Next.\r\n" +
		"Unindented conclusion.\rER  -"
	parsed, err := Parse("mixed.ris", []byte(content))
	if err != nil || len(parsed.Records) != 2 || len(parsed.Diagnostics) != 2 {
		t.Fatalf("unexpected mixed-ending parse: %+v, %v", parsed, err)
	}
	want := []Field{
		{Tag: "AB", Value: "Baseline. First continuation. Second continuation.", StartLine: 3, EndLine: 5},
		{Tag: "N2", Value: "Next. Unindented conclusion.", StartLine: 9, EndLine: 10},
	}
	starts, ends := []int{1, 7}, []int{6, 11}
	for index, record := range parsed.Records {
		if record.Position != index+1 || record.StartLine != starts[index] || record.EndLine != ends[index] ||
			record.Abstract != want[index].Value || record.Fields[2] != want[index] {
			t.Fatalf("position or abstract changed: %+v", record)
		}
		diagnostic := parsed.Diagnostics[index]
		if diagnostic.Code != DiagRISAbstractContinuation || diagnostic.Position != record.Position ||
			diagnostic.Line != want[index].StartLine+1 {
			t.Fatalf("recovery diagnostic has the wrong position: %+v", diagnostic)
		}
	}
}

func TestNormalizeDOI(t *testing.T) {
	for _, test := range []struct{ raw, want string }{
		{" 10.1000/M5C-1 ", "10.1000/m5c-1"},
		{"DOI: 10.1000/Part.2", "10.1000/part.2"},
		{"https://doi.org/10.1000/A%28b%29?ref=provider#anchor", "10.1000/a(b)"},
		{"HTTP://DX.DOI.ORG/10.1000.5/A%2Fb", "10.1000.5/a/b"},
		{"10.1000/abc[1].", "10.1000/abc[1]."},
		{"https://doi.org/10.1000/%C3%89ABC", "10.1000/Éabc"},
		{"10.1000/éABC", "10.1000/éabc"},
		{"10.1000/", ""},
		{"10.1000/A B", ""},
		{"10.1000/A\u202eB", ""},
		{"https://doi.org/10.1000/%FF", ""},
		{"https://doi.org.example/10.1000/a", ""},
		{"https://doİ.org/10.1000/a", ""},
		{"https://other@doi.org/10.1000/a", ""},
		{"S0895-4356(24)00001", ""},
	} {
		if got := NormalizeDOI(test.raw); got != test.want {
			t.Errorf("NormalizeDOI(%q) = %q, want %q", test.raw, got, test.want)
		}
	}
}

func FuzzParse(f *testing.F) {
	f.Add([]byte("TY  - JOUR\nTI  - Sample\nER  - \n"))
	f.Add([]byte("TY  - JOUR\nTI  - Sample\nAB  - First.\nCase: Second.\nPY  2025\nER  -\n"))
	f.Add([]byte("PMID- 1\nFAU - Rossi,\n      Marco\nAID - x [pii]\n"))
	f.Add([]byte{0xff})
	f.Fuzz(func(t *testing.T, input []byte) {
		for _, name := range []string{"export.ris", "export.nbib"} {
			parsed, err := Parse(name, input)
			if err != nil {
				continue
			}
			for index, record := range parsed.Records {
				if record.Position != index+1 || record.StartLine < 1 || record.EndLine < record.StartLine {
					t.Fatalf("invalid record location: %+v", record)
				}
				for _, field := range record.Fields {
					if field.StartLine < record.StartLine || field.EndLine > record.EndLine || field.EndLine < field.StartLine {
						t.Fatalf("invalid field location: %+v in %+v", field, record)
					}
				}
			}
		}
	})
}

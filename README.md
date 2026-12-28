# Scholar Corpus

Scholar Corpus is an offline Go 1.27.5 library for importing RIS and NBIB exports and identifying duplicate bibliographic records. It uses only the standard library.

```sh
go get github.com/nexus-scholar/scholar-corpus/corpus@v0.2.0
```

## Import and match

```go
import "github.com/nexus-scholar/scholar-corpus/corpus"

func matchExport(name string, content []byte) (corpus.Parsed, corpus.MatchResult, error) {
    parsed, err := corpus.Parse(name, content)
    if err != nil {
        return parsed, corpus.MatchResult{}, err
    }

    records := make([]corpus.MatchRecord, 0, len(parsed.Records))
    for _, record := range parsed.Records {
        key, err := corpus.SourceRecordKey(parsed.SourceDigest, record.Position)
        if err != nil {
            return parsed, corpus.MatchResult{}, err
        }
        records = append(records, corpus.MatchRecord{Ref: key, Record: record})
    }
    result, err := corpus.Match(records, corpus.MatchOptions{})
    return parsed, result, err
}
```

For multiple imports, make each occurrence reference unique. Two imports of the same file have identical source keys for corresponding positions. Include a stable import identifier in the occurrence references if both imports are part of one match. Keep the exact source bytes if you need to replay parsing or reconstruct original formatting. The parser records their SHA-256 digest and returns 1-based record positions, inclusive source line ranges, ordered fields with unfolded values, and line-specific diagnostics.

## Parsing

- Supported inputs are UTF-8 RIS and PubMed NBIB, including BOM, LF, CRLF, and CR line endings. A recognized extension supplies the expected format. The first recognizable record start supplies the format when the extension is absent or unknown. A contradiction fails the import.
- RIS records begin with `TY` and end with `ER`. A new `TY` or end of input recovers a record missing `ER` and reports a diagnostic. NBIB records begin with `PMID` and end at a blank line, the next `PMID`, or end of input. Indented lines immediately following a field continue that field. Unknown tags are preserved. A recognized file can yield zero records, so check both the record count and diagnostics before proceeding.
- RIS `AB` and `N2` also recover adjacent unindented abstract prose. Each recovered field reports `IMPORT_RIS_ABSTRACT_CONTINUATION` at its first unindented line. A blank line, a new tag, or recognizable malformed metadata ends the continuation. Indentation helps distinguish prose such as `CT:` and `HR:` from metadata. Ambiguous unindented tag-like lines are diagnosed. The field retains the unfolded text and inclusive line span.
- Publication types retain their source vocabulary. RIS author lists prefer `AU` to `A1` and NBIB lists prefer `FAU` to `AU` when both have the same length. For unequal nonempty lists, the longer list is selected and a diagnostic records the discrepancy. Both lists remain in the ordered fields.
- RIS DOI evidence comes from `DO`. NBIB DOI and PII values come from explicitly marked `AID` or `LID` fields. Untyped values remain in the ordered fields. Normalization accepts bare DOIs, a `doi:` prefix, and HTTP(S) links on `doi.org` or `dx.doi.org`. It checks the spelling and folds ASCII case without changing non-ASCII characters or looking up registration. Identifier values in the parsed records retain their original case and wrapper.

## Matching and reproducibility

- Automatic groups require a shared, syntactically valid normalized DOI. A record with multiple distinct valid DOIs stays separate. For records claiming exactly one valid DOI, distinct valid PMIDs block automatic grouping for that DOI cohort. Records with multiple DOIs remain available as candidates without combining the cohorts.
- Candidate evidence includes equal validated PMIDs, a shared DOI blocked by conflicting evidence, or equal normalized titles and first-author comparison values with publication years at most one apart. For comma-form author names the comparison uses the part before the comma. For other names it uses the complete first-author string. Candidate edges do not merge records or transmit membership. DOI matches identify bibliographic records and do not establish that two different publications report the same underlying study.
- Every input occurrence appears in one group. Given the same references and options, output is independent of input order. Groups are ordered by their smallest occurrence reference, which is also the representative. The first nonblank abstract in reference order is returned with its own source reference. Candidate evidence lists shared identifiers and applicable conflicts for each retained pair.
- The default limit is 10,000 candidates. A positive `MatchOptions.MaxCandidates` overrides it. Candidate selection uses a deterministic traversal of groups, occurrence references, and comparison keys. The returned pairs are sorted by reference. `CandidatesTruncated` means additional distinct pairs were found beyond the limit. Automatic groups and the evidence for returned pairs are complete regardless of this flag. Save the library version or commit, source inputs, references, options, and result profile to replay a run.

`MatchWithAuthorVariants` is an opt-in profile that retains the candidates returned by `Match` before adding potential abbreviation matches. It requires the same folded title, publication years within one, the same surname and first initial, and one single-letter given name paired with one full given name. It recognizes `surname initial` and `surname, given` forms. The original records remain the source for complete names and identifiers. An initial is ambiguous and the evidence requires review. Different or missing names, publication versions, and identifier conflicts still require researcher judgment. The returned profile is `corpus-match-author-variants-v1`. The additional pass stops after 100,000 pair comparisons or the candidate limit and sets `CandidatesTruncated` if it cannot complete. The limit also propagates truncation from the baseline pass. Results are sorted by occurrence reference.

`AssessDOIGroupTitles(records, result)` returns review advisories when a DOI group contains at least two different nonempty titles after case, whitespace, and trailing-punctuation folding. It returns each relevant occurrence reference, original title, and comparison title. Supply the same records and result used in `Match`, and retain the library version and `DOITitleAdvisoryVersion` for replay. Missing titles do not trigger an advisory. Internal punctuation, accents, Unicode composition, translations, and subtitles remain significant. Such differences may describe the same work or distinct publications, including abstracts sharing a proceedings DOI. Review the source records before deciding. The advisory does not change grouping, representatives, candidates, or the candidate limit.

Corpus produces match evidence and groups. Workspace persistence, researcher approval, and protocol-bound acceptance belong to the consuming application.

## Provenance

The original package and tests were extracted from `internal/corpus/` in [Nexus Scholar](https://github.com/nexus-scholar/nexus-scholar-app) at local commit `a1c608a`. The root commit of this repository preserves that extraction and its license. Nexus Scholar now uses this library for RIS and NBIB imports.

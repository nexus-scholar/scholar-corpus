# RIS abstract compatibility assessment

The v0.1.1 parser candidate restored all 189 abstracts that were shorter under Scholar Corpus v0.1.0 in this sample. After whitespace folding, all 1,611 parsed abstracts agreed with the Nexus parser. The two Scholar Corpus builds returned the same memberships, representatives, rules, and candidate evidence.

## Inputs and method

The comparison used the Nexus code at `7fde156`, the published Scholar Corpus `v0.1.0` module, and the v0.1.1 parser candidate. Each source was downloaded at its pinned commit and verified against its Git blob ID. The comparison ran on copies in a scratch Go module and used no research database. Records were paired by source and 1-based export position. Source digests, record counts, and the ordered non-abstract fields were verified between the two Scholar Corpus builds.

| Export | Records | Git blob | Shorter abstracts versus Nexus, v0.1.0 → candidate | `IMPORT_BAD_TAG`, v0.1.0 → candidate | Recovered abstract fields |
| --- | ---: | --- | ---: | ---: | ---: |
| [Restoration PubMed NBIB](https://github.com/mjwestgate/revtools/blob/d9bf7fecd4f210d11eb54e97f42c2bce545fd2da/examples/restoration_pubmed.nbib) | 104 | `68f201f5624c2ac7100e2b2c62aacb6dd7d0276c` | 0 → 0 | 0 → 0 | 0 |
| [Restoration Scopus RIS](https://github.com/mjwestgate/revtools/blob/d9bf7fecd4f210d11eb54e97f42c2bce545fd2da/examples/restoration_scopus.ris) | 286 | `5db51ed80fa26656d0956d99bee0fc77314e613a` | 1 → 0 | 1 → 0 | 1 |
| [ASySD Web of Science RIS](https://github.com/camaradesuk/ASySD/blob/7b240f14284e74d4d726e3a9a7e3c4e2bfd8a7f3/tests/testthat/wos_test.ris) | 50 | `20c6e386b6382209a2d2a7b87a63d69bcc3eef00` | 0 → 0 | 100 → 100 | 0 |
| [ASySD Zotero RIS](https://github.com/camaradesuk/ASySD/blob/7b240f14284e74d4d726e3a9a7e3c4e2bfd8a7f3/tests/testthat/zotero_export.ris) | 1,000 | `761a8e9a8decea963e2c0be1662bf3059ec9f235` | 188 → 0 | 703 → 0 | 188 |
| [synthesisr Scopus RIS](https://github.com/mjwestgate/synthesisr/blob/afb615890911ca96507f4d9c8c95f00448f7bfc0/inst/extdata/scopus.ris) | 92 | `034cbc4de40089d16ddeb19775fe0e08252ec41f` | 0 → 0 | 0 → 0 | 0 |
| [ASySD Scopus RIS](https://github.com/camaradesuk/ASySD/blob/7b240f14284e74d4d726e3a9a7e3c4e2bfd8a7f3/tests/testthat/scopus.ris) | 10 | `c5d6d521b9a2d8568ed8793c6c62cff223f8eef1` | 0 → 0 | 0 → 0 | 0 |
| [ASySD additional RIS export](https://github.com/camaradesuk/ASySD/blob/7b240f14284e74d4d726e3a9a7e3c4e2bfd8a7f3/tests/testthat/ris_export.txt) | 69 | `b3cd7cca87f24d76336b01416f9beac715979b55` | 0 → 0 | 646 → 646 | 0 |
| **Total** | **1,611** | | **189 → 0** | **1,450 → 746** | **189** |

The remaining 746 bad-tag diagnostics occurred in notes, keywords, addresses, URLs, or serial-number fields. The Zotero sample included a structured `Case:` heading and two-letter acronyms at the start of continuation lines. Those formats informed the regression cases.

## Grouping and scope

| Scenario | Records | Nexus groups | v0.1.0 groups | v0.1.1 parser candidate groups | Candidate pairs in both Corpus builds |
| --- | ---: | ---: | ---: | ---: | ---: |
| Restoration PubMed + Scopus | 390 | 309 | 309 | 309 | 0 |
| Web of Science + Zotero | 1,050 | 999 | 1,014 | 1,014 | 16 |
| synthesisr Scopus | 92 | 92 | 92 | 92 | 0 |
| ASySD Scopus | 10 | 10 | 10 | 10 | 0 |
| ASySD additional export | 69 | 42 | 42 | 42 | 0 |
| **Total** | **1,611** | **1,452** | **1,467** | **1,467** | **16** |

All 133 Nexus DOI groups had identical membership in both Corpus builds. The patch retained every occurrence. Reversing input order produced identical candidate-build output in each scenario. Separate checks using the Nexus seven-record acceptance fixture and two simulations of the application's Discovery RIS serializer also preserved the v0.1.0 memberships and candidate evidence. The simulations used the public files as input and made no live provider requests.

These results measure abstract preservation and grouping on the pinned exports. The candidate counts describe matching output, and duplicate status would require separate adjudication.

## Final engineering review

Focused tests reproduced two problems at implementation checkpoint `59af48a`. Several malformed DOI and author lines entered abstract text, and indented scientific prose beginning with `CT:` or `HR:` was rejected. The final guard distinguishes explicit metadata shapes from indented colon headings, hyphenated terms, and abbreviations followed by extra spaces. A separate fixture verified inclusive record, field, and diagnostic positions across LF, CRLF, and CR within one input.

The final parser reproduced the complete checkpoint output, including diagnostics, across all seven pinned exports, the acceptance fixture, and both simulated Discovery inputs. A separate check against the published v0.1.0 module confirmed identical output for the previously valid indented prose fixture. The seven-export totals above therefore describe the final review candidate.

Ambiguous unindented lines that resemble tags remain diagnostic boundaries. The parser uses formatting and metadata patterns to make that distinction. The assessment covers the seven pinned exports and the focused regression cases.

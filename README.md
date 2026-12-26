# Scholar Corpus

Reserved Go module for offline bibliographic import, normalization and explainable deduplication.

**Status** – Internal snapshot, unpublished. The proposed module path is `github.com/nexus-scholar/scholar-corpus`.

The `corpus/` package and its tests are unmodified copies of [Nexus Scholar](https://github.com/nexus-scholar/nexus-scholar) at local commit `a1c608a`, from `internal/corpus/`. They cover RIS and NBIB parsing, diagnostics, DOI conflicts and deterministic grouping. Nexus Scholar still uses its own copy.

Before independent development, decide which fingerprint and acceptance rules belong in the application. Keep original files, workspace persistence and researcher approval in Nexus Scholar.

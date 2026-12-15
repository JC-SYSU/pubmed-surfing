# Record checks

## Screen abstracts

Define inclusion and exclusion criteria before screening. Deduplicate by PMID, retaining the original input order and provenance.

- Use `pubmed_fetch_abstracts_batch` for triage. Read the list from text or structured `result`. The default takes five PMIDs and shortens long abstracts to about 1,800 characters. A row with `omitted` is a notice. Queue the unprocessed IDs separately.
- Check each PMID for `error`, empty text and `abstract_truncated` (may be the string `"true"`). Use `pubmed_fetch_abstract` for single records and before deciding a case that depends on omitted methods or results.
- Record include, exclude or uncertain with a criterion and supporting detail per PMID. Keep missing or inconclusive evidence pending. Reconcile these counts with the unique candidate set. Abstracts alone cannot establish details reported only in full text.

## Resolve and verify identifiers

Group inputs by identifier type. Strip DOI URL prefixes, preserve versions and retain the original-to-normalized mapping. Call `pubmed_convert_ids` in groups of at most 100. Compare every input with `requested_id`, the desired output field, `warnings` and `unresolved_ids`. A converted record can still lack the requested field.

For verification, fetch metadata by PMID and compare title, authors, journal, year and DOI to the supplied reference. For an unresolved identifier, try a narrow title/author search if available. Record discrepancies and competing candidates. A failed conversion does not disprove a paper's existence. Merge matching PMIDs, flag shared DOIs for review and never invent missing identifiers.

## Format references

Use `pubmed_format_citations` with either verified `pmids` for retrieval or supplied `papers` for formatting only. Nonempty PMIDs take priority. Search summaries can lack DOI and pagination. Never label a formatted input as independently verified.

Choose APA, MLA, BibTeX or RIS. The default takes 20 items, with a maximum of 100 per call. Reconcile `count`, `citations` and `errors` with the intended list, including entries beyond the batch limit. Check for duplicate keys when joining BibTeX batches. Deliver the formatted records and list any unresolved references separately.

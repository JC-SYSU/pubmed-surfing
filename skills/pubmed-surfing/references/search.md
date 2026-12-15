# Search strategy

## Construct one reproducible query

Translate the topic into searchable concepts. Group synonyms with OR, then AND the concepts. Pair a checked MeSH heading with title/abstract terms to include records awaiting indexing. Keep dates, language and publication types explicit. Try a small sample and check relevance before scaling. Log any changes to the scope.

Choose one mode for `pubmed_search`. Nonempty `proximity_terms` takes precedence over structured fields, which in turn replace raw `query`. Filters in a lower-priority mode can disappear. Inspect the returned `query`.

- Use raw syntax for mixed Boolean groups, exact date ranges and reproducible counting.
- Structured fields combine with AND. Within a list, `field_join` defaults to OR. The `abstract` field searches Title/Abstract. Supply **both** year bounds for a range. A single bound selects that year.
- Use proximity for words that must occur near each other. To combine proximity with filters, put the entire expression in raw syntax.

## Count and retrieve

For counts and large or complete sets, use the same raw expression throughout. For a structured or proximity search, use the expression returned by a small pilot. The count tool accepts only `query`. Read the integer from text or structured `result`.

### Estimate · `pubmed_get_total_count`

```json
{"query":"(\"Sleep Apnea Syndromes\"[mh] OR \"sleep apnea\"[tiab]) AND 2025[dp]"}
```

### After approval for up to 250 records · `pubmed_search`

```json
{"query":"(\"Sleep Apnea Syndromes\"[mh] OR \"sleep apnea\"[tiab]) AND 2025[dp]","retmax":250,"confirm_full":true}
```

- For a preview, request only the desired rows. Default 10. The confirmation flag alone leaves that default in place. Without confirmation the server caps retrieval at 100. If approval is declined, offer a clearly labeled sample or a narrower question.
- Above 10,000, propose a narrower scope or approved partitions with explicit boundaries, e.g. separate publication years. Count each first, keep the other filters constant and verify coverage against the original count after PMID deduplication. If a partition is too large, refine it or report the gap. There is no paging argument. Repeating a request may repeat the same records.
- Check `truncated`, `partial`, `note` and actual `papers`. A missing flag cannot prove completeness. `returned_papers` may describe the cap even when fewer rows arrived. Check for client-side clipping too.

## Resolve ambiguous results

- The count tool can return 0 on failure. Repeat the same expression with `pubmed_search` and `retmax: 1`. Only report zero matches for that query if the search succeeds with `total_count: 0` and no error or conflicting evidence. For unexpected zeros, check syntax and relax one constraint at a time, keeping each result separate.
- On `error`, timeout or rate limiting, keep successful work. Pause before a bounded retry. If still blocked, mark the affected count unknown. Use `pubmed_clear_cache` only for an explicitly requested refresh of this server's cache.
- On `partial: true`, preserve the PMIDs. Rows marked `summary_status: not_fetched` lack summary metadata. Retry or recover individual records using `pubmed_fetch_abstract`. Reconcile any missing IDs before claiming full coverage.

## Follow a seed

Use `pubmed_find_related` with a known PMID and optional `filter_query`. Check errors on both the response and individual articles. Track the seed, remove duplicates and keep related results separate from systematic search totals. Its `journal_counts` describe only the returned neighbors.

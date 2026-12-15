# Using PubMed Surfing

For the full server and Skill setup see the [installation guide](INSTALL.md)
or [中文安装指南](INSTALL.zh-CN.md). The 11 MCP tools also work on their own.

## First search

> Use PubMed Surfing to find 2025 papers about diabetes mellitus. Tell me
> the total number of matches, show the first ten titles with PMIDs, and
> fetch the abstracts for the first two.

To check MCP without contacting NCBI, ask the client to call
`pubmed_format_citations` with the following synthetic input. Check the
tool trace for one citation containing “Offline example” and empty `errors`.

```json
{"papers":[{"title":"Offline example","authors":"Example A","journal":"Test Journal","year":"2025"}],"style":"apa"}
```

## Optional Skill

For a server-only setup, [add the matching Skill](INSTALL.md#configure-the-current-client-only)
to guide searches and screening. Verify the source, loaded path and
[client behavior](INSTALL.md#acceptance) before relying on it.

## Reading search results

- Check `error` before interpreting a zero count. A failed search can also
  return zero. The count tool alone can mask a failure as zero. Cross-check
  with `pubmed_search` using the same query and `retmax: 1`.
- `total_count` counts matches. `papers` contains the records you received.
  The default request returns up to 10. To count the records in hand, use
  the length of `papers`. The field `returned_papers` can describe the cap.
  For a complete journal ranking, reconcile distinct PMIDs with the total
  and resolve missing journal names before counting.
- For more than 100 results, tell your assistant how many you want and confirm the larger retrieval.
  For example, to get up to 250 matches, repeat the query with
  `retmax: 250` and `confirm_full: true`. The maximum is 10,000. Setting
  the flag alone leaves the requested count unchanged.
- `truncated: true` means the request exceeded the unconfirmed limit.
  Check `total_count` even when the flag is absent. A request for 10
  can match thousands of records.
- `partial: true` means the search found IDs but could not retrieve the
  summaries. Use those PMIDs to fetch individual abstracts or retry later.

## Tool examples

Each JSON block shows arguments for the named tool. You can also describe
the task in ordinary language.

### Count matches · `pubmed_get_total_count`

Use this to estimate the size of a search before retrieving papers.

```json
{
  "query": "\"diabetes mellitus\"[tiab] AND 2025[dp]"
}
```

### Search with PubMed syntax · `pubmed_search`

```json
{
  "query": "\"diabetes mellitus\"[tiab] AND 2025[dp]",
  "retmax": 10
}
```

### Combine structured fields · `pubmed_search`

```json
{
  "title": [
    "Meta Analysis"
  ],
  "mesh": [
    "Acute Kidney Injury"
  ],
  "issn": "1536-5964",
  "year_from": 2020,
  "year_to": 2025,
  "article_type": "Meta-Analysis",
  "retmax": 10
}
```

### Find nearby terms · `pubmed_search`

```json
{
  "proximity_terms": [
    "rationing",
    "healthcare"
  ],
  "proximity_field": "Title/Abstract",
  "proximity_distance": 5,
  "retmax": 10
}
```

### Read one abstract · `pubmed_fetch_abstract`

Use a PMID to retrieve metadata and the full abstract when available.

```json
{
  "pmid": "40971077"
}
```

### Read several abstracts · `pubmed_fetch_abstracts_batch`

By default the tool selects the first five IDs and shortens long abstracts to about 1,800 characters. For structured abstracts it prioritizes background, objectives and conclusions.

```json
{
  "pmids": [
    "40971077",
    "40971076"
  ],
  "max_items": 5,
  "max_abstract_chars": 1800
}
```

### Find related papers · `pubmed_find_related`

Results include a journal summary. Set `include_abstracts` to true to include abstracts.

```json
{
  "pmid": "40971077",
  "retmax": 20,
  "include_abstracts": false,
  "filter_query": "2020:2026[pdat]"
}
```

### Convert identifiers · `pubmed_convert_ids`

Use DOI, PMID, PMCID or manuscript IDs. Check `unresolved_ids` for missing matches.

```json
{
  "ids": [
    "10.1038/nature12373"
  ],
  "id_type": "doi",
  "include_versions": false
}
```

### Format references · `pubmed_format_citations`

Choose APA, MLA, BibTeX or RIS. You can also supply `papers` from an earlier search.

```json
{
  "pmids": [
    "40971077",
    "40971076"
  ],
  "style": "bibtex",
  "max_items": 20,
  "include_abstracts": false
}
```

### Check publication history · `pubmed_verify_article_type`

Past publications provide evidence about journal history. Check the journal’s current author guidelines separately.

```json
{
  "issn": "1536-5964",
  "article_type": "case report",
  "years": 6
}
```

### Compare article types · `pubmed_journal_profile`

```json
{
  "issn": "1536-5964",
  "years": 6,
  "article_types": [
    "review",
    "meta analysis",
    "case report"
  ]
}
```

### Explore topics by MeSH descriptor · `pubmed_journal_mesh_profile`

The profile samples at most 100 records. Interpret the frequencies as a sample.

```json
{
  "issn": "1536-5964",
  "years": 6,
  "sample_size": 100,
  "top_n": 20
}
```

### Refresh cached data · `pubmed_clear_cache`

The server caches requests in memory for ten minutes. Clear the current server’s cache and repeat your query to refresh the results.

```json
{}
```

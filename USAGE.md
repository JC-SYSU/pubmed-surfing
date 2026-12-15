# Using PubMed Surfing

Search PubMed, read abstracts, format citations and explore journals from
Codex, Claude Code or OpenCode. The standalone Go MCP server provides
all 11 tools. Live lookups need network access to NCBI. No API key is
required. The [optional Skill](#optional-skill) guides your assistant
through searches, screening and evidence checks.

## First search

If the tools are missing from your client, follow the public repository’s
[installation guide](INSTALL.md)
or [中文安装指南](INSTALL.zh-CN.md).
Once connected, try asking your assistant this question.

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

Install [pubmed-surfing](skills/pubmed-surfing/SKILL.md) only if you want
workflow guidance in English or Chinese. It needs the MCP tools in the
same client. The server archive and the Skill are separate. Copy the
entire folder including `references/` from a matching source checkout.
Alternatively, download the Skill ZIP and its SHA-256 file from the
[release page](https://github.com/JC-SYSU/pubmed-surfing/releases).
Verify the checksum, extract the ZIP into a fresh directory and use that
directory as the repository root for the copy step below.

| Client | User directory tested | Check discovery in a fresh session |
|---|---|---|
| [Codex](https://developers.openai.com/codex/skills/) | `~/.codex/skills` | Look for `$pubmed-surfing` in the skill picker |
| [Claude Code](https://code.claude.com/docs/en/skills) | `~/.claude/skills` | Look for `/pubmed-surfing` |
| [OpenCode](https://opencode.ai/docs/skills/) | `~/.config/opencode/skills` | Check `opencode debug skill` for `pubmed-surfing` and its path |

Use one copy per discovery path. OpenCode can also discover Claude Code's
personal skills. Check for an existing copy before installing. Codex's
documented personal directory is `~/.agents/skills`. The example uses the
Codex-specific directory tested with the CLI.

From the repository root in a POSIX shell, choose one `parent` from the table.
The copy stops if the destination already exists.

```sh
(
  set -e
  parent="$HOME/.codex/skills"
  dest="$parent/pubmed-surfing"
  test -f skills/pubmed-surfing/SKILL.md
  mkdir -p "$parent"
  mkdir "$dest"
  cp -R skills/pubmed-surfing/SKILL.md skills/pubmed-surfing/references "$dest/"
)
```

Select the Skill and try this offline exercise in a new conversation.

> 不要联网。某次 PubMed 检索命中 250 篇，只收到 10 条记录。
> 可以据此给出全量期刊发文排名吗？下一步怎么做？

Expect a sample warning and a request for confirmation before retrieving
250 records. Also try the question without selecting the Skill and inspect
the tool trace. Discovery alone does not establish automatic invocation,
MCP connectivity or live NCBI access.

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

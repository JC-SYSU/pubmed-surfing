# Journal analysis

## Which journals published the most on a topic?

1. Define the topic, years and inclusion criteria. Apply the search guide's count and confirmation steps. A request for the top ten journals still needs coverage of all qualifying papers.
2. Keep one row per PMID, preserving which queries or partitions found it. Check that each partition is complete. Reconcile the unique union with the original query's total. Investigate changed counts, missing IDs and conflicting metadata. Never add overlapping counts.
3. Check every included row for a usable journal. Search may supply abbreviations. Match full names and abbreviations using record metadata or a verified ISSN mapping. Preserve uncertain names separately and report missing journals. Never infer identity from similar spellings alone.
4. Count each eligible PMID once. Show ties, denominators, exclusions and ambiguous assignments. Claim a complete ranking only when coverage and journal assignments are reconciled. Otherwise give the gap, ask how to proceed and label any requested subset analysis as a sample. For a predefined list of journals, comparable counts using the same query plus each journal filter answer only for that list.

**Worked check.** A query matches 250. Two partitions return 130 and 120 rows with five PMIDs in common. Only 245 are distinct. If three lack journals, 242 can be grouped. Report those denominators and withhold the full ranking.

## What has one journal published?

Confirm the journal and its ISSN. Check the actual date expression. With positive `years`, the tools use current year minus that value through the current year, inclusive. For exact calendar windows, use a raw date filter in search.

- `pubmed_verify_article_type` checks one type, with optional topic keywords. Inspect `query`, `topic_query` when present and sample titles. A null `topic_count` supplies no topic estimate.
- `pubmed_journal_profile` compares types. Match `queries` and `errors` to requested categories. Only positive counts appear in `article_types`. Failed categories remain unknown. Types can overlap. Do not sum them to reconstruct `total_articles`.
- Both the single-type count and profile total can mask failures as zero. For zeros or contradictions follow the [search guide](search.md) to cross-check with the equivalent `pubmed_search`. Withhold percentages if the denominator is uncertain.
- `pubmed_journal_mesh_profile` samples at most 100 records. Give `articles_with_mesh`, `sampled_articles` and `total_articles` when available. Descriptor frequencies depend on indexing and sample selection.

Historical publication supports a dated statement about indexed records only. It cannot establish current eligibility, acceptance rates or submission requirements. Refer those questions to the journal's current author instructions.

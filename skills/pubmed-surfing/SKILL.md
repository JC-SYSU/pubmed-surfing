---
name: pubmed-surfing
description: "Use PubMed Surfing MCP to search biomedical literature, find related papers, rank journals by publication count, check publication history, screen abstracts, resolve PMID/DOI/PMCID or verify and format citations. 用于 PubMed 检索、找医学文献或相似论文、期刊发文排名与历史刊载分析、筛选摘要、标识符转换、引文核验与导出。"
---

# PubMed Surfing

1. **Define the task.** Identify the topic or identifiers, date window and requested output. Distinguish examples, counts and complete sets. Clarify only choices that change the answer. For current submission rules alone, direct the user to the journal's current author instructions.
2. **Check access.** Match the needed tools below to the client's available MCP names (prefixes vary). Follow their actual input schemas. Send IDs as strings and arrays as native JSON arrays. If a tool is missing or incompatible, name the gap and the affected result. Offer a runnable query or work from supplied records with attribution. Never claim an unperformed lookup.
3. **Read the relevant guides before calling tools.** Combine branches for multi-step tasks.
   - Topic searches, counts, related papers or recovering a failed search → [Search strategy](references/search.md).
   - Publication rankings, journal history, article types or MeSH profiles → [Journal analysis](references/journals.md). For topic rankings also read the search guide.
   - Abstract screening, ID resolution, citation checks or export → [Record checks](references/records.md).
4. **Check coverage before aggregation.** For a complete search, ranking or retrieval above 100 records, estimate the same query first with `pubmed_get_total_count`. Before retrieving more than 100, state the estimate, propose a scope and number, then wait for explicit user confirmation. Never bypass consent by splitting a search. Only then use `pubmed_search` with both `retmax` set to the approved number and `confirm_full: true` (10,000 maximum per search). Check errors even for zero counts. Compare `total_count`, actual rows and distinct PMIDs. Never rank a subset as the full population.
5. **Report in the user's language.** Give the retrieval date, actual query or input IDs, filters, requested and received counts, unique PMIDs, usable records and unresolved items as applicable. Label samples, missing data and retries. Link supporting records as `https://pubmed.ncbi.nlm.nih.gov/<PMID>/`. Keep conclusions within the evidence retrieved. Distinguish metadata, abstract and full-text evidence.

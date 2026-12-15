[简体中文](README.zh-CN.md) | English

# PubMed Surfing

Search PubMed, read abstracts, check citations and explore journals in Codex, Claude Code or OpenCode. No NCBI API key is required.

Already installed? Skip to the [upgrade prompt](#upgrade-an-existing-installation).

## Paste this into your agent

Use the client where you want to search. Your agent needs web access, a local shell and permission to write files. No checkout or version number is needed.

```text
Install and enable both the PubMed Surfing MCP server and Skill in this client only.
Read https://raw.githubusercontent.com/JC-SYSU/pubmed-surfing/main/INSTALL.md and
select matching components from the same repository’s latest stable release. Detect
the OS, architecture, client and existing setup. Explain changes and recovery before
writing. Request permissions as needed. Verify provenance, version and SHA-256
before execution. Use the bundled controller for prebuilt packages. Add missing
components or upgrade, reuse registrations and preserve unrelated settings. Keep
this scope even if the guide differs. Stop on uncertain origin or failed checks and
explain recovery.

In this client check all 11 tools and format a synthetic citation offline.
Explicitly invoke the pubmed-surfing Skill to look up PMID 40971077, verify its
title and give the link. Report activation, client loading and live retrieval
separately with evidence. If a restart is necessary, give me the one action to take
and a ready-to-paste prompt to finish verification.
```

Once connected, try “Find 2025 papers about sleep apnea. Give me the total and the first five PMIDs.” Live requests send search terms or identifiers to NCBI.

## Upgrade an existing installation

Use this prompt to update an older release or add the Skill to an existing server. To keep a server-only setup, append “Upgrade MCP only and skip the Skill.”

```text
Upgrade the PubMed Surfing MCP server and Skill in this client only. Follow
https://raw.githubusercontent.com/JC-SYSU/pubmed-surfing/main/INSTALL.md

Check the OS, architecture, installation method, active version and loaded Skill.
Compare them with the latest official stable release. Update outdated components
and add the matching Skill if missing. Skip verified up-to-date components.
Avoid downgrades, duplicate registrations and overwriting local edits.
Explain the impact and rollback plan, request necessary permissions and back up
affected files before writing. Preserve unrelated settings. Verify provenance,
version and SHA-256 before execution. Stop on conflicts or failed checks.

Report versions before and after, what changed and separate results for server
activation, client loading and live retrieval. If a restart is needed, give me a
ready-to-paste verification prompt. If the upgrade fails, identify the active
version and explain how to recover.
```

## Install by hand

1. Open the [latest stable release](https://github.com/JC-SYSU/pubmed-surfing/releases/latest) and follow the [installation guide](INSTALL.md) to select and verify the files. Apple silicon and Windows x64 have prebuilt packages. Other supported targets use source.
2. Activate the server with the bundled controller on prebuilt platforms. Register the installed command once in your client and copy the matching Skill with its references into your personal skills directory.
3. [Check the client](INSTALL.md#acceptance). If it still has the old configuration, reopen it and paste this into a new session.

```text
Resume PubMed Surfing checks in this client without reinstalling or changing
settings. Check all 11 tools and format a synthetic citation offline. Explicitly
invoke the pubmed-surfing Skill, look up PMID 40971077 and give the title, link and
tool evidence. Distinguish installation, loading and live retrieval. List anything
unverified.
```

## What gets installed

- The standalone **MCP server** exposes [11 tools](USAGE.md#tool-examples) for search, related papers, abstracts, identifiers, citations, journal analysis and cache management.
- The **[Skill](skills/pubmed-surfing/SKILL.md)** guides the agent through multi-step tasks and coverage checks. It needs the server in the same client. Ask for “MCP only” if you want just the tools.

Search defaults to ten records. Before ranking journals, reconcile total matches, distinct PMIDs and journal names. Above 100 records, get user confirmation and supply both `retmax` and `confirm_full: true` for up to 10,000 per search. A missing `truncated` flag does not prove completeness.

[Upgrades and recovery](INSTALL.md#recovery) · [MIT license](LICENSE)

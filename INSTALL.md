[简体中文](INSTALL.zh-CN.md) · [Home](README.md)

# Install PubMed Surfing

Enable the **MCP server and Skill** in the current client by default. For MCP alone, skip Skill steps. On a repeat run, check what is already working before making changes. The controller manages the runtime. The installing agent or user handles client registration and Skill installation.

## Check the target

1. Identify the current client, effective profile and host that launches its tools. Check `uname -sm` or PowerShell's `[System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture`. Account for translation, WSL and remote hosts. Clarify an ambiguous target. A web-only assistant needs a local agent or a person to carry out the steps.
2. Inspect relevant user and project settings, effective Skill paths, symlinks, the active version and `PUBMED_SURFING_GO_HOME`. Match both `pubmed-surfing` and `pubmed_surfing` and check actual commands for aliases. Avoid printing credentials. Change only the requested client. If paths are shared, explain the impact and get approval.
3. Before writing, explain the proposed files, settings and recovery plan. Obtain necessary permissions. Back up affected files privately and record the prior release, command, arguments and Skill origin. Use user permissions, respect trust prompts and leave system protections, global PATH and unrelated plugins alone.

## Select and verify one release

Read the [latest stable release](https://github.com/JC-SYSU/pubmed-surfing/releases/latest) or its [GitHub API metadata](https://api.github.com/repos/JC-SYSU/pubmed-surfing/releases/latest). Pin the tag and corresponding commit. The agent derives V from `tag_name` without the leading v. Select exact names from `assets` and download each package with its matching `.sha256` file to a fresh temporary directory.

| Target | Asset |
|---|---|
| macOS Apple silicon | `pubmed-surfing-go-V-darwin-arm64.tar.gz` |
| Windows x64 | `pubmed-surfing-go-V-windows-amd64.zip` |
| Skill | `pubmed-surfing-skill-V.zip` |

- Prebuilt installs need neither Go nor a checkout. For other targets see [source installation](#source-installation). When adding just the Skill, check the installed server and use the matching release. If that version predates the Skill, explain the upgrade before proceeding.
- Use only official HTTPS release links for this repository. Before extraction or execution, compare SHA-256 with each sidecar and the GitHub asset digest where available. On macOS use `shasum -a 256 -c ./*.sha256` inside the fresh download directory. On Windows compare `Get-FileHash -Algorithm SHA256` with the first field of each sidecar. Checksums alone cannot establish provenance. Stop on missing files, uncertain origin or mismatches.
- Inspect archive listings for unexpected files, links and paths outside the destination. Extract the runtime to `ctl/` and the Skill to `skill/` in that temporary directory. The runtime should contain only `RELEASE.json`, `pubmed-surfing` and `pubmed-surfingctl` (both programs have `.exe` on Windows). Before running anything, check `version`, `release_id`, `goos`, `goarch`, `git_dirty: false`, the `git_commit` prefix against the tag commit, both `payload_sha256` hashes and the official build record. Compare Skill Markdown with the tagged files and review any requested external actions.

## Activate a prebuilt server

Confirm the destination separately. Defaults are `~/.local/share/pubmed-surfing-go` on macOS and `%LOCALAPPDATA%\pubmed-surfing-go` on Windows. The `PUBMED_SURFING_GO_HOME` override takes precedence. Ensure the client sees the same custom home, especially when launching the Windows controller.

- **Already active** with matching provenance and files? Run only `verify`. For a matching inactive release, verify its files before running the packaged controller's `activate <release-id>` followed by `verify`. Stop if the same ID has another build or unknown origin. Repeating `install` for an existing ID fails.
- **New install or upgrade** to a new ID? Keep one verified runtime archive and its checksum in the temporary directory. Run only the block for your platform. The resulting `entry` is the installed executable for registration.

macOS

```sh
set -e
select_pubmed_archive() {
  test "$#" -eq 1 && test -f "$1" || return 1
  archive="$1"
}
select_pubmed_archive "$PWD"/pubmed-surfing-go-*-darwin-arm64.tar.gz
./ctl/pubmed-surfingctl install "$archive"
./ctl/pubmed-surfingctl verify
entry="${PUBMED_SURFING_GO_HOME:-$HOME/.local/share/pubmed-surfing-go}/current/pubmed-surfing"
```

Windows PowerShell

```powershell
$ErrorActionPreference = 'Stop'
$packages = @(Get-ChildItem -File -Filter 'pubmed-surfing-go-*-windows-amd64.zip')
if ($packages.Count -ne 1) { throw 'Expected one Windows archive' }
$archive = $packages[0].FullName
& .\ctl\pubmed-surfingctl.exe install $archive
if ($LASTEXITCODE -ne 0) { throw 'install failed' }
& .\ctl\pubmed-surfingctl.exe verify
if ($LASTEXITCODE -ne 0) { throw 'verify failed' }
$runtime = if ($env:PUBMED_SURFING_GO_HOME) { $env:PUBMED_SURFING_GO_HOME } else { Join-Path $env:LOCALAPPDATA 'pubmed-surfing-go' }
$entry = Join-Path $runtime 'pubmed-surfingctl.exe'
```

Both controller commands should exit zero and may print nothing. The installer checks the payload and tests a separate MCP process before switching versions. Compare the active `releases/<release-id>/RELEASE.json` selected by `current` or `current.json` to the verified manifest. On Windows compare the runtime root launcher to the packaged controller too. On failure, inspect the actual pointer before [recovery](#recovery).

## Source installation

For Linux, Intel Macs or targets without matching archives, confirm native Go support first. With permission, have the agent check out the pinned tag from the official repository with Git into a new temporary directory. Verify HEAD, clean status and `go.mod`, then review the code. From the tagged module root with Go 1.25 or later, run `go test ./...` and `go build -trimpath -o pubmed-surfing ./cmd/pubmed-surfing` (add `.exe` to the output name on Windows). Explain missing prerequisites and ask before installing them.

Copy the executable into a versioned user directory such as `~/.local/share/pubmed-surfing-source/V/`. Record the commit and binary hash. Set `entry` to this installed program and register it directly without arguments. Keep the old directory during upgrades and change only the approved command. Source installs use the client checks below and have no managed activation pointer or controller verification.

## Configure the current client only

Reuse a working registration. For stale entries, repair only the approved entry and preserve its name, scope, comments and unrelated fields. Stop on conflicts or managed restrictions. Use client commands or a format-preserving TOML or JSONC editor and review the diff. **For a missing registration, choose just one applicable line.** Pass program and arguments separately.

macOS and Linux

```sh
codex mcp add pubmed-surfing -- "$entry"
claude mcp add --scope user --transport stdio pubmed-surfing -- "$entry"
```

Windows prebuilt

```powershell
codex mcp add pubmed-surfing -- "$entry" run-current
claude mcp add --scope user --transport stdio pubmed-surfing -- "$entry" run-current
```

| Client | Registration check | Personal Skill parent and invocation |
|---|---|---|
| [Codex](https://developers.openai.com/codex/mcp/) | `codex mcp get pubmed-surfing`. Check command and args in the effective user config. | [Personal skills](https://developers.openai.com/codex/skills/) in `~/.agents/skills/` or supported `$CODEX_HOME/skills/` (normally `~/.codex/skills/`). Select `$pubmed-surfing`. |
| [Claude Code](https://code.claude.com/docs/en/mcp) | `claude mcp get pubmed-surfing`. New registrations should use user scope. | [Personal skills](https://code.claude.com/docs/en/skills) in `~/.claude/skills/`. Select `/pubmed-surfing`. |
| [OpenCode](https://opencode.ai/docs/mcp-servers/) | Merge into the active user `opencode.json` or `opencode.jsonc`. Check `opencode mcp list`. | [Personal skills](https://opencode.ai/docs/skills/) in `~/.config/opencode/skills/`. Check the path with `opencode debug skill` and ask to load `pubmed-surfing`. |

OpenCode normally uses `~/.config/opencode/`. Merge only the server entry below, substituting the absolute `entry` path. For Windows prebuilt, add `run-current` as the second array element. Escape backslashes in JSON. If no CLI is available use the client's documented stdio settings or report missing support.

```json
{"mcp":{"pubmed-surfing":{"type":"local","command":["/absolute/path/to/pubmed-surfing"],"enabled":true}}}
```

**Install the Skill** in the effective client profile. Check shared locations first. OpenCode also reads Claude Code and `.agents` directories. Reuse one verified copy and preserve local edits. Copy the entire `skill/skills/pubmed-surfing/` folder into the chosen parent. Check for `pubmed-surfing/SKILL.md` and `search.md`, `journals.md`, `records.md` under its `references/`. Skip identical files. Compare changes and back up the old copy before replacing an approved version as a unit. Updating the server leaves Skill files unchanged.

## Acceptance

Bound each probe, for example to 30 seconds. Report evidence, failures or pending checks for each stage.

1. **Installed and active**. Record tag, commit, platform, integrity checks, effective launch path and Skill files. The controller smoke test covers a separate process.
2. **Loaded in this client**. Check the [11 tools](USAGE.md#tool-examples) in this session, allowing client prefixes. Call `pubmed_format_citations` with the native array below. Expect `count: 1`, a citation containing Offline example and empty `errors`. If you reused an alias, use that name for all checks. Check the actual Skill path. Explicitly select it and ask “Can I rank all journals with 10 rows out of 250 matches?” Check the load event or body read and expect a sample warning and confirmation before expanding retrieval. A correct answer alone cannot prove loading.
3. **Live task**. With the Skill selected ask “Use PubMed Surfing to look up PMID 40971077. Verify its title and give me the PubMed link.” Inspect the actual call, for example `pubmed_search` with `query` set to `40971077[uid]` and `retmax` set to 1. Check the PMID, nonempty title and [record link](https://pubmed.ncbi.nlm.nih.gov/40971077/). Optionally repeat without naming the Skill in a fresh session to assess model-dependent routing. If offline, rate limited, timed out, partial, empty or in error, retain the offline results and mark live verification incomplete.

```json
{"papers":[{"title":"Offline example","authors":"Example A","journal":"Test Journal","year":"2025"}],"style":"apa"}
```

If the current session cannot reload, ask the user to reopen the target client and paste this into a new session. Mark loading and retrieval pending until then.

```text
Resume PubMed Surfing checks in this client without reinstalling or changing
settings. Check all 11 tools and format a synthetic citation offline. Explicitly
invoke the pubmed-surfing Skill, look up PMID 40971077 and give the title, link and
tool evidence. Distinguish installation, loading and live retrieval. List anything
unverified.
```

## Recovery

Repeat preflight on upgrades and change only missing or outdated components. Revert just this attempt's configuration changes from backup, preserving other servers and concurrent edits. For a prior managed release, run the trusted controller's `activate <previous-release-id>`, then `verify`. Recheck the launcher. On Windows activation only switches the pointer, so restore the launcher separately from backup if necessary. For source installs restore the prior command. Restore the previous Skill and retest. For a first install with no prior version, undo only the new registration and Skill and leave runtime files for review. Stop and report shared, busy or uncertain targets before removal.

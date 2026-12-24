# Claude Code compatibility pins

Pinned version: **Claude Code 2.1.357** — the **live tmux recipe suite**
driven once against the incoming 2.1.357 and once against the OUTGOING
2.1.322, plus CLI probes, a read of the live "/" menu, the §11 run-A/B and a
§2/§5 `/clear` probe on 2.1.357, 2026-12-24 (see the 2.1.357 re-verification
note below). This bump took `latest` (2.1.357) over `stable` (2.1.352) **for
two models**: 2.1.354 added Claude Opus 5.6 and Claude Sonnet 5.6 as the
default `opus` and `sonnet`, and no stable build carries them yet. Both
options are alias-keyed in lab, so they follow with no lab change. The bump
**moved five pinned surfaces**, all fixed in
`internal/provider/claudecode`: sessions start in upstream Code Mode unless
told not to (§9), a request-echo record could overwrite a dialog's recorded
resolution (§5), a single multi-select question lost its review screen (§7),
the picker's "Chat about this" row is gone and the action became one `Escape`
(§7), and twelve builtin command rows were reworded or renamed (§10). On
2.1.357 the suite passes whole with zero skips; on 2.1.322 it fails exactly
one subtest, the flat multi-select one, whose recipe now matches the new
picker.

The 2.1.322 pin before it was driven against the OUTGOING 2.1.284 binary
first and then the incoming 2.1.322, 2026-11-10 (bundle extraction + CLI
probes + the live suite + the §11 run-A/B and §2/§5 `/clear` probes; see the
2.1.322 re-verification note below). That bump
took `latest` (2.1.322) over `stable` (2.1.311) **for a model**: 2.1.321 added
Claude Fable 5.2 as the default `fable` model, and no stable build carries it
yet. Lab's `fable` option is alias-keyed, so it resolves to Fable 5.2 with no
lab change; `haiku` moved to Haiku 5.5 in the same window (see the §1 note on
the ADR-0061 windows). The seven established live tests gave identical
verdicts on both binaries. The pinned-surface drifts were a §10 description
(`upgrade`, fixed in `commands.go`) and a harness-only composer marker (the
2.1.322 auto-mode footer drops "? for shortcuts", fixed in the live rig). The
first live run of the #58 "Chat about this" test failed its two flat-picker
subtests on BOTH binaries, so that gap predates that pin (see the 2.1.322
note; the 2.1.357 bump traced it to the rig, not the recipe).

The 2.1.284 pin before it was driven green against the OUTGOING 2.1.280
binary first and then the incoming 2.1.284, 2026-09-29 (see the 2.1.284
re-verification note below). That bump took `latest` (2.1.284) over `stable`
(2.1.277) for the same class of reason as the 2.1.221, 2.1.265 and 2.1.280
bumps — auto-mode permission-check fixes (a substitution-only recursive `rm`
running unprompted, NUL-byte rules widening to a wildcard, mid-pattern `:*`
Bash rules skipped, the dangerous-`rm` check widened) that land only after
2.1.277 (see the 2.1.284 note). Recipe verdicts were identical on both
binaries; the one pinned-surface drift was a §10 argHint (`mcp`, fixed in
`commands.go`), and the model catalog moved `sonnet` → Sonnet 5.5 (alias-keyed
in lab, no change — but see the §1 note on the ADR-0061 `sonnet` window). The
2.1.280 bump before it drove **every** plan-picker row for the first time and
**found a §5 shape drift present on the OUTGOING pin too**: the plan-rejection
denial string carries claude's appended memory note after the operator's typed
feedback, so `Outcome.Feedback` was no longer verbatim; fixed in `planOutcome`
(§5, §7); it also found that 2.1.280 drops a committing Enter sent the instant
the plan picker mounts (fixed with the pre-first-key settle in `AnswerDialog`). The
2.1.265 bump before it found and fixed the latent §7 four-row break (the picker
had lost its fourth row under lab's no-remote spawn, wrapping "reject with
feedback" into a silent APPROVE). The 2.1.221 pin before that was the first
bump since 2.1.198 whose live gate was actually run rather than deferred
(against the outgoing 2.1.220 first, closing the debt #235 recorded). The pin
before 2.1.220, 2.1.198, was live-probed on the dev host 2026-07-05 and
re-confirmed by the M3 acceptance smoke on 2026-07-06. This document tracks
brief §11 (known-fragile couplings 1–4; item 5 —
provider-owned model/effort catalogs — is solved structurally in
`internal/provider`, D14) plus the four embedded-chat couplings 5–8 added
by issue #7 / ADR-0016 (transcript location + JSONL schema, the reply,
dialog, and interrupt send-keys recipes), the hook contract §9 added by
issue #17 / ADR-0020 (the PreToolUse/PostToolUse/Notification hook payloads +
the spool protocol that captures a pending dialog live — the Notification hook
removed by issue #79 in favour of the §2 registry `status`), the builtin
slash-command catalog §10 added by issue #51 (which also live-re-verified §7
against 2.1.198 on 2026-07-08, generalizing the dialog recipes to
multi-question forms and plan approval and fixing three live recipe bugs), the
dialog auto-dismiss timeout override §11 added by issue #124, the async
background-task markers + task-notification carriers (§5, the pending-work
hold) added by issue #159, and the **no-`--remote-control` spawn shape §12**
added by issue #163 (the flag becomes a lab-gated knob, default off). The
implementation of every coupling lives in `internal/provider/claudecode`;
the probe tests in this package exercise the same code paths against
captured fixtures in `testdata/`.

**M3 live acceptance (2026-07-06, real claude 2.1.198, real registry
`~/.claude/sessions`).** A single real `--remote-control` instance was
spawned end to end through the wired `lab` binary against a throwaway
repo; observed live:

- The full spawn argv (`--remote-control <session> --permission-mode auto
  --model opus[1m] --effort max`) launched a working remote-control
  session that connected the claude.ai bridge (§1). live.
- A **real** `bridgeSessionId` appeared in `~/.claude/sessions/<pid>.json`
  with `cwd` == the instance worktree and was captured as
  `https://claude.ai/code/session_01YTsDs2ZCxXpoKCeRz2MN6w` within ~2s —
  **no generic fallback** (§2). live.
- `claude auth status --json` returned `loggedIn:true` with `email` and
  `authMethod:"claude.ai"`, parsed by `ParseAuthStatus` (§3). live.
- Real claude booted in the freshly **seeded** worktree and reached
  bridge-connected with **no interactive trust prompt** — the folder-trust
  seed (`hasTrustDialogAccepted`) is effective on 2.1.198 (§4). live.

**2.1.220 re-verification (2026-07-28; static bundle extraction +
in-container CLI probes — the probing container had no go/tmux, so the live
recipe suite below is still owed).** Motivation: the 2.1.198 image resolves
the `opus` alias to Opus 4.8; Opus 5 shipped after the pin. 2.1.212 (stable
channel that day) predates Opus 5 too — 2.1.220 is the first pin candidate
whose embedded catalog carries `aliases:{opus:{default:"claude-opus-5"}}` and
`latest_per_family.opus:"claude-opus-5"`. Checked against the sha256-verified
2.1.220 artifacts (linux-x64-musl = the image input; the glibc twin executed
for CLI probes):

- §1: all spawn flags present (`--remote-control [name]`, `--permission-mode`,
  `--model`, `--effort` with `low|medium|high|xhigh|max`,
  `--remote-control-session-name-prefix`). The provider catalog's family
  aliases (`opus[1m]`, `sonnet`, `fable`, `haiku`) and every effort level
  remain valid values. bundle/CLI.
- §3: `claude auth status --json` exits 0 logged-out and emits the pinned
  keys (`loggedIn`, `authMethod`, `apiProvider` observed). §3a:
  `CLAUDE_CONFIG_DIR` honored — the probe wrote under the override dir, not
  `~/.claude`. CLI.
- §10: all ten pinned chat-safe rows present with **verbatim-matching**
  descriptions, including `clear`'s exact row (argHint `[name]`, aliases
  `reset`,`new`). bundle.
- §2/§4/§5/§9/§11/§12 static markers all present: the
  `join(configDir,"sessions")` registry builder (the path was never a literal
  string — 2.1.198 also greps 0 for `.claude/sessions`), `bridgeSessionId`,
  `cse_` normalization, `hasTrustDialogAccepted`, `toolUseResult`,
  `PreToolUse`/`PostToolUse`/`Notification` + `hook_event_name`,
  `CLAUDE_AFK_TIMEOUT_MS`, and the `ultracode` prompt keyword. bundle.
- **The live gate that this note left open was CLOSED on 2026-08-04**, as the
  first half of the 2.1.221 bump below: `LAB_COMPAT_LIVE=1 go test
  ./internal/compat/ -run Live -v` was run against the real **2.1.220** binary
  and passed all six live tests with **zero skips** — the baseline #235 asked
  for. The §3b by-hand credential-refresh recipe remains NOT re-run (it
  rotates the host's real OAuth family; see "Live re-verification" below).

**2.1.221 re-verification (2026-08-04; bundle extraction + CLI probes + the
live tmux recipe suite).** Motivation: 2.1.221 fixes a **Bash tool
permission-check bypass** in exactly the mode lab spawns — `--permission-mode
auto` — where zsh could execute hidden commands inside `[[ ]]` regex
conditionals without prompting. Lab's runs are unattended, so that classifier
is the only guard; reachability is conditional on the operator's dev image
shipping zsh, and the full reasoning is recorded in §1 so it is not
re-derived. Note the channel shape at the time of the bump: 2.1.220 had become
the `stable` dist-tag and 2.1.221 was `latest`/`next`, so this bump again
takes `latest` over `stable`, deliberately and for a stated reason.

Checked against the sha256-verified 2.1.221 artifacts. The
`linux-x64-musl` artifact — the image input — was verified by **re-deriving**
its digest from the downloaded bytes
(`15b068e06eafff9b64583b46cdc065ac18b0d0d13950c2a83c6ee854f301a32f`, matching
Anthropic's per-version `manifest.json`) and then **executed** through Alpine's
musl loader, the same proof `Containerfile.claude`'s pre-patch sanity run
makes; it reports `2.1.221 (Claude Code)`. The glibc twin
(`60db8e88…f087ada`) was used for the CLI probes and the live suite, since
this host has no musl loader on its default interpreter path.

- **§1: no drift.** Every spawn flag lab uses is present and unchanged. The
  full `--help` diff 2.1.220 → 2.1.221 is **one added line**, `--autocompact
  <auto|tokens>`, which lab does not use; all twelve probed subcommand helps
  are byte-identical. `--permission-mode` still accepts `auto` (full value
  list unchanged on both: `acceptEdits, auto, bypassPermissions, manual,
  dontAsk, plan`) and `--effort` still accepts `low|medium|high|xhigh|max`.
  CLI.
- **§1: the embedded model catalog is intact** — `aliases:{opus:{default:
  "claude-opus-5",…}}` and `latest_per_family:{…opus:"claude-opus-5"…}`
  extract byte-identically from both binaries, so the reason the 2.1.220 pin
  was taken survives the bump. bundle (static byte-match, not a live
  `--model opus[1m]` turn).
- **§3/§3a: no drift.** `claude auth status --json` emits the same key set on
  both versions (`loggedIn, authMethod, apiProvider, email, orgId, orgName,
  subscriptionType` logged in; the first three logged out), and
  `CLAUDE_CONFIG_DIR` is still honored — given a throwaway dir both binaries
  report logged-out and write their own state inside it rather than reading
  `~/.claude`. CLI.
- **§5/§7/§8/§12 (non-remote arm): live, and green on BOTH versions.** The
  live recipe suite was run twice — once per binary — and produced identical
  verdicts: six tests, **zero skips**, all passing, including the two that
  drive a real dialog through `DialogKeystrokes`/`AnswerDialog` and read the
  recorded answers back out of the transcript. Both recipe tests spawn
  **without** `--remote-control`, so this is live evidence on §12's arm. The
  transcript shapes `ParseTranscript` saw were unchanged; the Esc-retract fix
  noted in §8 produced no new shape.
- **Not re-driven, so not claimed:** the §12 *pending*-`tool_use` flush A/B
  (the recipes read the transcript after resolve, which does not exercise the
  pre-resolve flush), the §2 deep-link registry (an ad-hoc spawn probe was
  attempted and failed identically on BOTH versions — a broken probe, not
  drift, so it settles nothing either way), and the §3b credential-refresh
  recipe. Their provenance below is unchanged and still names its own older
  live evidence.

**2.1.265 re-verification (2026-09-09; bundle extraction + CLI probes + the
live tmux recipe suite, driven twice — once per binary).** Motivation: 2.1.265
is upstream `latest`; `stable` was 2.1.236 that day. Latest was taken over
stable for the same reason as the 2.1.221 bump — a run of **Bash/Read
permission-check bypasses fixed in `--permission-mode auto`, the mode lab
spawns unattended** — and those fixes land *after* 2.1.236: a Read/Write/Edit
symlink-swap TOCTOU (2.1.251), the auto-mode "Containment Escape" rule plus a
`permissions.ask` rule skipped inside a subshell and `Read()`/`Edit()` deny
rules not covering `< file` redirects (2.1.257), `Read()` deny rules not
covering option-value file args like `--ignore-revs-file=.env` (2.1.259), a
parenthesis-in-path rule silently dropped leaving a "read-only" folder writable
(2.1.260), and the `rm -rf` safety prompt widened to positional/`sh -c` forms
(2.1.261). Reachability is the same conditional as 2.1.221 (lab ships no shell;
the session shell is the operator's dev image), so this is defense in depth,
not an incident.

Checked against the sha256-verified 2.1.265 artifacts. The `linux-x64-musl`
artifact — the image input — had its digest **re-derived** from the downloaded
bytes
(`77b792470cd157517fbeedb349f31c8f9c40adb3aa0f21ef6086f54b007a2223`, matching
Anthropic's per-version `manifest.json`); the glibc twin
(`e14738e3…595bdeeb`, also re-derived and matching) served the CLI probes and
the live suite, since this host has no musl loader on its default interpreter
path.

- **§7 (plan picker): DRIFT FOUND AND FIXED — the picker lost a row, on BOTH
  binaries.** Driven live under lab's no-remote spawn (`--model haiku
  --permission-mode auto`), the ExitPlanMode approval picker is now **three**
  rows on 2.1.221 AND 2.1.265: "Yes, auto-accept edits" / "Yes, manually
  approve edits" / "Tell Claude what to change" (the free-text row). The fourth
  row the 2.1.198 pin recorded ("No, refine with Ultraplan on Claude Code on
  the web") is gone — ultraplan was removed upstream at 2.1.222, and under
  lab's default no-remote spawn the web row was already absent on the outgoing
  2.1.221 too, so **this drift predated the bump** and went unseen because the
  live recipe test only ever drives index 0 (approve, Enter — valid on any row
  count). The four-row `planPickerOptions` shipped a latent **reject→approve
  inversion**: its IsOther "Reject with feedback" sat at index 3, whose Down×3
  recipe WRAPS (Up/Down wrap, universal §7 rule) past the three real rows back
  onto row 0 and silently approves. `planPickerOptions` is now three rows;
  index 0/1 approve, index 2 is the free-text feedback row. Re-driven end to
  end on both binaries: index 0 (Enter) and index 1 (Down,Enter) record the
  plan object (approve); index 2 (Down,Down,type,Enter) recorded a rejection
  carrying the typed feedback "tighten the tests" verbatim, identical on both.
  See §7. live (both).
- **§1: no flag drift.** Every spawn flag lab uses is present and unchanged on
  2.1.265. `--permission-mode` still accepts `auto` (full list unchanged:
  `acceptEdits, auto, bypassPermissions, manual, dontAsk, plan`) and `--effort`
  still accepts `low|medium|high|xhigh|max`. The `--help` diff 2.1.221 → 2.1.265
  is **additive only** — `--cloud`, `--environment`, `--permission-prompts
  <host|none>`, `--restricted`, `--system-prompt-snapshot`, `--teleport`, and
  the background-session subcommands (`attach`, `logs`, `stop`, `respawn`,
  `rm`) — none used by lab. CLI.
- **§1: the embedded model catalog is intact, with the `fable` alias bumped.**
  `aliases:{opus:{default:"claude-opus-5",…}}` and
  `latest_per_family.opus:"claude-opus-5"` extract byte-identically from both
  binaries, so the 2.1.220 reason for the opus alias survives. The one movement
  is `latest_per_family.fable:"claude-fable-5"` → `"claude-fable-5-1"` (2.1.257
  made Fable 5.1 the default `fable`); lab's `fable` option and its 1M window
  map (`chat.go`) are alias-keyed and unaffected. bundle.
- **§3/§3a: no drift, additive keys only.** `claude auth status --json` on
  2.1.265 emits the pinned keys plus `analyticsDisabled` and (logged out)
  `projectsDirectory`; lab reads only `loggedIn`/`email`/`authMethod` and
  `ParseAuthStatus` ignores the rest. `CLAUDE_CONFIG_DIR` is still honored (both
  binaries wrote `.claude.json` + `backups/` under the override dir). The live
  `authStatus`, `authLogout`, and `configDirResolution` tests passed on both.
  CLI/live.
- **§10 (slash commands): re-scraped, three pinned rows updated — see the
  2.1.265 re-scrape subsection in §10.** `review` left the builtin table
  (became a `/code-review` alias, a bundled skill); `memory` and `plan` had
  text/argHint reworded.
- **§5/§6/§8/§12 (non-remote arm): live, and green on BOTH versions.** The live
  recipe suite ran twice, once per binary: six tests, **zero skips**, all
  passing, with identical verdicts, including the two that drive a real dialog
  through `DialogKeystrokes`/`AnswerDialog` and read the recorded answers back
  out of the transcript. Both recipe tests spawn **without** `--remote-control`
  (§12's arm). The transcript shapes `ParseTranscript` saw were unchanged.
  Escape interrupted a working turn on both (§8), recording "Request
  interrupted by user".
- **§11 (`CLAUDE_AFK_TIMEOUT_MS`): no drift, standing gap persists.** A picker
  spawned with `{"env":{"CLAUDE_AFK_TIMEOUT_MS":"5000"}}` via `--settings` did
  **not** self-resolve on EITHER binary (0 `afkTimeoutMs` lines, picker held
  past 30s) — the same non-firing §12 recorded on 2.1.206. Identical on both,
  so the bump introduces no §11 drift; the env constant is still present in
  both bundles. The pre-existing open question (whether the auto-advance still
  fires at all under lab's spawn shape) is unchanged and still owed — it does
  not block this bump because the manual-run policy defeats the timeout anyway.
- **Not re-driven, so not claimed:** the §12 *pending*-`tool_use` flush A/B, the
  §2 deep-link **capture** (the registry file itself was observed present on
  both, with `bridgeSessionId`/`kind:"interactive"`/`cwd`; the timed capture
  path was not driven), and the §3b credential-refresh recipe (it rotates the
  host's real OAuth family). Their provenance below is unchanged.

**2.1.280 re-verification (2026-09-23; bundle extraction + CLI probes + the
live tmux recipe suite, driven twice — once per binary — with the suite
extended to every plan-picker row).** Motivation: 2.1.280 is upstream
`latest`; `stable` was 2.1.267 that day. Latest was taken over stable for the
same class of reason as the 2.1.221 and 2.1.265 bumps — **permission-check
fixes in `--permission-mode auto`, the mode lab spawns unattended** — and the
relevant ones land *after* 2.1.267: deny/ask rules not applying on symlinked
directories or to `env -C`/`eval` lines (2.1.268), a batch of Bash-checker
gaps — files after unrecognised options, wildcard-expanded files, variable
declaration flags misrepresenting the command, `cd`+subshell chains skipping
the prompt under `blockReadsOutsideWorkingDirectories` in auto mode (2.1.269;
its read-only-git regression fixed in 2.1.270), unanalysable Bash lines
skipping the prompt and a subshell hiding a dangerous `rm` (2.1.274), and in
2.1.280 itself writes through a symlinked path judged by their in-tree
spelling (auto mode no longer approves one landing outside) plus two auto-mode
retry loops around a declined/absent safety check. Reachability is the same
conditional as before (lab ships no shell; the session shell is the operator's
dev image), so this is defense in depth, not an incident.

Checked against the sha256-verified 2.1.280 artifacts. The `linux-x64-musl`
artifact — the image input — had its digest **re-derived** from the downloaded
bytes twice (by hand, and again by `build.sh`'s own fetch):
`8d25ffbf600882d7b985706cc10ea45995060637ed009b5700b65e162bb00b96`, matching
Anthropic's per-version `manifest.json`. Unlike the previous bumps the CLI
probes and the live suite ran on the **musl artifact itself**, not the glibc
twin (`1e08503d…322925b`, also re-derived and matching): this host is NixOS
with no generic loader, so the artifact's `PT_INTERP` was rewritten to a nix
musl loader — the same patchelf step `Containerfile.claude` performs, which
also keeps claude's ripgrep self-exec intact. The outgoing 2.1.265 musl
artifact (`77b79247…`) was prepared identically for the A/B. (The local
`build.sh`/`smoke-test.sh` leg could not complete here — `docker.io` pulls
are refused by this host's credential gateway — so the injection smoke is CI's
PR leg, as the procedure already states.)

- **§7 (plan picker, row 0): DRIFT FOUND AND FIXED — 2.1.280 drops a
  committing Enter sent the instant the picker mounts.** The unchanged row-0
  recipe (`[Enter]`) failed 4 of 5 unpaced drives on 2.1.280 — picker still
  up, cursor on row 0, no `tool_use` resolved — and passed 3 of 3 on 2.1.265.
  Navigation keys sent just as fast were honoured on 2.1.280 (rows 1 and 2,
  and the AskUserQuestion recipe, all passed unpaced), so the exposure was the
  one-key recipe. With 300ms and 1000ms before the first key, 6 of 6 drives
  resolved. Fixed with a pre-first-key `settleDelay` (500ms) in
  `AnswerDialog`, honouring cancellation like `keyDelay` — see §7. live.
- **§7 (every plan row) + §5: DRIFT FOUND AND FIXED on the OUTGOING pin —
  the rejection string now carries an appended note.** The live suite gained
  `TestCompat_Live_exitPlanModeRows` (index 1 approve, index 2 reject with
  typed feedback, each from a fresh spawn), closing the gap the 2.1.265 note
  recorded. Index 1 recorded the plan object on both binaries; index 2
  recorded the denial string with the typed feedback on both — **followed by
  claude's memory note** (`\n\nNote: The user's next message may contain a
  correction or preference…`), on 2.1.265 too, which the 2026-09-09 by-hand
  drive had not seen (session-state gated; the string constant is in both
  bundles). `Outcome.Feedback` therefore carried the note; `planOutcome` now
  cuts it at `planFeedbackNoteMarker`, the backstop's substring match was
  already tolerant. live (both).
- **§1: no flag drift.** Every spawn flag lab uses is present and unchanged.
  `--permission-mode` still accepts `auto` (full list unchanged:
  `acceptEdits, auto, bypassPermissions, manual, dontAsk, plan`) and
  `--effort` still accepts `low|medium|high|xhigh|max`. The `--help` diff
  2.1.265 → 2.1.280 is wording only (`--bare` / `--vanilla` descriptions);
  across the 17 subcommand helps the only changes are `plugin eval` prose and
  an added `claude rm --force-remove-worktree` option — none used by lab. CLI.
- **§1: the embedded model catalog moved — `opus` now defaults to Opus 5.5.**
  `aliases:{opus:{default:"claude-opus-5"…}}` / `latest_per_family.opus:
  "claude-opus-5"` on 2.1.265 became `"claude-opus-5-5"` on 2.1.280 (2.1.280:
  "Added Claude Opus 5.5, now the default Opus model — 1M context"). Lab's
  `opus[1m]` option and its 1M window map (`chat.go`) are alias-keyed, so the
  option resolves to Opus 5.5 with no lab change — the same mechanism by
  which the 2.1.220 pin picked up Opus 5. `fable` stays `claude-fable-5-1`,
  `sonnet`/`haiku` unchanged. bundle.
- **§3/§3a: no drift, one additive key.** `claude auth status --json` on
  2.1.280 emits the 2.1.265 key set plus `configDirectory` (both states) and
  now also writes a `.claude.json.lock` under the config dir; lab reads only
  `loggedIn`/`email`/`authMethod`. `CLAUDE_CONFIG_DIR` is still honoured (both
  binaries wrote `.claude.json` + `backups/` under the override dir). The live
  `authStatus`, `authLogout`, and `configDirResolution` tests passed on both.
  CLI/live.
- **§10 (slash commands): re-scraped, no pinned-row drift, `output-style`
  appeared — see the 2.1.280 re-scrape subsection in §10.** No `commands.go`
  change.
- **§2/§4/§5/§9/§11/§12 static markers all present on 2.1.280:** the
  `sessions` registry builder, `bridgeSessionId`, `cse_`,
  `hasTrustDialogAccepted`, `hasCompletedOnboarding`, `includeCoAuthoredBy`,
  `toolUseResult`, `PreToolUse`/`PostToolUse`/`hook_event_name`,
  `CLAUDE_AFK_TIMEOUT_MS`, and the `ultracode` prompt keyword. bundle.
- **§5/§6/§8/§12 (non-remote arm): live, and green on BOTH versions** with the
  pinned settle in place: the whole suite — now seven tests including the new
  rows test — ran once per binary, **zero skips**, identical verdicts. Both
  recipe tests spawn **without** `--remote-control` (§12's arm). Note the
  §12 pending-`tool_use` flush is what made the row-0 drift readable: with no
  flush, an unresolved picker leaves NO `tool_use` line at all, which is how
  a dropped Enter presented in the transcript. live.
- **§4 (folder trust) observation, harness-only:** the trust dialog's
  default row is "No, exit" on both 2.1.265 and 2.1.280 (a bare Enter quits
  claude); the live rig never reaches it because `SeedTrust` is effective on
  both, and the §11 probe script answers it with Down,Enter. Recorded so the
  next by-hand probe does not lose sessions to it.
- **§11 (`CLAUDE_AFK_TIMEOUT_MS`): the standing caveat is CLOSED.** Run A
  (`5000`) self-resolved after ~5s with `afkTimeoutMs:5000` on BOTH 2.1.265
  and 2.1.280 today, so the 2026-09-09 non-firing was session state rather
  than the version; run B (the `2147483647` cap) held an undriven picker
  byte-identical past 95s on 2.1.280 with no `afkTimeoutMs` line — the
  manual-run policy stays safe with the timer live again. See §11. live
  (both).
- **Not re-driven, so not claimed:** the §12 *pending*-`tool_use` flush A/B,
  the §2 deep-link **capture** path, and the §3b credential-refresh recipe
  (it rotates the host's real OAuth family). Their provenance below is
  unchanged.

**2.1.284 re-verification (2026-09-29; bundle extraction + CLI probes + the
live tmux recipe suite driven once per binary, plus the §11 run-A/B recipe
once per binary).** Motivation: 2.1.284 is upstream `latest`; `stable` was
2.1.277 that day. Latest was taken over stable for the same class of reason as
the 2.1.221, 2.1.265 and 2.1.280 bumps — **permission-check fixes in
`--permission-mode auto`, the mode lab spawns unattended** — and the relevant
ones land *after* 2.1.277. 2.1.281: a recursive `rm` whose target is only
command-substitution output (`rm -rf "$(pwd)"`) ran unprompted in auto and
skip-permissions mode (it now asks even with a Bash allow rule), a permission
rule containing a NUL byte expanded into a wildcard match (now matches
nothing), Bash rules with a mid-pattern `:*` were skipped in settings files,
and managed `permissions`/`autoMode` blocks were ignored entirely when one
nested value was invalid. 2.1.282: the dangerous-`rm` check widened (a variable
followed by a top-level directory name, a variable derived from the working
directory, a backslash-only target), the auto-mode denial message now makes a
denial cover the outcome rather than the exact command, and the dangerous-`rm`
prompt in auto mode now waits 2 minutes and then **denies with a rewrite hint
so unattended sessions keep going** (`CLAUDE_CODE_DISABLE_DANGEROUS_RM_TIMEOUT=1`
opts out) — the one change here that lands squarely on lab's AFK runs, and in
the direction lab wants. 2.1.284: a "Yes, but ask again next time" answer on
auto mode's prompt before a read outside the working directories. Two default
changes in the window are no-ops for lab and recorded so nobody re-derives
them: 2.1.283 made interactive sessions **start** in auto mode when no
permission mode is configured (lab pins `--permission-mode auto` explicitly,
§1), and 2.1.282 made auto mode use the server-side classifier by default on
a direct Anthropic API connection with telemetry off (`CLAUDE_CODE_AUTO_MODE_SERVER=0`
opts out; lab sets neither). Reachability is the same conditional as before
(lab ships no shell; the session shell is the operator's dev image), so this
is defense in depth, not an incident.

Checked against the sha256-verified 2.1.284 artifacts. The `linux-x64-musl`
artifact — the image input — had its digest **re-derived** from the downloaded
bytes: `1c5e4d7431c1e70c45efdce69ea74c2c9a2ad309f16555f7dc563f4743d978a0`,
matching Anthropic's per-version `manifest.json` (build 2026-09-28, commit
`2b8ce618`); the outgoing 2.1.280 musl artifact (`8d25ffbf…`) was re-fetched
and re-derived the same way for the A/B. As on the 2.1.280 bump, both binaries
ran on this NixOS host with their `PT_INTERP` rewritten to a nix musl loader —
the same patchelf step `Containerfile.claude` performs. (The local
`build.sh`/`smoke-test.sh` leg again could not run here — `docker.io` pulls
are refused by this host's credential gateway — so the injection smoke is CI's
PR leg, as the procedure states.)

- **§5/§6/§7/§8/§12 (non-remote arm): live, and green on BOTH versions with
  identical verdicts.** The whole suite — seven tests — ran once per binary
  against the patched musl artifacts: **zero skips**, all passing, on 2.1.280
  first and then 2.1.284, and again on both after the harness fix below. Every
  plan-picker row (0 via `exitPlanModeApproval`, 1 and 2 via
  `exitPlanModeRows`) and the two-question AskUserQuestion form recorded the
  intended answers on both; the 2.1.280 `settleDelay` stays in place (its
  necessity was not re-A/B'd without it). Run B of §11 also shows the picker
  footer and layout unchanged on 2.1.284. live (both).
- **§7/§4 HARNESS LOSS FOUND AND FIXED (not a recipe drift):** the first
  2.1.284 drive failed `exitPlanModeRows/index2` without ever reaching the
  recipe — the spawn landed on the folder-trust dialog (the documented
  `SeedTrust` concurrency caveat: index1's claude exiting rewrote the scratch
  `~/.claude.json` from its startup snapshot and clobbered the seed), and the
  rig's fallback pressed a bare Enter on a dialog whose **default row is "No,
  exit"** (the 2.1.280 note's §4 observation), so claude quit and the composer
  never came. index1 had passed on the same binary and the second full drive
  passed all seven on both with no dialog shown, so this is timing, not
  version. The rig now moves to "Yes, I trust this folder" first — Down, a
  300ms pause, then Enter in **separate** send-keys calls, because a Down+Enter
  burst can act on the pre-move row (an upstream burst-input fix landed only in
  2.1.281, so the burst is unsafe on the outgoing pin). The dialog's default row
  is "No, exit" on 2.1.265, 2.1.280 and 2.1.284 alike. live (both).
- **§1: no flag drift.** `--permission-mode` still accepts `auto` (full list
  unchanged: `acceptEdits, auto, bypassPermissions, manual, dontAsk, plan`) and
  `--effort` still accepts `low|medium|high|xhigh|max`. The top-level `--help`
  diff 2.1.280 → 2.1.284 is three additive/wording changes — `--agents <json>`
  became `<json-or-file>` (a file path is accepted with `--print`), a new
  `--client-data-url <url>` (a signed configuration document; the
  `CLAUDE_CODE_CLIENT_DATA_URL` env twin), and `--model`'s example text was
  dropped — and all 18 subcommand helps (`agents attach auth auto-mode doctor
  gateway import install logs mcp plugin project respawn rm setup-token stop
  ultrareview update`) are byte-identical. None of the changed surface is used
  by lab. CLI.
- **§1: the embedded model catalog moved — `sonnet` now defaults to Sonnet
  5.5.** `aliases.sonnet.default` / `latest_per_family.sonnet` went
  `"claude-sonnet-5"` → `"claude-sonnet-5-5"` (2.1.284: "Added Claude Sonnet
  5.5, now the default Sonnet model on the Anthropic API — 1M context");
  `opus` stays `claude-opus-5-5`, `fable` `claude-fable-5-1`, `haiku`
  `claude-haiku-4-5`. Lab's `sonnet` option is alias-keyed, so it resolves to
  Sonnet 5.5 with no lab change — the same mechanism by which the 2.1.280 pin
  picked up Opus 5.5. **ADR-0061 observation, recorded, NOT changed here:**
  the bundle's own native-1M gate is "the resolved model's catalog entry
  carries `context.native_1m` AND the connection is first-party
  (`api.anthropic.com` / no `ANTHROPIC_BASE_URL`)" — no `[1m]` suffix involved
  (the suffix path is separate and keyed on `supports_1m_suffix`, which the
  Opus entries carry and the Sonnet entries do not). Sonnet 5.5's entry is
  `context:{window:1e6,native_1m:!0,…}`, so a lab `sonnet` spawn on a
  first-party login runs with a **1M** window while `contextWindows`
  (`chat.go`) pins `sonnet` at 200K, over-reporting the header meter's
  occupancy 5×. Sonnet 5's entry carried the same flags on 2.1.280 (Sonnet 5
  launched "with a native 1M-token context window"), so this is a standing
  ADR-0061 denominator question rather than drift introduced by this pin —
  filed as a follow-up issue, not folded into the bump. bundle.
- **§3/§3a: no drift, no new keys.** `claude auth status --json` on 2.1.284
  emits exactly the 2.1.280 logged-in key set (`analyticsDisabled apiProvider
  authMethod configDirectory email loggedIn orgId orgName projectsDirectory
  subscriptionType`); the logged-out shape was not re-probed. `CLAUDE_CONFIG_DIR`
  is still honoured (both binaries wrote `.claude.json` under the override dir
  in both layouts). The live `authStatus`, `authLogout`, and
  `configDirResolution` tests passed on both. CLI/live.
- **§10 (slash commands): re-scraped, ONE pinned-row drift — `mcp`'s argHint
  — fixed in `commands.go`; name set unchanged.** See the 2.1.284 re-scrape
  subsection in §10. bundle.
- **§2/§4/§5/§9/§11/§12 static markers all present on 2.1.284** (counts
  2.1.280 → 2.1.284): `bridgeSessionId` 38 → 38, `cse_` 37 → 38,
  `hasTrustDialogAccepted` 9 → 9, `hasCompletedOnboarding` 13 → 13,
  `includeCoAuthoredBy` 11 → 11, `toolUseResult` 59 → 61, `PreToolUse`
  120 → 130, `PostToolUse` 95 → 97, `hook_event_name` 21 → 22,
  `CLAUDE_AFK_TIMEOUT_MS` 5 → 5, `afkTimeoutMs` 6 → 6, `ultracode` 51 → 56,
  the `"sessions"` registry key 8 → 8, and the §5 plan-feedback note marker
  ("Note: The user's next message may contain a correction") 1 → 1. bundle.
- **§11 (`CLAUDE_AFK_TIMEOUT_MS`): runs A and B re-driven on both binaries,
  both fire as written** — see the 2.1.284 re-probe note in §11. live (both).
- **Not re-driven, so not claimed:** the §12 *pending*-`tool_use` flush A/B,
  the §2 deep-link **capture** path, the §3b credential-refresh recipe (it
  rotates the host's real OAuth family), and the logged-out `auth status`
  shape. Their provenance below is unchanged.

**2.1.322 re-verification (2026-11-10; bundle extraction + CLI probes + the
live tmux recipe suite driven once per binary, the §11 run-A/B recipe and a
§2/§5 `/clear` probe once per binary).** Motivation: **a model**. 2.1.321
added Claude Fable 5.2 (`claude-fable-5-2`, 1M context) as the default
`fable` model, and the operator asked for lab sessions to reach it. 2.1.322 is
upstream `latest`; `stable` was 2.1.311 that day, which predates Fable 5.2,
so `latest` was the only build that delivers the model. The window also
carries more permission-check fixes of the class the earlier bumps were taken
for. In 2.1.321, a read-only Bash command could run outside the sandbox
without a prompt, a Bash check could judge a write from the wrong folder, and
deny rules missed the file a `cp`/`mv` into a directory writes. Reachability
is the same conditional as before (lab ships no shell), so this is defense in
depth. Two default changes in the window are no-ops for lab: sessions now
start in auto mode when no permission mode is configured (lab pins
`--permission-mode auto`, §1), and saved Fable 5.1 picks migrate to `fable`
(lab persists the alias, never a dated id).

Checked against the sha256-verified 2.1.322 artifacts. The `linux-x64-musl`
artifact's digest was **re-derived** from the downloaded bytes:
`9bed6cfc5d2420b673a0b9fe41c71533a02904935cbc3b4cd110302d475fee6f`, matching
Anthropic's per-version `manifest.json` (build 2026-11-10, commit
`660928a5`). The outgoing 2.1.284 musl artifact (`1c5e4d74…`) was re-fetched
and re-derived the same way for the A/B. Both ran inside a lab instance (a
Debian dev image) with `PT_INTERP` rewritten to `/opt/lab/lib/ld-musl-x86_64.so.1`,
the musl loader the injected agent-tools image already mounts. That is the
same patchelf step `Containerfile.claude` performs, but done by `patchelf`
0.19.3 from PyPI, so the patched bytes differ from the image's. tmux came from
Debian trixie's `tmux_3.5a-3` package, sha256-verified against the archive
index, unpacked without root. The suite ran per the "inside a lab instance"
recipe in § Live re-verification. (The local `build.sh`/`smoke-test.sh` leg
was not run; the injection smoke is CI's PR leg, as the procedure states.)

- **§5/§6/§7/§8/§12 (non-remote arm): live, green on BOTH versions with
  identical verdicts for the seven established tests.** Zero skips;
  `askUserQuestionRecipe`, `exitPlanModeApproval`, both `exitPlanModeRows`
  rows, `authStatusParses`, `authLogout`, `configDirResolution` (both
  layouts) and `LiveTranscripts_resolutionShapes` pass on 2.1.284 and on
  2.1.322. live (both).
- **§7 HARNESS DRIFT FOUND AND FIXED (not a recipe drift):** the 2.1.322
  composer footer no longer shows "? for shortcuts", the rig's
  composer-ready marker since 2.1.198. 2.1.322 starts in auto mode and
  announces it ("Auto mode is now Claude Code's default permission mode"). Its
  footer reads `⏵⏵ auto mode on (shift+tab to cycle)` with no hint. The
  string is still in the bundle (8 hits on both), but it renders conditionally.
  The rig's `composerReady` now also accepts the `<mode> mode on` indicator
  that every footer carries (`manual mode on · ? for shortcuts` on 2.1.284).
  Production never scrapes the pane, so only the harness moved. live (both).
- **§7 "Chat about this" row — FIRST LIVE RUN (issue #58), two of four
  subtests FAIL on BOTH binaries.** `TestCompat_Live_chatAboutThisRow`:
  `form-chat-on-first-question` and `form-answer-then-chat-on-second-question`
  pass. `single-select` and `multi-select` time out ("the dialog never
  resolved within 90s") with the cursor still on row 1 on 2.1.284 and on
  2.1.322 alike. The single-select picker renders `1. Dog / 2. Cat / 3. Type
  something. / ── / 4. Chat about this`, so `chatRowOps`' row index (Down×3,
  Enter) matches the geometry. The cursor never moving points at keys dropped
  before a lone picker takes input (compare the 2.1.280 pre-first-key settle),
  not at a wrong row count. Not diagnosed here. The result is identical on
  the outgoing pin, so this is a pre-existing recipe gap, not drift from this
  bump, and is owed a follow-up issue. live (both).
- **§1: no drift in any flag or subcommand lab uses.** `--permission-mode`
  still accepts `acceptEdits, auto, bypassPermissions, manual, dontAsk, plan`.
  `--effort` still accepts `low|medium|high|xhigh|max`. `--model`,
  `--remote-control [name]` and `--settings <file-or-json>` are unchanged.
  `auth`, `auth login`, `auth logout` and `auth status` helps are
  byte-identical. The top-level `--help` diff 2.1.284 → 2.1.322 is wording plus
  three surface moves, none used by lab: `--client-data-url` is gone, a new
  `--desktop`, and `claude project` became a top-level `claude purge` (the
  `project` subcommand now only prints "`claude project purge` is now `claude
  purge`"). `attach`/`logs` accept a session name, `ultrareview` gained
  `--trust-workspace`, and `plugin` gained subcommands. CLI.
- **§1: the embedded model catalog moved `fable` → Fable 5.2 and `haiku` →
  Haiku 5.5.** `latest_per_family` went `{fable:"claude-fable-5-1",
  opus:"claude-opus-5-5", sonnet:"claude-sonnet-5-5", haiku:"claude-haiku-4-5"}`
  → `{fable:"claude-fable-5-2", opus:"claude-opus-5-5",
  sonnet:"claude-sonnet-5-5", haiku:"claude-haiku-5-5"}`. The first-party alias
  defaults agree (`fable:{default:"claude-fable-5-2"}`,
  `haiku:{default:"claude-haiku-5-5"}`; Bedrock/Vertex/Foundry keep
  `claude-haiku-4-5`). Haiku 5.5 arrived in 2.1.293 ("now the default Haiku
  model on the Anthropic API — 1M context"). Lab's `fable` and `haiku`
  options are alias-keyed, so both follow with no lab change, the same
  mechanism that gave `opus` Opus 5.5 on 2.1.280. Live confirmation: the
  2.1.322 `--model haiku` spawns' welcome header reads "Haiku 5.5" (2.1.284:
  "Haiku 4.5"). **ADR-0061 observation, recorded, NOT changed here:** both new
  entries are `context:{window:1e6,native_1m:!0,supports_1m_beta:!0}`. `fable`
  stays right at 1M in `contextWindows`. `haiku` is now **wrong**: a
  first-party `haiku` run gets a 1M window while the map pins 200K, so the
  header meter over-reports 5×. Unlike `sonnet` (#45, true since 2.1.280),
  **this pin introduces it**. It is the same denominator question #45 asks, so
  it rides with #45's decision rather than being split from it. The
  credential-refresh poke (§3b, `claude -p --model haiku ok`) now runs on
  Haiku 5.5, which costs nothing material. bundle + live.
- **§3/§3a: three additive auth-status keys, no drift.** `claude auth status
  --json` (logged in) gains `loginExpiresAt`, `planTier` and
  `storedClaudeAiLogin` over the 2.1.284 key set. All are ignored by lab
  (`ParseAuthStatus` reads by name). The live `authStatus`, `authLogout` and
  `configDirResolution` tests passed on both. CLI/live.
- **§2/§5: registry + `/clear` rotation unchanged.** A scratch `claude --model
  haiku` per binary was sampled every 0.4 s. On a plain turn the registry
  went `idle → busy → idle`. `/clear` rotated `sessionId` **0.62 s** after the
  keystroke on both binaries, `status` stayed `idle`, and the fresh
  `<sessionId>.jsonl` existed before the next message. An `AskUserQuestion`
  showed `waiting("input needed")`. The 2.1.322 registry adds one key,
  `asksForConvertedSkills`; `pidDomain` keeps the
  `linux:<machine-id>:pid:[<pidns inode>]` shape. The fresh 2.1.322 `/clear`
  transcript adds a `session-owner` line and rewords the
  `<local-command-caveat>` text. Its `system`/`local_command` line still
  carries `commandRun:{"command":"clear","args":""}`. Fed to
  `ParseTranscript`, it renders exactly one user "/clear" with state idle,
  as the 2.1.284 fixture does. The fixtures stay at 2.1.284. live (both).
- **§10 (slash commands): re-scraped, ONE pinned-row drift (`upgrade`'s
  description), fixed in `commands.go`.** See the 2.1.322 re-scrape
  subsection in §10. bundle.
- **§2/§4/§5/§9/§11/§12 static markers all present on 2.1.322.** These counts
  are raw-byte occurrences in the binary, a different method from the
  2.1.284 note's strings dump, so compare only within a column (2.1.284 →
  2.1.322): `bridgeSessionId` 133 → 144, `cse_` 46 → 62,
  `hasTrustDialogAccepted` 17 → 18, `hasCompletedOnboarding` 19 → 26,
  `includeCoAuthoredBy` 17 → 20, `toolUseResult` 158 → 259, `PreToolUse`
  240 → 352, `PostToolUse` 196 → 260, `hook_event_name` 104 → 144,
  `CLAUDE_AFK_TIMEOUT_MS` 5 → 6, `afkTimeoutMs` 13 → 20, `ultracode`
  167 → 239, the `"sessions"` registry key 8 → 39, and the §5 plan-feedback
  note marker 1 → 1. bundle.
- **§11 (`CLAUDE_AFK_TIMEOUT_MS`): runs A and B re-driven on both binaries,
  both fire as written.** See the 2.1.322 re-probe note in §11. live (both).
- **Not re-driven, so not claimed:** the §12 *pending*-`tool_use` flush A/B,
  the §2 deep-link **capture** path, the §3b credential-refresh recipe, the
  logged-out `auth status` shape, and the §2 permission-prompt
  (`waiting("permission prompt")`) and background-`Agent` registry legs. Their
  provenance below is unchanged.

**2.1.357 re-verification (2026-12-24; the live tmux recipe suite driven once
per binary, CLI probes on both, the live "/" menu read on 2.1.357, and the
§11 run-A/B recipe plus a §2/§5 `/clear` probe on 2.1.357 only).** Motivation:
**two models**. 2.1.354 added Claude Opus 5.6 (`claude-opus-5-6`) and Claude
Sonnet 5.6 (`claude-sonnet-5-6`), both 1M context, as the default `opus` and
`sonnet`. 2.1.357 is upstream `latest`; `stable` was 2.1.352 that day, which
predates both, so `latest` was the only build that delivers them. 2.1.355
through 2.1.357 are "Bug fixes and reliability improvements" only. The window
(30 releases) again carries permission-check fixes of the class earlier bumps
were taken for; 2.1.323 alone fixed an `rm` judged from the wrong folder, a
Bash check that missed part of a command, the sandbox switching off
mid-session, and Write/Edit reaching a path under a `Read` deny rule.

Checked against the sha256-verified 2.1.357 artifacts. The `linux-x64-musl`
artifact's digest was **re-derived** from the downloaded bytes:
`79b347f084dbcaa01eafc888531492a12e80177175ac2c6d47500f0d8fba0479`, matching
Anthropic's per-version `manifest.json` (build 2026-12-23, commit
`86501ec8`). The outgoing 2.1.322 musl artifact (`9bed6cfc…`) was re-fetched
and re-derived the same way for the A/B. Both ran inside a lab instance (a
Debian trixie dev image) with `PT_INTERP` rewritten to
`/opt/lab/lib/ld-musl-x86_64.so.1` by `patchelf` 0.19.3 from PyPI, and tmux
from Debian's `tmux_3.5a-3` package (with `libutempter0`), both sha256-verified
against the archive index and unpacked without root. The suite ran per the
"inside a lab instance" recipe in § Live re-verification. (The local
`build.sh`/`smoke-test.sh` leg was tried and could not run: the instance's
nested podman is refused the `docker.io/library/golang` base image,
"authentication required". The injection smoke is CI's PR leg, as the
procedure states.)

- **Live suite: 2.1.357 passes whole, zero skips; 2.1.322 fails exactly one
  subtest.** On both binaries `askUserQuestionRecipe`, `exitPlanModeApproval`,
  both `exitPlanModeRows` rows, all four `chatAboutThis` shapes,
  `flatPickers/single-select-free-text`, `authStatusParses`, `authLogout`,
  `configDirResolution` (both layouts) and `LiveTranscripts_resolutionShapes`
  pass. `flatPickers/multi-select-toggle-and-free-text` passes on 2.1.357 and
  **fails on 2.1.322**, stopped on that picker's "Review your answers" screen
  with "→ Onions, no anchovies" shown and nothing recorded — the pin that
  moved (§7). The suite was run with the fixes of this bump applied; the
  tests it added or rewrote are described in § Live re-verification. live
  (both).
- **§9 DRIFT FOUND AND FIXED — sessions start in Code Mode.** A 2.1.357
  session spawned in the probing config dir **without** lab's settings file
  ran in Code Mode unasked: asked to run one shell command, it called a
  `REPL` tool (`await $`echo hello-probe`.text()`), and its transcript carried
  `repl-mode` lines (`replMode:true`) and an assistant line flagged
  `isVirtual:true` holding the underlying `Bash` `tool_use`. Every session
  spawned **with** `CLAUDE_CODE_EXPERIMENTAL_CODE_MODE="0"` in the settings
  `env` block — the whole suite and the §11 runs — showed none of those.
  `Setup` now writes the variable on every run (§9). The changelog describes
  Code Mode as an opt-in (2.1.323), and the probing account had not opted in.
  live (2.1.357).
- **§5 BUG FOUND AND FIXED — a request echo overwrote a dialog's
  resolution.** `api-request-blob` records echo `tool_result` blocks without
  `toolUseResult`; on 2.1.357 one can follow the real user event (captured in
  the `exitPlanModeRows` reject run), and the first pass of `foldTranscript`
  let it win, so plan approvals and rejections rendered Dismissed. In the
  2.1.322 runs the echo always came first (five of five transcripts that had
  one). First pass restricted to `user` events (§5). live (both) + unit.
- **§7 DRIFT FOUND AND FIXED — no review screen behind a single multi-select
  question.** See §7; `DialogKeystrokes` drops the trailing review `Enter`
  for that shape. Forms keep the review step
  (`askUserQuestionRecipe` passes on both). live (both).
- **§7 DRIFT, DECIDED — "Chat about this" is one `Escape`.** The picker's own
  row was removed in 2.1.339 (0 occurrences of the string in the 2.1.357
  binary, 3 lines in 2.1.322). By maintainer decision the action is now a
  single `Escape`, which declines the whole dialog on both binaries
  (`toolDenialKind:"user-rejected"`; claude stops and waits). This reverses
  PR #60; the hazard it reintroduces (Escape is also the interrupt key) is
  recorded in §7. live (both).
- **§7 the 2026-11-10 flat-picker failure was the rig.** The old row test
  waited only for the question text, which the prompt itself quotes; see
  § Live re-verification. harness.
- **§10: twelve pinned rows moved (eleven texts, one rename), read from the
  live "/" menu.** See the 2.1.357 subsection in §10, which also records the
  new method (the binary is compiled ahead of time since 2.1.339 and the old
  extraction finds nothing) and three menu-vs-table differences left
  unchanged. menu (2.1.357), spot-checked against the 2.1.322 menu.
- **§10 OBSERVATION, NOT CHANGED — four chat-safe rows open a panel.**
  `/usage`, `/status`, `/export` and `/release-notes` (`/changelog` on
  2.1.357) each replace the composer with a panel that stays until `Escape`,
  on 2.1.322 and on 2.1.357 alike (2.1.322 footers: "Esc to cancel", and for
  the release list "Enter to confirm · Esc to cancel"; 2.1.357 `/status`:
  "←/→ to switch · esc to close"). Under §10's own curation rule that is
  `ChatSafe=false`, so those four flags are **stale** — and were on the
  outgoing pin, so this is not drift from this bump. Sent from lab's
  composer, each strands the TUI in a panel lab cannot see or close.
  `/context` still prints inline. Left as is here; **owed a follow-up
  issue**. live (both).
- **§1: no drift in any flag or subcommand lab uses.** `--permission-mode`
  still accepts `acceptEdits, auto, bypassPermissions, manual, dontAsk, plan`;
  `--effort` still accepts `low|medium|high|xhigh|max`; `--model`,
  `--remote-control [name]` and `--settings <file-or-json>` are unchanged. The
  top-level flag set gained only `--allow-account-switch`. `auth logout`'s
  help is byte-identical; `auth`, `auth login` and `auth status` differ in
  wording only. Three behavior notes are recorded in §1, none changing lab:
  `--permission-mode auto` starts in Manual when auto mode is unavailable
  (2.1.323), `sonnet` and `haiku` are 1M upstream against 200K in
  `contextWindows` (#45), and a spawn without `--effort` starts at medium
  (2.1.354). CLI + changelog.
- **§1: `opus` → Opus 5.6, `sonnet` → Sonnet 5.6.** Welcome headers of
  2.1.357 spawns: `opus[1m]` "Opus 5.6", `sonnet` "Sonnet 5.6", `fable`
  "Fable 5.2", `haiku` "Haiku 5.5". On this account `/status` in a `haiku`
  session names `claude-sonnet-5-6` as its plan-mode model. The embedded
  catalog could not be dumped (no JS source in the binary any more), so the
  provider-specific defaults the earlier notes listed were not re-read. live.
- **§3/§3a: three additive auth-status keys, and a new §3a probe.** Logged
  in, `claude auth status --json` gains `consoleProfileSignInFirst`,
  `consoleProfileSignInOffered` and `storedLoginOrganizationUuid` over the
  2.1.322 key set; all ignored by lab (`ParseAuthStatus` reads by name).
  `claude config` is gone, so `TestCompat_Live_configDirResolution` probes
  with `auth status --json` (§3a). CLI/live (both).
- **§2/§5: registry status and `/clear` rotation unchanged (2.1.357 only).**
  In a scratch `claude --model haiku`, the registry read
  `waiting("input needed")` with an `AskUserQuestion` up and `idle` after it
  was answered. `/clear` had rotated `sessionId` by the first sample after
  the keystroke (under 0.2 s), `status` stayed `idle`, and the fresh
  `<sessionId>.jsonl` existed at once. Its `system`/`local_command` line
  still carries `commandRun:{"command":"clear","args":""}` after the
  `<local-command-caveat>` and `<command-name>/clear` user lines; the file
  also has a `derived-from` line the 2.1.322 one did not list. The fixtures
  stay at 2.1.284. live (2.1.357).
- **§11 (`CLAUDE_AFK_TIMEOUT_MS`): runs A and B re-driven on 2.1.357, both
  fire as written** beside the new Code Mode key — see the 2.1.357 re-probe
  note in §11. live (2.1.357).
- **Static markers: not comparable any more.** The raw-byte counts the
  earlier notes tracked collapse on the ahead-of-time build (line counts
  2.1.322 → 2.1.357: `toolUseResult` 92 → 4, `CLAUDE_AFK_TIMEOUT_MS` 6 → 1,
  `api-request-blob` 7 → 2), because each string now appears about once in a
  constant table instead of at every use in the source. Presence can still
  be checked; counts carry no signal. Every coupling they stood in for was
  driven live above instead. bundle.
- **Not re-driven, so not claimed:** the `--remote-control` arm (every spawn
  here was no-remote; the §12 *pending*-`tool_use` flush A/B and the §2
  deep-link **capture** path with it), the §3b credential-refresh recipe (it
  rotates the host's real OAuth family), the §8 interrupt (an `Escape` at a
  *working* session — only the `Escape`-at-a-picker half was driven), the
  logged-out `auth status` shape beyond the §3a probe's output, and the §2
  permission-prompt and background-`Agent` registry legs. Their provenance
  below is unchanged.
- **Follow-ups owed, none changed here:** (1) the four stale chat-safe flags
  above; (2) the "Chat about this" wording — the dock tooltip
  (`QuestionDock.tsx`) and `docs/agents/provider-authoring.md` still say the
  agent "asks what you want to know", and after a decline it asks nothing
  (§7).

Provenance legend:

- **live** — observed on the installed Claude Code 2.1.198 during the M3
  probe.
- **fixture** — pinned by a captured fixture/spec from an earlier version
  (or from v0 behavior) and asserted by tests; re-verify live when a
  Claude Code upgrade misbehaves.
- **schema extraction** — read out of the installed 2.1.198 CLI bundle's
  embedded settings schema (key names, types, and descriptions verbatim);
  stronger than a fixture (it is the shipped binary's own contract) but
  not observed end to end in a live flow.

## 1. Spawn argv (`--remote-control` — optional since issue #163) — live (2.1.198; no-remote arm live 2.1.206); flags re-probed on 2.1.221 + 2.1.265 (2026-09-09) + 2.1.280 (2026-09-23) + 2.1.284 (2026-09-29) + 2.1.322 (2026-11-10) + 2.1.357 (2026-12-24)

```
{claude} [--remote-control <session>] --permission-mode auto [--model M] [--effort E]
```

- **`--remote-control` is a lab-gated knob since issue #163 (default OFF), no
  longer a hardcoded constant of the spawn.** The flag is a pure ADD-ON: it
  attaches the claude.ai bridge and nothing else in this document depends on
  it — except one behavior, the pending-`tool_use` flush, which *reverses*
  when it is absent. The full A/B evidence, and the four couplings lab
  re-verified without the flag (process lifecycle, hooks/spool, transcript,
  deep-link capture), are §12. live (2.1.206).
- `--remote-control [name]` exists on 2.1.198; the session name is an
  *optional argument to the flag* (matches v0 usage). live.
- `--permission-mode <mode>` exists. live.
- **`auto` is the mode whose classifier 2.1.221 fixed a bypass in — the
  reason this pin was taken.** 2.1.221: *"Fixed a Bash tool permission-check
  bypass where zsh could execute hidden commands in `[[ ]]` regex
  conditionals; affected commands now prompt for permission."* Reachability is
  **conditional**, written down here so the next sweep does not re-derive it:
  lab always spawns `--permission-mode auto` and lab's runs are *unattended*,
  so that classifier is the only guard and nobody is watching it — but **the
  shell is not lab's to choose**. `grep -rn zsh` over this repo returns zero
  hits, and the agent-tools image (`containers/agent-tools/Containerfile.claude`)
  is `FROM scratch`: the `claude` binary, `labctl`, and a musl loader, with no
  shell at all. The session shell comes from the operator-supplied dev image
  (`--container-image`, `internal/config/config.go:174`), which lab does not
  pin. So on a bash-only dev image the specific bypass is **not reachable**; on
  a dev image shipping zsh as the session shell it **is**, with a blast radius
  of one container instance and its mounted worktree. Defense in depth worth
  taking — not an incident. The companion 2.1.221 fix (PowerShell permission
  checks mishandling quote characters in paths on Windows) cannot reach lab at
  all: lab spawns Linux containers only.
- The `--permission-mode` value rename `default` → `manual` (a 2.1.220-era
  change) does not touch lab: lab pins `auto`, whose name did not move.
- **`--permission-mode auto` can now start in Manual (2.1.323).** *"Fixed
  `--permission-mode auto` or a settings `defaultMode: auto` starting in a
  mode that could allow more when auto mode was unavailable. It now starts in
  Manual mode, which asks first."* For lab that turns a silent widening into
  a stall: an unattended run on an account or model where auto mode is
  unavailable would sit on the first permission prompt, which the registry
  reports as `waiting("permission prompt")` (§2) and lab shows as
  `needs_input`. Recorded from the changelog; not reproduced (auto mode was
  available on the probing account, and every 2.1.357 spawn showed `⏵⏵ auto
  mode on`).
- `--remote-control-session-name-prefix <prefix>` (default: hostname) is
  new since v0 — unused by lab, noted for the future.
- **`--model` values are alias-keyed against claude's embedded catalog**, so a
  family default moving upstream reaches lab with no change: `opus` → Opus 5.5
  since 2.1.280, `sonnet` → Sonnet 5.5 since 2.1.284 (see the 2.1.284 note),
  and on 2.1.322 `fable` → Fable 5.2 and `haiku` → Haiku 5.5 (see the 2.1.322
  note). The ADR-0061 context-window map (`chat.go` `contextWindows`) does NOT
  follow aliases. It pins `sonnet` at 200K while the Sonnet 5/5.5 catalog
  entries are `native_1m` on a first-party connection (the 2.1.284 note, #45).
  Since 2.1.322 it also pins `haiku` at 200K while Haiku 5.5 is `native_1m`.
  This is a standing denominator question, not a pin break. On 2.1.357 `opus`
  → Opus 5.6 and `sonnet` → Sonnet 5.6 (2.1.354: both "1M context"), so
  `sonnet` and `haiku` are both 1M upstream while the map says 200K — the same
  #45 question, unchanged here. One observation for that decision: `/context`
  in a 2.1.357 `haiku` session reads "35.6k/400k tokens" with "Auto-compact
  window: auto (400k tokens)", so upstream's own meter divides by the
  auto-compact window, not the raw 1M.
- **No `--effort` means medium (2.1.354).** *"Changed effort to start at
  medium on Opus 5.6 and Sonnet 5.6: a level or auto-compact window you saved
  for Opus 5.5 or Sonnet 5.5 doesn't carry over."* Every 2.1.357 spawn
  without `--effort` showed "with medium effort" in its welcome header
  (`opus[1m]`, `sonnet`, `fable` and `haiku`). A lab run that passes
  `--effort` is unaffected; one that passes none gets medium.
- Flag order model-then-effort is lab's own pinned M3 constant (v0
  appended effort-then-model; claude accepts both orders). Snapshot test:
  `TestCompat_SpawnArgvSnapshot`.
- The builder takes a `provider.SpawnSpec` (issue #19 / ADR-0021), so a new
  provider spawn option never churns the argv signature. `spec.Options` is
  applied provider-side: `ultracode` (the AFK-only multi-agent keyword)
  prepends a **lab-owned directive** to a *non-empty* seed prompt — it is
  claude's own prompt-trigger keyword (renamed from "workflow" in v2.1.186),
  NOT a CLI flag/env/settings field, so this is prompt injection, not argv.
  The directive wording is OURS and freely tunable — **not** a pinned Claude
  coupling; the snapshot (`TestCompat_SpawnArgvUltracodeSnapshot`) guards only
  that the builder still prepends it as one trailing positional.

## 2. Deep-link registry (`~/.claude/sessions/<pid>.json`) — live (2.1.198); status live (2.1.284, 2026-10-09); status + `/clear` rotation re-probed (2.1.322, 2026-11-10; 2.1.357, 2026-12-24)

- One file per live claude process; observed 2.1.198 shape captured in
  `testdata/registry-2.1.198.json` (pid/ids/timestamps anonymized, keys
  and value shapes verbatim). live.
- Fields lab reads: `pid` (int), `cwd` (absolute string, kernel-reported),
  `startedAt` (unix millis int64), `bridgeSessionId` (string), `sessionId`
  (the transcript stem, §5 — read since ADR-0016), since issue #79
  `status`, `waitingFor` and `statusUpdatedAt` (below), and since 2026-11-03
  `pidDomain` (the pid's namespace, container-namespace rule below). All
  other keys are ignored. live; parse pinned by `TestCompat_RegistryFixture_parses` (2.1.198
  shape) and `TestCompat_RegistryFixtures284_parse` (2.1.284 shape).
- **Session status (issue #79) — live 2.1.284, 2026-10-09.** One anonymized
  capture per observed status in `testdata/registry-{busy,idle,waiting,waiting-question,shell}-2.1.284.json`
  (pid/ids/paths/timestamps anonymized, keys and value shapes verbatim),
  sampled every ~0.5 s off a real no-remote 2.1.284 session (haiku) driven
  through a permission prompt, an `AskUserQuestion`, `/clear`, and background
  `Agent` launches. Full 2.1.284 key set: `pid`, `sessionId`, `cwd`,
  `startedAt`, `procStart`, `version`, `peerProtocol`, `peerFeatures`, `kind`,
  `entrypoint`, `pidDomain`, `messagingSocketPath`, `name`, `nameSource`,
  `nameSince`, `status`, `updatedAt`, `statusUpdatedAt`, `waitingFor` (no
  `bridgeSessionId` — the capture ran without `--remote-control`, §12).
  - `status` is CLI-maintained and rewritten on every transition. Observed
    values: `busy` — a query is loading **or** delegated agents are still
    active (a background `Agent` whose main turn already ended held `busy`
    for its whole ~100 s wait, no flicker, `idle` only after the
    task-notification turn finished; independently, a lab run's own entry
    stayed `busy` for 565 consecutive 1 s samples while its turn had ended
    with subagents pending); `waiting` — a prompt/dialog is on screen;
    `idle` — neither; and a fourth, **`shell`** — only a background Bash shell
    is still running (no turn, no agent). Sequences: permission prompt
    `busy → waiting → busy → idle`; `AskUserQuestion`
    `busy → waiting → busy → idle`; a background subagent's own permission
    prompt raised after the main turn ended opens a `waiting` window inside
    the `busy` wait.
  - The **very first** write at startup carries **no `status` key** (`idle`
    ~0.5 s later). The bundle's `working` key (query active) **never
    appeared** on 2.1.284.
  - `waitingFor` is **absent** (not null) unless `status` is `waiting`.
    Observed: `"permission prompt"` (a permission dialog — also when a
    background subagent raises it after the main turn ended) and
    `"input needed"` (the `AskUserQuestion` picker). The bundle names more
    (`"dialog open"`, `"worker request"`, `"sandbox request"`); lab treats the
    value as free display text and never branches on it.
  - `statusUpdatedAt` moves on **every** status write (including a busy→busy
    re-entry); `updatedAt` also moves on non-status edits (e.g. the `/clear`
    `sessionId` rotation, which leaves `statusUpdatedAt` untouched).
  - **Lab's consumption** (`registryStatus` → `Provider.ReadChat`, issue #79
    decision 1): (1) a spool or transcript-flushed pending dialog →
    `question`; (2) `waiting` → `needs_input` with `waitingFor` as
    `Chat.StateDetail`; (3) `busy` → `working`, **overriding** the fold;
    (4) `idle` → the transcript fold decides, the issue #159 pending-work
    hold kept — `idle` is never mapped straight to `needs_input` (it cannot
    tell "turn just ended" from "fresh session"); (5) unusable → the fold
    alone. **Unusable** = no live matching entry, `status` missing (the
    first write) or outside {`busy`, `waiting`, `idle`} — which includes
    `shell`: a background Bash (a dev server never exits) must not pin
    `working`, exactly the issue #159 rule that keeps background Bash out of
    the pending-work hold.
  - **No age bound** on `statusUpdatedAt`: the status is event-driven, not a
    heartbeat (an idle session legitimately keeps a minutes-old timestamp); a
    dead CLI is caught by the pid filter (same namespace only, below) and
    tmux liveness, never by a stale timestamp.
  - **Entry selection** = the very entry `LocateTranscript` uses
    (`registryEntryForDir`: cwd match, live (container-namespace rule below), newest `startedAt`, non-empty
    `sessionId`), so transcript and state always come from one session. Only
    the ACTIVE read consults it (`ReadSpec.Home` set); an ended run is
    transcript-only. `SpoolSig` digests every `*.json` under the sessions dir
    (mtime+size) so a status flip republishes while the transcript is
    byte-frozen.
  - 2.1.284 also writes a `<pid>.<sha256>.key` sibling (a peer-token secret)
    beside each entry. Lab reads `*.json` only and **never** opens it; pinned
    by the rig in `TestCompat_RegistryStatus_composesReadChat`, which plants a
    `.key` file whose JSON body would select a louder entry if read.
  - Composition pinned through the real `claudecode.New(...).ReadChat` by
    `TestCompat_RegistryStatus_composesReadChat` (busy over a working fold and
    over an assistant-text tail → working; the subagent sequence over
    `transcript-asyncagent-live-2.1.204.jsonl` — busy + hold → working, idle +
    hold → the fold's working, busy over the finished file → working, idle
    over it → needs_input; waiting → needs_input + `"permission prompt"`;
    waiting-question with no spool → needs_input + `"input needed"`; shell →
    the fold alone; the status-less first write → the fold).
  - **Container-namespace rule (fixed 2026-11-03; was "recorded, NOT fixed"
    from issue #79).** `pidDomain` (2.1.284+) names the pid namespace the
    entry's `pid` is valid in. Observed shape, live on 2.1.284:
    `linux:<machine-id>:pid:[<pidns inode>]` — the `pid:[…]` token is exactly
    `readlink /proc/self/ns/pid` of the writing process (host-runner entry:
    `linux:92c69de8…:pid:[4026531836]`, equal to the lab process's own;
    nested-container entry `sessions/9.json`: `linux:ea8e7833…:pid:[4026533686]`,
    the container's own `/etc/machine-id` and pid namespace). A container
    run's claude writes its in-container pid — 2 under `--init` (host
    `kthreadd`, so the old `kill -0` passed by accident), 9 or so under the
    nested-containers entry program (ADR-0086; no such host process, so the
    old check dropped the entry and the run read as an empty idle chat).
    **Lab's rule** (`entryAlive`, `deeplink.go`): compare the `pid:[…]`
    token only — never the machine-id half — against the lab process's own
    `/proc/self/ns/pid` (resolved once). Same namespace → `kill -0` as
    before (a SIGKILLed host predecessor's leftover still loses); another
    namespace, or `pidDomain` absent or unparsable (an older CLI) → live,
    the pid is never probed (a dead container CLI is caught by tmux liveness
    and `--rm` removing the HOME with its registry). If lab cannot read its
    own namespace link, every entry is probed as before. Lab does NOT
    translate container pids (`/proc/<pid>/status NSpid`, `podman exec`):
    the provider knows nothing about the container (ADR-0069/0053). Pinned
    by `TestEntryAlive_byPidDomain`, `TestBridgeURLForDir_foreignNamespace`
    and, through the real provider, `TestCompat_RegistryContainerEntry_selected`.
- `bridgeSessionId` arrives already `session_`-prefixed on 2.1.198 (live);
  the `cse_` → `session_` normalization is kept for tolerance (claude's
  own `toCompatSessionId`; transcripts carry the `cse_` spelling).
  fixture/v0. Pinned by `TestCompat_BridgeURLNormalization`.
- Deep link URL shape: `https://claude.ai/code/<bridgeSessionId>`. live.
- Generic fallback when capture misses: `https://claude.ai/code` (the
  claude.ai session picker) + a loud log (brief §11.2). lab-owned
  contract.
- History pin: claude stopped printing the remote-control deep link into
  the terminal between 2.1.156 and 2.1.170 — the pane-scrape source is
  dead; the registry is the only source. Registry files are removed on
  graceful exit only (SIGKILL leaves stale files ⇒ pid-alive where the
  namespace allows + newest-startedAt filtering).

## 3. Auth status + login flow — status live (2.1.198), URL shape fixture (2.1.150); status re-probed on 2.1.221 + 2.1.265 (2026-09-09) + 2.1.280 (2026-09-23) + 2.1.284 (2026-09-29) + 2.1.322 (2026-11-10) + 2.1.357 (2026-12-24)

- `claude auth status --json`: exits 0 when logged in on 2.1.198;
  top-level keys observed live: `apiProvider`, `authMethod`, `email`,
  `loggedIn`, `orgId`, `orgName`, `subscriptionType`. lab reads
  `loggedIn`, `email`, `authMethod`; everything else ignored. Shape
  fixture: `testdata/auth-status-2.1.198.json`; parse pinned by
  `TestCompat_AuthStatusFixture_parses`. Additive keys since: `analyticsDisabled`
  + (logged out) `projectsDirectory` on 2.1.265, and `configDirectory` (the
  resolved config dir, both states) on 2.1.280, none on 2.1.284 (logged-in
  key set identical to 2.1.280), and `loginExpiresAt`, `planTier` and
  `storedClaudeAiLogin` (logged in) on 2.1.322 — all ignored by lab. 2.1.280
  also leaves a `.claude.json.lock` beside `.claude.json` under the config dir.
- Stdout is parsed **regardless of exit code** — older claudes exit
  non-zero when logged out while still emitting `{"loggedIn":false}`,
  which is a definitive answer. fixture/v0 (2.1.198 not observed logged
  out during the probe).
- `claude auth login --claudeai` exists on 2.1.198 (`--claudeai` is the
  documented default; `--console`, `--sso`, `--email` also exist). live.
- OAuth authorize URL shape: served from **claude.com under a `/cai/`
  prefix** — `https://claude.com/cai/oauth/authorize?...`, NOT
  `claude.ai/oauth`. Captured live on claude **2.1.150**; not re-captured
  on 2.1.198 (needs a logged-out machine). fixture. Regex pin:
  `https://claude\.(?:com|ai)/\S*oauth/\S+` with trailing-punctuation trim
  cutset `.,;:!?'")>]` — `TestCompat_OAuthURLRegex_realAuthorizeLine`.
- Flow constants (v0-pinned, port-spec §5): captureTimeout 3s, loginTimeout
  20s, loginPoll 1s, authTTL 30s, bridgeTimeout 30s, poll cadence 200ms,
  login code cap 4096.

## 3a. Config-dir resolution (`CLAUDE_CONFIG_DIR`) — live (2.1.214 2026-07-22; 2.1.198 re-probed 2026-07-23; 2.1.220 + 2.1.221 + 2.1.265 + 2.1.280 + 2.1.284 + 2.1.322 re-probed; 2.1.322 + 2.1.357 re-probed 2026-12-24 with the new probe)

- `CLAUDE_CONFIG_DIR` outranks HOME for **all** claude state: with it set,
  `.claude.json`, `projects/` (transcripts), `backups/`, and the
  credentials file all land under `$CLAUDE_CONFIG_DIR`; HOME receives only
  `.cache`. Probed live with `claude config set theme dark` against fresh
  temp dirs (2.1.214 and 2.1.198 agree).
- **The probe is `claude auth status --json` since the 2.1.357 pin.** 2.1.357
  has no `config` subcommand: `claude config set theme dark` answers
  `"config" isn't a Claude Code command, so this would have started a
  session`, exits 0 and writes nothing, so the old probe would report a
  resolution failure that is not one. `auth status --json` creates
  `.claude.json` (and `backups/`) on the way, logged in or not, in the
  directory it resolved — under `$CLAUDE_CONFIG_DIR` and never under HOME, on
  2.1.322 and 2.1.357 alike, for both the plain and the nested
  `<home>/.claude` layout. Its output also names the directory outright
  (`configDirectory`, `projectsDirectory`), which the test logs but does not
  assert. (On 2.1.322 the old probe already printed "Not logged in · Please
  run /login" — `config` was no longer a real subcommand there either; the
  file landed as a side effect of start-up.)
- An **empty** value is **VERSION-DEPENDENT — never rely on it** (the
  regression behind the 2026-07-23 "chat never reaches the instance"
  outage). On 2.1.214 empty behaves as unset (full HOME fallback). On
  2.1.198 the resolution SPLITS: `.claude.json` falls back to HOME, but
  the **credentials** path joins the empty dir into a **relative**
  `./.credentials.json` (straced live: `openat(AT_FDCWD,
  ".credentials.json") = ENOENT`) — so a config-write probe looks fine
  while the CLI runs unauthenticated and answers every turn with "Not
  logged in".
- The set-form fact is load-bearing for per-run isolation (issue #202): the
  instance spawn inherits the lab server's environment through tmux, so a
  service-wide `CLAUDE_CONFIG_DIR` (which lab honors for the MASTER store —
  `claudecode.credentialsPath`) would silently point every instance's
  claude back at the master store. The injector therefore always pins
  `CLAUDE_CONFIG_DIR=<home>/.claude` in the spawn env
  (`claudecode/inject.go`) — an explicit per-run config dir with identical
  resolution on every probed version, and the same directory every adapter
  reader/writer (`globalConfigUnder`, `projectsDirUnder`,
  `registryDirUnder`, `instanceCredsUnder`) already resolves under. The
  seeded global config consequently lives at `<home>/.claude/.claude.json`,
  not the HOME-convention `<home>/.claude.json`. End-to-end verified
  2026-07-23 on 2.1.198: spawn → authenticated turn → transcript under
  `<home>/.claude/projects/`. Live re-verification:
  `TestCompat_Live_configDirResolution`.

## 3b. Non-interactive refresh trigger (`claude -p --model haiku`) — live (2026-07-24)

The credential-authority seam (issue #222) makes lab core the **single
refresher** per Anthropic OAuth grant. Per-run credential snapshots share one
refresh-token family, so an instance's own CLI self-refresh rotates that family
and invalidates the token held by the master store **and every sibling
snapshot** — logging the host out. Core therefore pokes the MASTER store on a
schedule and every instance is a pure consumer (`InjectCredentials`, §3). The
poke needs a way to make Claude Code refresh its own token **non-interactively**;
this section pins the recipe and the live evidence behind it. Implementation:
`claudecode.RefreshCredentials` (`internal/provider/claudecode/credauthority.go`),
pinned by the `TestRefreshCredentials_*` unit tests against a stubbed binary
(the live CLI is never run in tests).

- **The recipe.** `claude -p --model haiku <prompt>` — a real API call in **print
  mode** (`-p` = one-shot, no TTY) against the cheapest model:
  - **argv**: `-p`, `--model`, `haiku`, and a minimal prompt (`ok`);
  - **env**: `CLAUDE_CONFIG_DIR` **overridden** to the MASTER config dir
    (`claudecode.masterConfigDir`, the resolver `credentialsPath` derives from).
    The pin starts from `os.Environ()` and **filters any inherited value first** —
    the lab server's own env may carry a stray/instance `CLAUDE_CONFIG_DIR`, which
    outranks HOME for credential resolution (§3a), and the pin must **never be
    empty**;
  - **working dir**: the master config dir. The poke does **not** create it — an
    absent dir means the host never logged in, and the CLI's own failure surfaces
    as the returned error (callers gate the poke on `CredentialsSig("") != ""`).
  Stdout is discarded (only the on-disk rotation matters); stderr is captured for
  the failure message.

- **Live probe (2026-07-24, this host's installed Claude Code).** The master
  store's `expiresAt` was **forged 60 s into the past**, then
  `claude -p --model haiku` was run under the master `CLAUDE_CONFIG_DIR`. It
  **succeeded and rewrote the master store in place** — `.credentials.json` grew
  **509 → 945 bytes** with a fresh, valid token family. So a print-mode API call
  is a sufficient non-interactive refresh trigger. live.

- **The CLI reads credential state FROM DISK before refreshing.** It honored the
  **forged on-disk** `expiresAt` and refreshed even though the token was not
  actually expired server-side — the rotation fired because the file said
  near-expiry. This is exactly what lets lab drive the schedule by keeping the
  master file current: the CLI re-reads it each `-p` invocation and does not
  carry a contradicting in-memory expiry across separate processes. live.

- **A valid-token poke is a no-op.** Against a genuinely-valid `expiresAt` the
  same call is one trivial haiku round-trip and leaves the store byte-unchanged.
  So core pokes blindly on a schedule and learns whether anything rotated PURELY
  by comparing `CredentialsSig("")` before/after — `RefreshCredentials` never
  reports "did I rotate" (a no-op poke and a full family rotation are
  indistinguishable from its return; only the CLI knows expiry).

- **`claude auth status` does NOT rewrite a valid store (control), and is NOT the
  trigger.** A control `claude auth status --json` against a valid master store
  left `.credentials.json` byte-identical — status is a safe read (it is what §3's
  `AuthStatus` already runs). It was **not** tested against an expired store: the
  `-p` trigger above is confirmed, so whether status would also refresh is moot
  for this seam. fixture/control.

- **Rotation invalidates the PREVIOUS family within minutes — why core fans out
  immediately.** Once the poke rotates the master family, the old refresh token is
  invalidated server-side shortly after, so every still-running instance holding
  the pre-rotation snapshot is on borrowed time. Core therefore treats ANY master
  `CredentialsSig("")` change as an immediate fan-out trigger (re-inject the fresh
  family into live instances) rather than waiting for their next spawn.

- **The sig/adopt coupling — `.credentials.json` is the whole family file lab
  touches.** `CredentialsSig` stats (never parses) and `AdoptCredentials` copies
  exactly `.credentials.json` — the file OAuth rotation rewrites. `~/.claude.json`'s
  `oauthAccount` block (which `InjectCredentials` also mirrors, §3/§4) is account
  **metadata**, not token material: any auth change that matters — a re-login or a
  family rotation — rewrites `.credentials.json` too, so signing the family file
  alone catches every rotation while **excluding** incidental `.claude.json` churn
  (the folder-trust and onboarding writes of §4/§4a rewrite it on every spawn, and
  must not flap the sig or force needless fan-out/adopt). The sig is opaque
  (existence + mtime + size, the §9 `SpoolSig` shape); core compares it for
  EQUALITY only and never learns the path behind it.

When a Claude Code upgrade breaks this (the poke stops refreshing a near-expiry
store, or starts rotating a valid one on every call), re-verify with the
2026-07-24 recipe: forge the master `.credentials.json` `expiresAt` 60 s into the
past, run `CLAUDE_CONFIG_DIR=<master> claude -p --model haiku ok`, and confirm the
file is rewritten with a future `expiresAt`; then repeat against a valid store and
confirm it is left byte-identical. Then update the port, the tests, and this
section in one commit (issue #222).

## 4. Trust / attribution keys — folder trust live (2.1.198), MCP fixture (v0), attribution schema-extracted (2.1.198)

- Folder trust: `~/.claude.json` → `projects.<absolute worktree dir>.
  hasTrustDialogAccepted: true`. **live (2.1.198)** — the M3 acceptance
  smoke spawned a real claude in a freshly seeded worktree and it reached
  bridge-connected with no trust dialog, which is exactly the live
  re-verification this section previously flagged as open. Round-trip also
  pinned by `TestCompat_TrustKeys_roundtrip`.
- MCP approval: `<worktree>/.claude/settings.local.json` →
  `enableAllProjectMcpServers: true`. Claude does **not** read MCP
  approval from the `~/.claude.json` project entry (shipped v0 bug,
  regression-guarded in the same test). fixture/v0 — the smoke worktree
  had no project MCP servers to approve, so this specific key stays a
  fixture pin (not independently re-observed on 2.1.198).
- Both writes preserve unknown keys at every level and are atomic
  (tmpfile + fsync + rename); already-granted files are not rewritten. The
  smoke confirmed the write is additive and non-destructive against a real
  `~/.claude.json` carrying dozens of pre-existing project entries.
- Attribution/Co-Authored-By keys — **schema extraction (2.1.198)**,
  probed 2026-07-06 on this host's installed bundle
  (`claude-code-2.1.198` nix store path; `claude config list` no longer
  exists as a subcommand on 2.1.198, and the docs site was unreachable, so
  the pins come from the settings zod schema embedded in the CLI bundle —
  descriptions quoted verbatim below). Lab's incogni measure 1
  (`claudecode.SeedAttributionOff`) seeds all four keys into the worktree's
  `.claude/settings.local.json` (project-local settings override the user's
  `~/.claude/settings.json`):
  - `attribution.commit` (string): "Attribution text for git commits,
    including any trailers. Empty string hides attribution." Default:
    `Co-Authored-By: <model> <noreply@anthropic.com>`. Seeded `""`.
  - `attribution.pr` (string): "Attribution text for pull request
    descriptions. Empty string hides attribution." Default:
    `🤖 Generated with [Claude Code](…)`. Seeded `""`.
  - `attribution.sessionUrl` (bool): "Whether to append the claude.ai
    session link to commits and PRs created from web or Remote Control
    sessions (default: true). Set to false to omit the Claude-Session
    trailer and PR-body link." **Load-bearing for lab**: every lab session
    is a `--remote-control` session, so without this the `Claude-Session`
    trailer leaks a claude.ai link into every commit even with commit/pr
    blanked. Seeded `false`.
  - `includeCoAuthoredBy` (bool): the schema marks it "Deprecated: Use
    attribution instead", but the resolution logic in the bundle still
    honors it — attribution.commit/pr win when either is set; else
    `includeCoAuthoredBy === false` blanks both; else defaults apply.
    Seeded `false` as defense in depth (and for older claudes that predate
    the `attribution` object).
  Pinned by `TestCompat_AttributionKeys_seed`; the merge/idempotence
  contract by the `claudecode` attribution tests. Provenance:
  binary-schema extraction, not observed in a live commit flow — when a
  Claude Code upgrade misbehaves, verify by committing from an incogni
  worktree and inspecting `git log`.

  **Defense-in-depth matchers (measures 3+7) key on the EMAIL, not the
  model name.** The trailer default is `Co-Authored-By: <model>
  <noreply@anthropic.com>` — the model display name is variable (a rename
  from "Claude" to "Fable" already happened in this family), so both the
  agent-API body sanitizer (`internal/agentapi` `attributionLine`) and the
  pre-push guard (`internal/seeder` `hookMessagePatterns`) match a
  `<…@anthropic.com>` email in addition to a "Claude" display prefix. A
  measure-1 regression (Claude Code stops honoring the attribution keys)
  therefore still cannot leak an Anthropic-authored trailer through the
  other two layers.

## 4a. First-run onboarding key — live (2.1.198)

- First-run onboarding: `~/.claude.json` → top-level
  `hasCompletedOnboarding: true`. **Machine-global**, NOT keyed by dir —
  seeded into the global config alongside folder trust, in the one atomic
  pass `claudecode.seedGlobalConfig` already performed each spawn.
- **Why lab must seed it.** `claude auth login --claudeai` (§3) performs
  only the OAuth exchange; it does **not** complete onboarding. So on a
  genuinely fresh install — the one path the auth section notes was never
  exercised during the port ("2.1.198 not observed logged out") —
  `hasCompletedOnboarding` stays unset and the first interactive
  `--remote-control` spawn runs the onboarding wizard. lab drives that pane
  over the bridge with no human at the TUI, so it blocks forever: the
  composer never initializes, no session-registry entry / deep link is
  captured, and "open a project" hangs. Auth appears fine because the login
  subcommand is a separate non-interactive flow.
- **live (2.1.198), reproduced 2026-07-07.** A throwaway `HOME` launched
  through the same tmux/PTY path lab uses showed, as its *first* screen:
  `Welcome to Claude Code v2.1.198 / Let's get started. / Choose the text
  style that looks best with your terminal`. Seeding **only**
  `{"hasCompletedOnboarding": true}` into that HOME's `~/.claude.json`
  skipped the entire wizard — the next screen was the workspace-trust dialog
  (§4), which lab already seeds — confirming this single top-level flag is
  the whole-wizard gate.
- **`theme` is deliberately NOT seeded.** It reads `null` even on a fully
  onboarded host (four-digit `numStartups`), so it is not an independent
  gate; `hasCompletedOnboarding` alone suppresses the theme picker. Seeding
  a theme would pin a value claude does not require.
- The write preserves unknown keys and is atomic (tmpfile + fsync + rename);
  an already-onboarded config is not rewritten. Pinned by
  `TestCompat_OnboardingKey_seed`. Provenance: live first-screen
  reproduction — when a Claude Code upgrade regresses this, re-verify by
  pointing `HOME` at an empty dir and confirming `claude --remote-control`
  reaches the composer rather than a wizard.

## 5. Transcript location + JSONL schema — location live (2.1.198), schema fixture

The embedded chat (issue #7 / ADR-0016) reads claude's live session
transcript. Seven coupled facts, all in `internal/provider/claudecode`
(`chat.go`, `chat_types.go`), pinned by `TestCompat_SlugForDir`,
`TestCompat_TranscriptFixture_maps`, `TestCompat_RegistryFixture_hasSessionID`,
and (2.1.284, issue #79) `TestCompat_TranscriptClear284_rendersOnce` +
`TestCompat_ClearRotation_missingTranscript`:

- **Transcript path**: `~/.claude/projects/<cwd-slug>/<sessionId>.jsonl`.
  The `sessionId` is read from the **same** registry file the deep link
  comes from (`~/.claude/sessions/<pid>.json`, §2) — formerly one of the
  ignored keys, now a fifth field on `RegistryEntry`. Located by the same
  newest-live-cwd-match as the deep link (`registryEntryForDir` since issue
  #79, formerly `sessionIDForDir` — the same entry the §2 status is read
  from), so the chat
  reuses the proven capture pattern. live (2.1.198): the directories claude
  created under `~/.claude/projects` during the M3 probe matched the slug
  rule exactly.
- **cwd slug**: every byte of the absolute worktree path that is not an
  ASCII letter or digit becomes `-`. A `/.` boundary therefore doubles
  (`/home/x/.local` → `-home-x--local`). `SlugForDir`; pinned against the
  real observed directory names. live.
- **JSONL event grammar**: one event per line; the fields lab maps are a
  small subset (`type`, `subtype`, `content`, `timestamp`, `isMeta`,
  `isApiErrorMessage`, `uuid`/`parentUuid` + `commandRun` (the 2.1.284
  local-command record, below — issue #79), `message.{role,content}` where content is a
  string or a `[]block` of `text|thinking|tool_use|tool_result`, and
  `message.usage` on assistant events — the context meter, next bullet). A
  failed tool is flagged by `is_error` **on the `tool_result` block itself**
  (its `content` is most often a plain string) — verified against live 2.x
  transcripts; an `is_error` on an inner content item is tolerated as a
  secondary signal. Every other key is ignored. Captured shape:
  `testdata/transcript-2.1.198.jsonl` (ids/paths anonymized, field names +
  value shapes verbatim). Mapped to the universal schema
  (`text|tool|dialog|lifecycle`) by `ParseTranscript`. fixture (assembled
  from real 2.1.198 line shapes; re-verify live when an upgrade
  misbehaves).
- **Assistant `usage` object (context-occupancy meter) — live shape
  2.1.198–2.1.206.** Each assistant event's `message.usage` is the turn's token
  accounting, a sibling of `role`/`content`/`model`:
  `{"input_tokens":9,"cache_creation_input_tokens":7374,"cache_read_input_tokens":19409,"output_tokens":353,"server_tool_use":{…},…}`.
  Since issue #243 / ADR-0061 lab reads the **three prompt-side counts only**
  (`tUsage`) and sums them into the meter's
  `Used = input_tokens + cache_read_input_tokens + cache_creation_input_tokens`
  of the **latest** assistant line with a positive usage; `output_tokens` and
  `server_tool_use` are deliberately NOT counted (Used is what the next request
  carries back, not this turn's output), and the `<synthetic>` API-error line
  carries no `usage` so it never contributes. `Limit` comes from an
  adapter-private model→window map keyed on the spawn-time catalog value
  (`opus` 200K, `opus[1m]` 1M, `sonnet` 200K, `fable` 1M, `haiku` 200K —
  explicit entries, no name heuristic); an unknown model hides the meter.
  `chat_types.go` (`tUsage` / `tMessage.Usage`), `chat.go` (`foldTranscript`
  capture + `ReadChat` window lookup). fixture (usage objects present on the
  assistant events of every `testdata/transcript-*-live-*.jsonl`).
- **Non-conversational user text (isMeta + local-command echo)**: two kinds
  of `user`-role text are UI breadcrumbs, not turns. (1) `isMeta:true`
  injected context — dropped entirely. (2) A **local slash-command echo** and
  its output, which carry **no** isMeta flag: a `user` message whose (trimmed)
  string content begins with `<command-name>`, `<command-message>`, or
  `<command-args>` — the breadcrumb Claude Code writes when the operator runs
  a local command (`/clear`, `/rewind`, `/help`, …) — and the command's
  captured output, `<local-command-stdout>`. Ground truth (live, 2.1.198,
  2026-07-08): content is a plain string like
  `"<command-name>/clear</command-name>\n  <command-message>clear</command-message>\n  <command-args></command-args>"`;
  tag order varies and there is leading whitespace, so classification is a
  trimmed **prefix** match and extraction is by tag (`commandEcho`), never by
  position.

  **Rendering (issue #51 decision 2, reversing half of issue #45).** The echo
  maps to a **visible user text message** carrying the command line — the
  `<command-name>` body plus the `<command-args>` body when non-empty (e.g.
  `/clear`, `/foo bar baz`); a sent slash command is real conversational
  context and renders as plain user text, no schema change. A non-empty
  (trimmed) `<local-command-stdout>` maps to a follow-up **lifecycle** message
  with the (truncated) output; an empty one is dropped. An echo with no
  extractable command name renders nothing (degrades to issue #45's drop).
  History: issue #45 dropped both lines entirely; only the rendering half is
  reversed here.

  **State neutrality is load-bearing and UNCHANGED (issue #45, kept by #51):**
  echoes never touch the state fold (`lastKey`). `/clear`/`/rewind` rotate
  to a fresh transcript whose only tail is this echo (with no following
  assistant turn, ever); counted as an ordinary `user:text` it would derive
  `working` forever. Under the then-current ADR-0022 morph that lockout was
  the issue #45 stuck-composer root cause — a false `working` locked the
  composer into the pulsing Interrupt with no Send. Since ADR-0029 (issue
  #61) the composer no longer reads `working` at all, so a false `working`
  now costs only the state badge; state neutrality still matters for that
  badge (and any future needs-you cue) to stay honest, even though it no
  longer gates Send, Clear, or Interrupt. Rendered-but-excluded, the fresh
  transcript still has no trailing *turn* → the idle default; a tail
  echo after real turns keeps the pre-echo state. A genuine plain-text
  reply is unchanged — it still derives `working`, now surfaced only via
  the state badge rather than the retired Send→Interrupt morph. Some
  commands (`/triage`) *do* invoke the model; the brief window before
  their first token reads prior-state/idle rather than `working` and
  self-corrects within one poll — no per-command special-casing. fixture
  (the echo + output lines in `transcript-2.1.198.jsonl` map to the `/help`
  text + stdout lifecycle pair, `TestCompat_TranscriptFixture_maps`;
  the state edges in `TestCompat_TranscriptEcho_stateNeutral` and
  `claudecode.TestParseTranscript_commandEchoNeverDrivesState`).

  **2.1.284: the output moved to a `system`/`local_command` event (issue #79,
  live 2026-10-09).** A local command now writes the user `<command-name>`
  echo (unchanged, still parsed by `commandEcho`) followed by
  `{"type":"system","subtype":"local_command","content":"<local-command-stdout>…</local-command-stdout>","commandRun":{"command":"clear","args":""},"parentUuid":<the echo's uuid>,"uuid":…,"level":"info","isMeta":false,…}`
  — `commandRun.command` carries NO slash; the output rides in top-level
  `content`, no longer in a user line. Lab renders it in `foldTranscript`'s
  `system` case, state-neutral exactly like the user echo (never touches
  `lastKey`): a non-empty trimmed `<local-command-stdout>` body → a
  (truncated) lifecycle message; the command line (`"/" + command` [+
  `" " + args`]) → a user text message **only when** the event's
  `parentUuid` does not name a user echo that already rendered it — so
  `/clear` reads as exactly one `/clear` line, and a command whose only trace
  is the system event still shows. A non-object `commandRun` never drops the
  line (decoded lazily). Pinned by `TestCompat_TranscriptClear284_rendersOnce`
  (the live 5-line capture `testdata/transcript-clear-live-2.1.284.jsonl`)
  and `claudecode.TestParseTranscript_localCommandSystemEcho_{clearSequence,lone}`.
- **Read-through only**: the transcript file is the source of truth; lab
  persists only `runs.transcript_path` (captured async by cwd-match, the
  `deep_link_url` pattern) so ended runs stay readable while claude retains
  the file. A vanished file on an ENDED read is `provider.ErrTranscriptGone`
  → the UI's "transcript no longer available" state; on an ACTIVE read a
  missing file is the fresh post-`/clear` identity not yet written (rotation
  bullet below, issue #79) — an empty idle chat, never an error.
- **Flush-on-resolve (pending dialogs are invisible live)**: a pending
  `AskUserQuestion` / `ExitPlanMode` `tool_use` is **not** written to the JSONL
  while it is pending; the `tool_use` **and** its `tool_result` are flushed
  together, retroactively (original timestamps), only when the dialog resolves.
  live (2.1.198, 2026-07-07): a question sat pending in the TUI for minutes
  while the transcript stayed byte-frozen at the user-prompt line. **But the
  file is NOT guaranteed byte-frozen during the pending window** — live
  (2.1.198, 2026-07-10, grill transcript d4be520a): a message queued while the
  picker was up (composer/claude.ai) appended `queue-operation` + `attachment`
  entries mid-window. Consequences: the transcript is not a live source for a
  pending dialog — see §9, which captures it from a PreToolUse hook instead —
  and transcript mtime must never be used to judge a dialog spool stale (that
  heuristic hid a genuinely pending dialog after a queued message; the spool's
  own `session_id` is the staleness key, §9). The transcript-scan dialog path
  (an unanswered `tool_use` in §5) stays as a fallback for a Claude Code that
  flushes pending `tool_use` — **and since issue #163 that fallback is no
  longer hypothetical: flush-on-resolve is a `--remote-control` behavior.** A
  session spawned WITHOUT the flag writes the pending `tool_use` to the JSONL
  immediately (live A/B, 2.1.206, 2026-07-14), so the transcript-scan path is
  the LIVE dialog source for every non-remote run and the spool overlay
  self-suppresses there. Everything in this bullet above describes the remote
  arm; see §12.
- **Dialog resolution shapes (`toolUseResult` / `toolDenialKind`) + the 60s
  afkTimeout — live (2.1.198, 2026-07-08, the issue #51 verification runs;
  full transcripts in `testdata/transcript-{askuserquestion,exitplanmode,multiselect-timeout}-live-2.1.198.jsonl`,
  captured on this host in a scratch dir, ids/paths verbatim).** The user
  event that carries a dialog tool's `tool_result` block also carries
  top-level resolution ground truth lab's verification backstop reads
  (`tItem.ToolUseResult`/`ToolDenialKind`, `dialogintent.go`) — and, since
  issue #56, the same ground truth derives the answered dialog's `Outcome`
  for history display (`dialogoutcome.go`: a resolved dialog stays a dialog
  message carrying its recorded answer, never a demoted tool chip):
  - **Answered `AskUserQuestion`**: `toolUseResult` is an OBJECT
    `{"questions":[…input echo…],"answers":{"<question text>":"<label>" |
    "<l1, l2>"},"annotations":{}}` — multi-select labels comma+space-joined in
    row order, an Other/free-text answer recorded **verbatim** (live:
    `"Favorite pet?":"Ferret"`). The `tool_result` content string is the
    human form (`Your questions have been answered: "<q>"="<label>", …`).
  - **Declined**: `toolUseResult` is the plain STRING `"User rejected tool
    use"` with `toolDenialKind:"user-rejected"` and `is_error:true` on the
    `tool_result` block.
  - **60s unattended timeout (afkTimeout)**: a picker left undriven resolves
    ITSELF after 60s — content `"No response after 60s — the user may be away
    from keyboard. Proceed using your best judgment…"`, `toolUseResult`
    `{"questions":[…],"answers":{},"annotations":{},"afkTimeoutMs":60000}`,
    NOT an error (claude proceeds). Consequences: a pending dialog can vanish
    on its own (the answer-time tool_id re-read already turns a late answer
    into a 409); the backstop treats `afkTimeoutMs` + a recorded intent as
    "lab's answer did not land" (warn) — with no intent there is nothing to
    verify (silent). The 60s is only the env-tunable DEFAULT
    (`CLAUDE_AFK_TIMEOUT_MS`), lab defeats it for manual runs, and the
    message text + `afkTimeoutMs` echo the effective value — never match
    "after 60s" (§11).
  - **`ExitPlanMode` approved**: `toolUseResult` is an OBJECT
    `{"plan":"…","isAgent":…,"filePath":"…","planWasEdited":…}`; content
    starts `"User has approved your plan."`.
  - **`ExitPlanMode` rejected with feedback**: `toolUseResult` is the STRING
    `"Error: The user doesn't want to proceed with this tool use. … To tell
    you how to proceed, the user said:\n<feedback>"` with
    `toolDenialKind:"user-rejected"` — the typed feedback rides inside the
    denial string. **The string may continue PAST the feedback** (live
    2026-09-23 on both 2.1.265 and 2.1.280, via the §7 row-2 recipe test): claude
    appends a fixed boilerplate note — `\n\nNote: The user's next message may
    contain a correction or preference. Pay close attention — if they explain
    what went wrong or how they'd prefer you to work, consider saving that to
    memory for future sessions.` — session-state gated (the 2026-09-09 by-hand
    drive on the same 2.1.265 binary saw the feedback bare). `planOutcome` cuts
    it at its pinned opening (`planFeedbackNoteMarker`) so `Outcome.Feedback`
    stays the operator's text; the backstop's substring match was already
    tolerant of it.

  **Post-resolve verification backstop (issue #51 decision 3).** AnswerDialog
  records the intended answer in-memory (per tool_use_id, bounded at 100,
  oldest-evicted); `Provider.ReadChat` — NOT the pure `ParseTranscript`,
  which compat fixtures drive — compares the recorded resolution against the
  intent and emits a lifecycle message with `Error=true` immediately after the
  tool result on a mismatch (wrong label, a denial lab did not intend, an
  afkTimeout after lab answered). Matches verify silently and clear the
  intent; a mismatch warning re-emits deterministically per parse while the
  intent exists. **Restart caveat (accepted, advisory-only):** intents are
  in-memory, so after a lab restart the warning disappears from subsequent
  parses (later seqs shift down one). Pinned by the `TestBackstop_*` tests in
  `claudecode` and `TestCompat_LiveTranscripts_resolutionShapes`.

  **Only a `user` event resolves a dialog — the `api-request-blob` echo does
  not (LIVE BUG FOUND AND FIXED, 2026-12-24, 2.1.357).** The transcript also
  carries request records: `api-request-blob` lines (keys `type`, `hash`,
  `sessionId`, `message`) whose `message` echoes a request message — role
  `user` or `system` — **including its `tool_result` blocks**, but with no
  top-level `toolUseResult` / `toolDenialKind`. `foldTranscript`'s first pass
  took the resolution of a dialog from ANY line carrying a matching
  `tool_result` block, last one wins. On 2.1.357 the echo can follow the real
  user event (captured: a plan rejection's user event on one line, its echo
  two lines later), so the empty echo overwrote the recorded resolution and
  an approved or rejected plan rendered **Dismissed**. On 2.1.322 the records
  exist too but were seen only ahead of the user event, which is why nothing
  surfaced there. The first pass now skips every line whose `type` is not
  `user`; the second pass already ignored these records (its type switch
  drops everything but `user`/`assistant`/`system`/`queue-operation`/
  `attachment`). Pinned in both orders by
  `TestParseTranscript_requestBlobEchoNeverResolvesADialog`. The other
  bookkeeping records in a 2.1.357 transcript (`api-request`, `api-request-shape`,
  `api-request-route`, `data-flow-records`, `tools-used`, `atis-latch`,
  `session-owner`) carry no `message` and fall through the same default. The
  2.1.357 user event that resolves a dialog also gained additive top-level
  keys lab does not read (`permissionDecision`, `userFeedback`,
  `feedbackTyped`, `holdsPersonsWords`, `promptId`).
- **Rotation on `/clear` and `/rewind` (the sessionId → transcript file
  rotates; lab follows by effect)**: `/clear` calls `setConversationId(newUUID)`
  → a brand-new `<newSessionId>.jsonl`; the old file is left intact and
  `claude --resume`-able (refs: anthropics/claude-code#37451, #3046). `/rewind`,
  and a clear run out-of-band inside claude.ai, rotate the same way. Because lab
  pins each run to a single `runs.transcript_path`, it must **re-point** that
  value: for an ACTIVE run `internal/chat`'s tailer and every `Read` re-ask
  `LocateTranscript` each tick and adopt a **different, non-empty** result
  (`locateActive`), keyed off the observable *effect* — the located file
  changing — so lab core never parses any agent's clear command. `LocateTranscript`
  re-resolves to the current sessionId because `~/.claude/sessions/<pid>.json`'s
  `sessionId` updates promptly on `/clear` (live-verified 2.1.198, 2026-07-08).
  An ENDED run never re-locates (successor-safety, above). Two consequences lab
  handles: (1) the messages response carries `transcript_id` (a stable hash of
  the path) the SPA keys a stream reset on — the fresh transcript restarts `seq`
  at 1; (2) a pre-rotation **dialog spool** does not self-heal (its `tool_use_id`
  is absent from the new file), so `PendingDialog` also treats a spool older than
  the current transcript as stale (§9). `/compact` keeps the **same** sessionId
  and appends to the same file, so it is **unaffected** (issue #34).

  **2.1.284 `/clear` sequence + the rotation rule (issue #79 decision 5, live
  2026-10-09).** The registry's `sessionId` rotates **at clear time** —
  within ~250 ms of the Enter, before any next message — with `status`
  staying `idle` (`statusUpdatedAt` unchanged, `updatedAt` moved; §2), so no
  SessionStart hook is needed. On that capture the NEW transcript existed at
  once with five lines: `mode`, `file-history-snapshot`, an `isMeta` user
  `<local-command-caveat>` line, the user `<command-name>/clear</command-name>`
  echo, and the `system`/`local_command` event (empty stdout, `parentUuid` →
  the echo) — `testdata/transcript-clear-live-2.1.284.jsonl`; the OLD
  transcript got a single `cost-state` line appended. The diagnosed field case
  saw the fresh file **not exist** until the next message, so lab tolerates
  both: **`sessionId` rotates at clear time; the fresh transcript may not
  exist yet — `LocateTranscript` returns the computed path regardless (no
  `os.Stat` gate any more; the old gate kept core on the old file, whose
  assistant-text tail read `needs_input`), an ACTIVE read
  (`RuntimeDir`/`Home` set) of a missing file is an empty idle chat, an ENDED
  read is `ErrTranscriptGone`.** Pinned by
  `TestCompat_ClearRotation_missingTranscript` (rotation → fresh path →
  active idle-empty / ended ErrTranscriptGone) and
  `TestCompat_TranscriptClear284_rendersOnce` (the 5 lines + registry idle →
  idle, one `/clear`).
- **Async background tasks (Agent/Workflow) + task-notification delivery —
  live (2.1.206, 2026-07-13; wild-verified 2.1.198/2.1.204; issue #159).**
  Claude Code runs background work whose completion re-invokes the model, so
  an assistant turn ending while such work pends must NOT read as the
  operator's turn — a needs_input (and its push) there is spurious. Two
  structural marker families, both mined from real transcripts across three
  CLI versions (markers identical; only the delivery form varies, by session
  state, never by version):

  - **Add markers** — the top-level `toolUseResult` of the user event carrying
    the launch's `tool_result` block. `status == "async_launched"` is the ONE
    add gate; never parse the tool_result's prose text ("Async agent
    launched…"). An async Agent launch carries `agentId` (17-hex, `a…`) plus
    `isAsync:true`; a Workflow launch (always async in the transcript)
    carries `taskId` (9-base36, `w…`), `taskType:"local_workflow"`, and NO
    `isAsync` — and the id its notifications reference is `taskId`, **never
    the `wf_…` `runId`** (that appears only inside result/diagnostics prose).
    The same gate excludes by construction: a SYNCHRONOUS Agent call
    (`status:"completed"` + `totalDurationMs`/`totalTokens` — resolved
    in-turn, nothing pending), background Bash (`run_in_background:true` →
    `toolUseResult` carries `backgroundTaskId` and NO `status`), and Monitor
    (`{taskId,timeoutMs}`, NO `status`). **Bash must never hold**: a dev
    server never exits, so admitting `backgroundTaskId` would pin `working`
    forever and suppress every needs-you push — the exact inversion of the
    hold's purpose. (Bash and Monitor completions still arrive as
    task-notifications; ids never added are ignored for free.)
  - **Remove markers** — three carriers of one `<task-notification>` payload;
    a payload removes its `<task-id>` only when a non-empty `<status>` tag
    accompanies it (`completed|failed|killed` all observed, ANY value
    terminal). Carrier 1: `queue-operation` events carry the payload in
    top-level `content` — every notification writes an `enqueue` first (the
    earliest signal), then a `dequeue` (between-turns path) or `remove`
    (mid-turn path) repeats the same content, handled identically (the
    operation field is deliberately not read; a payload-less dequeue is
    skipped). Carrier 2: between turns the payload becomes a STANDALONE user
    message — `message.content` a plain string prefixed `<task-notification>`,
    `origin.kind:"task-notification"`, `promptSource:"system"`, NO `isMeta`
    (classified by trimmed prefix, exactly like the command echoes above; it
    still renders as a visible user text message). Carrier 3: mid-turn it
    rides an `attachment` event — `attachment.type:"queued_command"`,
    `commandMode:"task-notification"`, payload in `attachment.prompt`; other
    attachment types/commandModes stay ignored and state-neutral. A
    status-less payload is a Monitor interim `<event>` and must NOT remove.
    Duplicates per id are REAL: SendMessage to a stopped agent resumes it in
    the background (its result's `resumedAgentId` re-adds the id; the
    re-notification's `<tool-use-id>` is the SendMessage's own, so tie by
    `<task-id>`), and Monitor notifies per event. TaskStop removes via its
    `input.task_id` (belt-and-braces with the `killed` notification it also
    triggers) — and that killed enqueue can precede the TaskStop line in FILE
    order (line order ≠ causal order around queue-operations), so removal is
    order-tolerant set-delete, never an error.
  - **Lab's consumption** (`foldTranscript` pending set → `deriveState`,
    issue #159): while the set is non-empty, an assistant-text tail derives
    `working`, not `needs_input` — only that one edge is softened; an API
    error stays needs_input unconditionally (errors surface past pending
    work). Every carrier also sets a working-deriving lastKey — an enqueued
    or delivered notification means the CLI is about to re-invoke the model,
    the same "(about to be) working" philosophy user:text encodes — closing
    the needs_input micro-window between enqueue and delivery. Break-through
    stays STRUCTURED-ONLY: a live spool dialog (§9) or the registry's
    `waiting` status (§2 — the blocked marker's successor since issue #79),
    via `ReadChat`'s layered overlay, outranks the hold, so a waiting
    permission prompt or question never hides behind "working on background
    tasks". The registry's `busy` likewise covers the hold's blind spots (it
    stays `busy` for the whole background-agent wait, §2); under `idle` the
    hold still decides.
  - **Provenance + canary.** Captured fixtures — field names, key sets, ids,
    and event order verbatim, long values elided:
    `transcript-asyncagent-live-2.1.204.jsonl` (wild, mined from a real
    2.1.204 session), `transcript-asyncworkflow-live-2.1.206.jsonl` (live
    probe, 2026-07-13) and `transcript-asyncbash-live-2.1.206.jsonl` (wild
    2.1.206, 2026-07-12). In the workflow and bash files ONE turn-end
    assistant text line is hand-added right after the launch result for the
    state assertion (marker lines verbatim) — in both captures the work
    completed mid-turn, before any turn-ending text, so the verbatim order
    alone could not show the hold/no-hold edge; the agent file is fully
    verbatim. Probe: `TestCompat_AsyncTaskFixtures` (the agent hold, the
    workflow taskId hold + enqueue release, the Bash no-hold exclusion, and
    carrier 2's rendered user message); the full state matrix is unit-pinned
    by `claudecode`'s `TestParseTranscript_pendingWork*` with inline lines
    distilled from the same mining. **When a Claude Code upgrade renames
    `async_launched`, moves `agentId`/`taskId`, or reshapes any carrier,
    these fixtures and tests are the FIRST thing to re-verify live** — the
    failure mode is silent (a stuck `working` badge with suppressed pushes,
    or the spurious turn-end pushes returning), so re-capture a launch +
    notification roundtrip, then update the port, the fixtures, the tests,
    and this section in one commit.

## 6. Reply send-keys — live (2.1.198, 2026-07-08)

A mid-session reply is a **bracketed paste** of the text followed by a
separate `Enter` (`Provider.Reply`, `internal/tmuxx` `PasteText` +
`SendNamedKeys`). Bracketed paste (`tmux load-buffer` + `paste-buffer -p`)
means embedded newlines insert lines in the composer instead of submitting
turn-by-turn — the argv-only stance (§1) covers the *initial* prompt only;
mid-session replies are exempt (issue #7 decision 4). A mid-turn agent
queues the reply in its own TUI. Control characters other than tab/newline
are rejected before the paste (`validateReply`) so a stray escape cannot
break out of the composer. The send mechanism is exercised hermetically
(`internal/tmuxx/integration_test.go`, real tmux private socket); the
claude-side "queue while mid-turn" behavior is re-verified live on upgrades.

**Paste→Enter pacing (LIVE 2026-07-08, 2.1.198):** the submitting `Enter` is
paced by the same `keyDelay` gap as the dialog recipes (§7). An `Enter` sent
in the same instant as a **multi-line** paste races the composer's paste
processing and is dropped — observed end to end: a ~600-char 7-line paste
with an immediate `Enter` sat unsubmitted in the composer indefinitely, while
the same paste with a settling gap submits reliably (found by
`TestCompat_Live_askUserQuestionRecipe`; short replies never hit the window
because it scales with paste size).

**UI surfacing (ADR-0029, superseding ADR-0022):** this Reply path is
surfaced **at all times** — the composer's Send is never gated on `working`
(ADR-0022's Send↔Interrupt morph is reversed). While the agent is mid-turn
the SPA still POSTs the reply immediately via the same `replyRun` path,
and the paste rides Claude Code's own TUI queue exactly as before — the
send-keys recipe above is unchanged. The UI shows **no queue affordance**:
no optimistic echo, no "queued" hint — the reply becomes visible only
when the transcript reflects it.

## 7. Dialog keystroke recipes — live (2.1.198, 2026-07-08; multi-select re-driven 2026-07-09; whole suite re-driven live on 2.1.220, 2.1.221, 2.1.265, 2.1.280, 2.1.284 AND 2.1.322; plan picker → 3 rows 2026-09-09; every plan row + the pre-first-key settle 2026-09-23; every row re-driven 2026-09-29 + 2026-11-10; "Chat about this" row first driven 2026-11-10 — flat pickers FAIL; 2.1.357, 2026-12-24: the row is gone and the action is one Escape, a single multi-select question lost its review screen, flat pickers driven)

An interactive dialog is an **unanswered** `tool_use` in the transcript (or,
live, the §9 spool — one mapper, two sources) for a recognised tool. Option
buttons are built from the structured tool input plus **write-side pinned
constants** for rows the TUI synthesizes (issue #51 decision 3): the
free-text row and the whole plan picker are pinned like the keystroke
recipes themselves — the never-scrape rule is untouched, nothing reads the
pane. Every row model and key semantics below was **driven live on 2.1.198
on 2026-07-08** (the ADR-0020 process, real tmux, lab's spawn shape for the
plan run); that session found **three live bugs in the previously shipped
recipes** (the wrapping normalize-climb, the type-first Other row, and the
multi-select Submit row — the reply paste-race in §6 was a fourth defect that
same session found), all fixed and pinned below. A **2026-07-09 live session
re-drove the multi-select picker** end to end (five committed rounds) after
the field report "multi-select submit does nothing": it found the batched-walk
key-burst drop (universal rule below) and captured the free-text row's
paste-fills-and-checks behavior, replacing the previous "Other untoggleable in
multi-select" policy. Recipe snapshots: `TestCompat_DialogKeystrokes*`; the
`Up/Down/Space/Enter` key names are standard tmux `send-keys` arguments.

**Universal recipe rules.**

- **No normalize-to-top climb — downward-only walk (LIVE BUG FIXED,
  2026-07-08)**: the recipes navigate purely DOWN from the picker's top row.
  The first cut (and the pre-#51 single-select recipe) opened every picker
  with an `Up × N` climb to "normalise the cursor to the top", assuming Up
  **clamps**. Driving the real pickers disproved both halves: **(1) Up
  WRAPS** — one Up from the top option jumps to the LAST option, and on the
  review screen from "Submit answers" to "Cancel", so a climb lands on the
  wrong row (and on the review screen would silently **cancel the whole
  form**); **(2)** every freshly-presented picker already starts on row 0,
  and lab always answers a fresh picker in one `AnswerDialog` shot, so there
  is nothing to normalise. No climb, no per-shape trailing-synth-row
  constants. If a future version stops opening at the top, the §5 backstop
  catches the mismatch.
- **Settle before the FIRST key (LIVE DRIFT FOUND AND FIXED, 2026-09-23,
  2.1.280)**: `Provider.AnswerDialog` now sleeps `settleDelay`
  (`defaultDialogSettleDelay` = 500ms) between the picker being presented and
  the first op of the recipe. On 2.1.280 an Enter sent the instant the plan
  picker appeared was **dropped** — the picker stayed up, cursor still on row
  0, and no `tool_use` ever resolved — in 4 of 5 unpaced drives (the recipe
  test's row-0 `[Enter]`), while the outgoing 2.1.265 accepted the same
  immediate Enter in 3 of 3. Navigation was not affected: an immediate Down
  was honoured every time (the row-2 recipe `Down,Down,type,Enter` and the
  AskUserQuestion `Down,Enter` passed on 2.1.280 unpaced), so only a one-key
  recipe — the bare committing Enter of index 0 — was exposed. Measured:
  300ms and 1000ms before the first key each resolved 6 of 6 drives; 500ms is
  pinned with margin. The settle applies uniformly (the recipe is blind to
  which key is first) and honours context cancellation like `keyDelay`
  (`TestAnswerDialog_settleRespectsCancel`). In production an operator's
  click arrives seconds after the picker, so the exposure was the AFK/
  programmatic path and the live gate itself; the gate now runs the pinned
  settle. Re-verify on upgrades — a version that widens the window shows up
  as row 0 failing while rows 1–2 pass.
- **Inter-keystroke pacing (live, 2026-07-07/-08)**: `Provider.AnswerDialog`
  sleeps `keyDelay` (`defaultDialogKeyDelay` = 250ms) between ops, and
  `Provider.Reply` sleeps the same gap between the paste and the submitting
  `Enter` (§6). Unpaced, the committing `Enter` intermittently raced ahead of
  the `Down` navigation over the remote-control bridge and selected the wrong
  row; 0ms was flaky, 150ms+ reliable. Re-verify on upgrades.
- **One named key per op — never batch a walk (LIVE BUG FIXED,
  2026-07-09)**: the picker DROPS a burst of key names delivered in one
  `send-keys` call. Driven live: `send-keys Down Down Down Down` (one call)
  moved the cursor **zero rows**, after which the recipe's Enters merely
  toggled the top row and the dialog hung pending forever — the field-reported
  "multi-select submit does nothing" root cause; the same walk as four
  separate keyDelay-paced calls navigated correctly on every round. (A
  two-key burst landed on one occasion, so the drop threshold is
  burst-size/timing dependent — the pinned rule is therefore *never* batch.)
  Every recipe emits one named key per op so the pacing above applies
  between every key; `SendNamedKeys` keeps its variadic signature, recipes
  just never hand it a multi-key walk.
- **Answer validation is strict at the door** (issue #51): a misencoded
  answer returns `provider.ErrInvalidReply` (400) or
  `ErrDialogNotAnswerable` (409) before any key plays — blind keystrokes
  built from a misread answer are exactly the desync the §5 backstop exists
  to catch, and failing fast beats warning after. (This also tightened the
  pre-#51 flat path: stray `other_text` on a non-free-text row is now
  rejected instead of silently dropped.)

**Single-select `AskUserQuestion` picker** (whether flat or one question of a
multi-question form). Row model (live):

```
☐ Pet                      ← header chip tab bar
Favorite pet?
❯ 1. Dog                   (description on the next line)
  2. Cat
  3. Type something.       ← free-text row, ALWAYS present (modeled as "Other", IsOther)
```

- Through 2.1.322 a divider and a fourth row, `4. Chat about this`, followed
  the free-text row. 2.1.339 removed it ("Removed option previews and the
  "Chat about this" row from Claude's questions in the terminal"); the 2.1.357
  picker ends on the free-text row, which now reads "Type something else", and
  its footer is `↑/↓ to navigate · … · esc to cancel`.
- lab models the listed options **plus** the free-text row in `Options`; its
  stable label is **"Other"** while the 2.1.198 TUI renders **"Type
  something."** — a deliberate, documented divergence: the label is lab UI
  vocabulary, and the recipe navigates by **index**, so only the row's
  existence/position couple to claude.
- Recipe: `[Down×idx][Enter]` (no climb — see the universal rules). `Enter`
  on an option row selects it and resolves a single-question single-select
  form immediately (**no review step**).
- **Other/free-text rows — LIVE BUG FIXED (2026-07-08)**: the correct recipe
  is `[Down×idx][PasteText][Enter]` — **type first**. The text fills
  the row inline ("3. Ferret"), then `Enter` submits; the recorded answer is
  the text verbatim. The previously shipped `[…][Enter][PasteText][Enter]`
  was wrong on 2.1.198: **`Enter` on the empty "Type something." row DECLINES
  the whole dialog** (recorded `toolUseResult:"User rejected tool use"`,
  `toolDenialKind:"user-rejected"`). The same type-first path drives the plan
  feedback row. Driven live on a FLAT picker for the first time on 2026-12-24
  (`TestCompat_Live_flatPickers/single-select-free-text`: index 2, "Ferret"
  recorded verbatim).

**Multi-select picker** (`multiSelect:true`, flat or in a form) — in a form
the tab bar gains a "✔ Submit" tab. Row model (live):

```
Which toppings?
❯ 1. [ ] Olives
  2. [ ] Onions
  3. [ ] Type something    ← free-text row: pasting text FILLS + CHECKS it
     Submit                ← UNNUMBERED, navigable row BELOW "Type something"
```

- Navigation row order: options… (incl. the free-text row), Submit. (Through
  2.1.322 a `4. Chat about this` row followed Submit; removed in 2.1.339.)
  The Submit row's 0-based navigation index = len(modeled rows),
  so the commit walks `Down × (len(modeled rows) − cursor)` onto it — one
  Down per op (universal rule above).
- Recipe: `[Down/Space walk toggling each selected row][optional: Down-walk
  onto the free-text row, PasteText][Down onto Submit][Enter]`, then — in a
  multi-question form only — the review step (below). Selected indices are
  validated (in-range, no duplicates, ascending walk, never the free-text
  row's index — its text IS its toggle, riding `other_text`).
- **A SINGLE multi-select question no longer has a review screen (LIVE DRIFT
  FOUND AND FIXED, 2026-12-24, 2.1.357)**: the Submit-row `Enter` resolves the
  dialog. Through 2.1.322 the same question ended on "Review your answers"
  and the recipe sent one more `Enter`; on 2.1.357 that trailing `Enter`
  would land in the composer. `DialogKeystrokes` now returns `multiSelectOps`
  without `reviewOps` for a flat multi-select (`TestCompat_DialogKeystrokes`).
  Driven live by `TestCompat_Live_flatPickers/multi-select-toggle-and-free-text`
  (toggle Onions, paste "no anchovies", Submit — recorded as that segment
  set). On 2.1.322 the new recipe stops on the review screen and the dialog
  stays open, which is why that subtest fails there; the upstream changelog
  does not mention the change.
- **LIVE BUG FIXED (2026-07-08)**: the previously shipped recipe confirmed
  with a bare `Enter` after the Space walk — but **`Enter` on an option row
  TOGGLES exactly like Space** (observed: it flipped the last selection OFF,
  Cherry `[✔]`→`[ ]`) and never commits. Commit = navigate onto the Submit
  row, `Enter` there.
- **Free-text row IN a multi-select — captured (LIVE, 2026-07-09)**:
  bracketed-pasting text onto the "Type something" row **fills the row and
  checks it in one move** (`4. [✔] no anchovies`) — supported through
  `other_text` since then (previously rejected as an uncaptured path).
  Hazards, both live-observed: **(1) no Space toggle first** — on this row
  Space TYPES a literal space into the field (a Space-then-type round
  recorded `" extra cheese"`, leading space and all — the checkbox state
  follows the field being non-empty); **(2) single-line only** — a newline
  inside/after the pasted text lands in the recorded answer as a literal
  `\r` (probe recorded `"no anchovies\r"` from a trailing newline), so
  `other_text` is validated single-line at the door.
- **Recorded answer shape (live)**: the chosen labels joined `", "` in
  TOGGLE order — not option order (2026-07-08: Apple then Cherry recorded
  `"Cherry, Apple"`) — with a filled free-text row riding as one more
  segment (2026-07-09: toggle Onions + paste "no anchovies" recorded
  `"Onions, no anchovies"`; intent verification compares segment multisets,
  see `sameAnswer`).

**Multi-question forms (N ≥ 2)** — tab bar `←  ☐ Q1hdr  ☐ Q2hdr  ✔ Submit  →`
(headers render as chips, ☐ → ☒ as answered). Mapped to `Dialog{Kind:
question, Prompt: "<N> questions", Questions: […]}` with per-question
options (+ the Other row each) — answerable since issue #51 (previously a
render-degraded deep-link hint). Sequencing (live): questions present one
picker at a time; **committing a question auto-advances** to the next
picker, so the recipe is simply the per-question recipes concatenated in
question order — no transition keys (keyDelay pacing still applies) — then
the review step. Answers are **positional** (`answers[i]` answers
`Questions[i]`; `POST /runs/{id}/answer` carries them in `answers`).

**Review step** — present for **N ≥ 2 questions**. Through 2.1.322 a single
multiSelect question had it too; on 2.1.357 it does not (see the multi-select
picker above). (Live-driven for N=2; a multi-question form of ONLY
single-select questions was not separately driven — its review step is
derived from the tab model, flagged honestly here, and the §5 backstop
catches drift.) Screen (live):

```
Review your answers
 ● Which color do you prefer?  → Red
Ready to submit your answers?
❯ 1. Submit answers
  2. Cancel
```

Two rows, cursor **defaults to "Submit answers"** (row 0); recipe: `[Enter]`
(a bare commit — no climb). **LIVE BUG FIXED (2026-07-08)**: the first cut
sent `[Up][Enter]` to "normalise", but **Up WRAPS** from "Submit answers" to
"Cancel", so `[Up][Enter]` silently **cancelled the whole form** (discarding
every answer; the model then re-asked). Enter alone commits.

**`ExitPlanMode` (plan approval)** — answerable since issue #51 (previously
plan text + deep-link hint; ADR-0016's free-text-reply description and issue
#17's lock-only stance are both superseded). `Kind=plan`, Prompt = the
(truncated) plan markdown, Options = **three rows pinned 1:1 by INDEX** with
the live picker:

```
Claude has written up a plan and is ready to execute. Would you like to proceed?
❯ 1. Yes, auto-accept edits          (row 0 TUI text VARIES with session state)
  2. Yes, manually approve edits
  3. Tell Claude what to change        ← free-text row (Enter declines; type-then-Enter rejects with feedback) (IsOther)
```

- **THE PICKER LOST A ROW (re-verified live 2026-09-09 on BOTH 2.1.221 and
  2.1.265).** Through the 2.1.198 pin the picker showed a fourth row, "No,
  refine with Ultraplan on Claude Code on the web", between "manually approve"
  and the free-text row. Ultraplan was removed upstream at 2.1.222, and under
  lab's default **no-remote** spawn the web row was already absent on the
  outgoing 2.1.221 too — so this drift predated the 2.1.265 bump and went
  unseen because the live recipe test only ever drives index 0 (Enter, valid on
  any row count). The picker is now exactly three rows on both binaries.
- **Why the fourth row must never be re-pinned**: with four options lab's
  IsOther "Reject with feedback" sat at index 3, and its `[Down×3][…]` recipe
  **WRAPS** (Up/Down wrap — universal rule above) past the three real rows back
  onto row 0, silently **approving** the plan. The 4-row model shipped that
  reject→approve inversion latent on 2.1.221; the 3-row model removes it.
- **Labels are lab's, not the TUI's**: the `DialogOption` labels lab surfaces
  are its OWN operator-facing wording — `Approve — auto-accept edits`,
  `Approve — review each edit`, `Reject with feedback` — NOT a mirror of the
  TUI text. Live runs showed **row 0's TUI label vary with session state**
  ("Yes, and use auto mode" → "Yes, auto-accept edits"; the bundle builds the
  set from the permission mode + auto-mode state). Mirroring that drifting text
  would desync the SPA's rendered buttons run to run; the recipe couples only
  to the **index**, and the stable semantic is what matters: **indexes 0–1
  approve, index 2 is the free-text feedback row**. The §5 backstop
  (approve-vs-denial, never label) catches a genuine index-order change.
- **No review screen** — Enter on the chosen row resolves the plan directly.
- Recipe: `[Down×idx][Enter]` (no climb); index 2 (IsOther) takes the
  type-first free-text path (`[Down×2][PasteText][Enter]`) and rejects the plan
  with the typed feedback. Indexes 0–1 approve, index 2 rejects. Driven end to
  end 2026-09-09 on both binaries: index 0 (Enter) and index 1 (Down,Enter)
  recorded the plan object; index 2 (Down,Down,"tighten the tests",Enter)
  recorded the rejection carrying that feedback verbatim, identical on both.
- Recorded outcomes (§5): approved → content "User has approved your plan…",
  `toolUseResult` object; rejected via the free-text row → the denial string
  with the feedback after "the user said:\n" (Enter on the empty row records a
  bare "User rejected tool use", so the recipe requires feedback text on it).

**Chat about this** (issue #58) — the dock's "talk about this question
first" action. **Since the 2.1.357 pin it is ONE `Escape`** (maintainer
decision, reversing PR #60), on every question shape:

```
single question:      [Escape]
multi-question form:  [Escape]      (the earlier answers are validated, not played)
```

It is one more answer shape of `POST /runs/{id}/answer`
(`DialogAnswer.Chat` / `QuestionAnswer.Chat`), built by `DialogKeystrokes`
(`chatOps`) and played like any answer, behind the same pre-first-key settle
(snapshot `TestCompat_ChatAboutThisKeystrokes`).

- **Why it changed.** Through 2.1.322 every question picker ended in its own
  "Chat about this" row, and PR #60 made the action a downward walk onto that
  row (`chatRowOps`), after entering the operator's earlier answers on a form.
  2.1.339 removed the row, so on 2.1.357 there is nothing to walk onto: by
  the wrap rule above the old walk runs one row past the end and wraps onto
  row 0, where its `Enter` picks or toggles the first option (derived, not
  driven). The maintainer chose the `Escape` over dropping the action.
- **What the `Escape` does (LIVE, 2026-12-24, 2.1.357)** —
  `TestCompat_Live_chatAboutThis`, four shapes (a single-select question, a
  multi-select question, the two-question form with the chat on its first
  question, and the same form with the second option picked on the first
  question and the chat on the second). On all four it **declines the whole
  dialog**: the `tool_result` is the rejection text ("The user doesn't want
  to proceed with this tool use. … STOP what you are doing and wait for the
  user to tell you how to proceed."), `is_error:true`, with top-level
  `toolUseResult:"User rejected tool use"` and
  `toolDenialKind:"user-rejected"`, followed by a user text line
  `[Request interrupted by user for tool use]`. The pane shows "Declined to
  answer Claude's questions:" with every question listed, and claude **stops
  and waits** at the composer. `ReadChat` renders the dialog `Dismissed`, and
  no backstop warning is emitted.
- **A form's earlier answers are not played.** The `Escape` declines the form
  from whichever question is showing, so entering answers first would only
  have them discarded. They are still **validated** — a chat entry behind a
  bad answer fails at the door and plays nothing — and then dropped. What
  this loses against PR #60's recipe: claude is no longer told which question
  the operator wanted to talk about or what they had already decided; the
  operator says so in their reply.
- **The same result on 2.1.322.** The suite's four shapes pass on the
  outgoing binary too, so the `Escape` does not depend on the row being gone.
- **Wire shape (unchanged).** Single-question dialog: `{tool_id, chat: true}`
  with no answer field. Multi-question dialog: `answers` holds the answers to
  the questions before the chat, in order, and ends with one `{chat: true}`
  entry — so it is shorter than the question list unless the chat is on the
  last question. Validation is at the door, before any key: a chat entry
  carries no `index`/`selected`/`other_text`; nothing may follow it; the
  top-level `chat` is not accepted on a form; every earlier entry must be a
  valid answer to its question (all `ErrInvalidReply`); and only an
  answerable dialog of kind question accepts it (a plan review is
  `ErrDialogNotAnswerable` — there an `Escape` would reject the plan). The
  dock keeps the action off until every earlier question has an answer. The
  recipe runs inside one `AnswerDialog` call under the chat service's
  per-session lock, behind the same live tool_id re-read as any answer.
- **Backstop.** A chat answer records its own intent: no answer may be
  recorded for the chat question or any later one. A decline, an absent or
  unreadable result and an empty answers map all verify silently
  (`TestBackstop_chatAboutThis_dismissedWithoutWarning`); a recorded answer
  warns `Dialog answer may not have landed: lab chose "Chat about this" for
  "<question>", but the transcript recorded the answer "<answer>"`
  (`TestBackstop_chatAboutThis_recordedAnswer_warns`). With nothing but an
  `Escape` played, lab itself can no longer cause that outcome; the warning
  now means something else answered the picker first.
- **HAZARD — `Escape` is also the interrupt key (§8).** It declines a dialog
  only while the picker is up. If the picker has resolved between the
  tool_id re-read and the key landing — answered in the TUI or on claude.ai,
  or closed by an AFK run's 60s timeout — the same `Escape` reaches a
  working session and **interrupts the turn**. PR #60's walk was inert in
  that window (`Down` and `Enter` on an empty composer); this recipe is not.
  The window is the settle (500ms) plus tmux latency after a re-read that
  found the dialog pending, and manual runs defeat the timeout (§11), so the
  exposure is an AFK run answered in the last moments of its 60s. Accepted
  with the decision; not driven live.
- **Follow-up owed (not changed here).** The dock's tooltip
  (`web/src/routes/runchat/QuestionDock.tsx`: "Talk about this question first
  — <agent> asks what you want to know") and `docs/agents/provider-authoring.md`
  still describe the old behavior — claude asking what the operator wants to
  know after the row is chosen, and a form's earlier answers being entered.
  After a decline claude waits and asks nothing. The `internal/chat`
  `AnswerDialog` comment says the same.

**Timeout**: any of these pickers left unanswered resolves ITSELF after 60s
(§5 afkTimeout) — an answer sent after that 409s on the tool_id re-read, and
the §5 backstop warns if lab's keys were sent but the timeout landed. The
60s is the env-tunable default (`CLAUDE_AFK_TIMEOUT_MS`); lab defeats it for
manual runs, so in practice only AFK runs keep the 60s self-resolve (§11).

**Unknown** interactive tools (and question shapes lab cannot render from
the input, e.g. a question with no listed options) degrade to
`Answerable=false` + the deep-link hint; the composer stays locked while
they pend (issue #17 dec 5). Answers the operator gives in claude.ai flow
back through the transcript — no divergence handling is needed.

## 8. Interrupt keystroke — fixture (2.1.198)

The chat's stop-generating affordance sends a single `Escape`
(`Provider.Interrupt` → `SendNamedKeys(session, "Escape")`), fired by a
**one-tap** Interrupt control (ADR-0022 dropped the earlier confirm tap
— interrupt is non-destructive, so a confirmation is friction — and
ADR-0029 (issue #61) relocated the control itself). Issue #58 moved it
again: the inline header Interrupt button is gone. While the run is
working the control sits on the status line above the composer (one tap,
no confirm), and a `•••` menu entry stays at **every** width whenever the
run is **live** — gated on liveness, not on `working` (§5's
state-neutrality bullet), because derived state can be stale. The
dialog-pending composer escape hatch is gone (the docked question panel
replaced it); the degraded question-state composer hatch stays, with the
same one-tap control. The danger-red Stop keeps its two-step verbal
confirm; the two controls do not share a glyph (ADR-0029 decision 6). The
interrupt is distinct from a run Stop: it never touches the session
lifecycle, the budget clock, the claim, or the three-strikes counter
(issue #7 decision 12) — intervention neutrality is structural (nothing
in the chat path writes a run outcome). **Since the 2.1.357 pin the §7 "Chat
about this" action (issue #58) sends this same key**: one `Escape` at a
pending question picker declines the dialog. The two sends differ only in
what is on screen when the key lands, which is the hazard §7 records — an
`Escape` meant for a picker that has already gone interrupts the turn instead.
fixture — the send is tmux-hermetic;
the claude-side Escape-interrupts-the-turn behavior is re-verified live
on upgrades (it was **not** re-driven for the 2.1.357 pin; the
Escape-declines-a-picker behavior was, four times — §7).

**Two 2.1.221 notes that live next to this recipe** (neither changed a pin;
both are recorded so the next sweep does not re-investigate them):

- 2.1.221: *"Fixed @-mentioned files being silently dropped when pressing Esc
  to retract a prompt and resubmitting it."* This moves what Esc does to a
  **composed-but-unsent** prompt, which is a different keystroke context from
  lab's interrupt (Escape sent at a *working* session to stop a turn). Lab
  never composes-then-retracts: `Provider.Interrupt` sends a bare `Escape`
  and the composer content is the operator's, sent via the reply recipe (§6).
  Re-verified on 2.1.221 alongside the §7 recipes — the live suite drives a
  real dialog and reads the transcript back, and no new transcript shape
  appeared that `ParseTranscript` had not seen.
- 2.1.221: *"Fixed `CLAUDE_CODE_RESUME_INTERRUPTED_TURN=0` not disabling
  interrupted-turn auto-resume; falsy values are now honored."* Lab does
  **not** set this variable (`grep -rn CLAUDE_CODE_RESUME internal/` → no
  hits), so lab stays on the default path and the fix changes nothing for it.
  It is noted *here*, next to the interrupt, because interrupted-turn
  auto-resume is precisely what lab's Escape produces — if lab ever wants an
  interrupt that does NOT auto-resume, this env knob is the seam, and it only
  honors falsy values from 2.1.221 onward.

## 9. Dialog-capture hook contract — live end-to-end (2.1.198); Notification hook removed (issue #79, 2026-10-09)

Because a pending dialog is invisible in the transcript live (§5,
flush-on-resolve), lab captures it from Claude Code **hooks** injected per run.
This is issue #17 / ADR-0020's fifth pinned coupling. Implementation:
`internal/provider/claudecode/dialogspool.go`; pinned by
`TestCompat_HookPayload_maps` against the Appendix fixtures and
`TestCompat_HookSettings_noNotification` (the settings shape below). Verified
end-to-end live in a throwaway 2.1.198 session on 2026-07-07 (the throwaway
session is the §9 fixture ground truth).

**Notification hook + blocked marker REMOVED (issue #79, 2026-10-09).** Lab
used to arm a third hook, `Notification`, atomically spooling its payload to a
blocked marker (`<runtime>/state/<runID>.json`) that forced `needs_input` for
any non-empty `notification_type`. Dropped entirely — no hook, no marker, no
whitelisted fallback — because on the pinned CLI it was wrong in three ways:
(1) `idle_prompt` fires **60 s after any turn end, background agents running
or not** (reproduced live inside a lab run: turn ended 11:46:42 with a
subagent pending, the fold held `working`, the marker landed at 11:47:41 and
flipped the run to `needs_input` + a spurious push; the CLI's idle gate only
suppresses for `/loop` wakeups); (2) the 2.1.284 `notification_type` list is
far wider than the two values this section pinned (`permission_prompt,
idle_prompt, auth_success, elicitation_dialog, agent_needs_input,
agent_completed, elicitation_url_dialog, worker_permission_prompt,
push_notification, …`), and a non-empty type was all the marker checked;
(3) it **outlived `/clear`** — the clear handler does not reset the CLI's
last-query time, so a clear within 60 s of the last turn still got an
`idle_prompt` marker newer than the fresh transcript → `needs_input` on an
empty conversation. Replaced by the registry's own `status`/`waitingFor` (§2),
composed in `ReadChat`; `SpoolSig` digests the registry instead of the marker.
`messageIdleNotifThresholdMs` (the CLI's idle-notification tuning) is
irrelevant now that the hook is gone.

**Injection.** `claude --settings <file>` accepts a **file path** and merges the
file's `hooks` block **additively** over the repo-shipped `.claude` settings
(hooks accumulate across scopes; they do not replace). lab writes a per-run
settings file under its runtime dir and appends `--settings <path>` to the spawn
argv **before** the trailing prompt positional (`claude [options] [prompt]`), so
the flag is never swallowed as prompt text. Hooks fire normally under
`--remote-control <name> --permission-mode auto`. The same file carries an
`"env"` block, merged the same way: always `CLAUDE_CODE_EXPERIMENTAL_CODE_MODE`
(below, since the 2.1.357 pin) and, since issue #124, `CLAUDE_AFK_TIMEOUT_MS`
when a dialog timeout is set (the dialog auto-dismiss override, §11).

**Settings shape** (the block lab generates):

```json
{
  "hooks": {
    "PreToolUse":  [{ "matcher": "AskUserQuestion|ExitPlanMode",
                      "hooks": [{ "type": "command", "command": "mkdir -p <dir> && cat > <spool>.tmp && mv <spool>.tmp <spool>" }] }],
    "PostToolUse": [{ "matcher": "AskUserQuestion|ExitPlanMode",
                      "hooks": [{ "type": "command", "command": "rm -f <spool>" }] }]
  },
  "env": { "CLAUDE_CODE_EXPERIMENTAL_CODE_MODE": "0", "CLAUDE_AFK_TIMEOUT_MS": "<ms>" }
}
```

`hooks` carries exactly `PreToolUse` + `PostToolUse` (no `Notification` since
issue #79). `env` is always present and always carries
`CLAUDE_CODE_EXPERIMENTAL_CODE_MODE: "0"`; `CLAUDE_AFK_TIMEOUT_MS` joins it
only when a dialog timeout is set (§11).

**Code Mode is switched off on every run (2.1.357 pin, live 2026-12-24).**
Code Mode arrived in 2.1.323 as "an experimental opt-in in which Claude writes
JavaScript to call its tools". On 2.1.357 a session starts in it **unasked**,
from the second session of a config dir on (re-observed 2026-12-24 in a
config dir with earlier sessions; the first-session half was not re-driven
that day): its tool calls go through a `REPL`
tool, and the transcript gains `isVirtual` records and `repl-mode` lines. No
coupling in this document was verified against that session shape, so
`Provider.Setup` writes `CLAUDE_CODE_EXPERIMENTAL_CODE_MODE="0"` into every
settings file (`envCodeMode`, `dialogspool.go`); `Env` is no longer
`omitempty`, so an AFK run's file is no longer the hooks-only payload. Pinned
by `TestSetup_shapeAndArgs`, `TestSetup_dialogTimeoutEnvBlock` and
`TestCompat_HookSettings_noNotification`. The live rig spawns with the same
file for the same reason (§ Live re-verification). If a future version drops
the variable or ignores it in a settings `env` block, the symptom is `REPL`
tool chips and `isVirtual` lines in a fresh run's transcript.

- The `matcher` is a regex over the **tool name** for Pre/PostToolUse;
  `AskUserQuestion|ExitPlanMode` is an alternation.
- Each `command` runs under `/bin/sh`, receiving the hook event JSON on
  **stdin**. The Pre command atomically writes stdin (temp + rename) to a
  per-run spool; the Post command deletes it.
- **The PreToolUse hook is purely observational**: it exits 0 with no stdout, so
  the tool proceeds normally and the local operator's TUI picker still shows.
  Only a PreToolUse **exit code 2** (or a JSON `permissionDecision:"deny"`)
  blocks a tool — the spool command never emits either; a write failure exits
  non-zero-but-not-2, which Claude Code logs and ignores. Default hook timeout is
  600 s (a timeout is logged and the tool proceeds).

**Spool protocol (lab-owned layout under the runtime dir).**

- Dialog spool: `<runtime>/dialogs/<runID>.json` — the whole PreToolUse payload;
  overwritten (one dialog pending per session). Fields lab reads: `tool_name`,
  `tool_use_id`, `tool_input` (the exact structured input `dialogFromToolUse`
  also reads from a transcript `tool_use` block — one mapper, two sources).
- Per-run settings: `<runtime>/settings.<runID>.json` — the `--settings` target.
- **Answer guard / resolution.** A spooled dialog is suppressed once its
  `tool_use_id` appears in the transcript (the retro-flush landed = resolved);
  the PostToolUse hook is the primary spool delete, this scan the backstop. It
  is **also** suppressed when the transcript has rotated past it (a `/clear` or
  `/rewind` re-point, §5): `PendingDialog` compares the spool payload's
  `session_id` (falling back to its `transcript_path` stem) against the current
  transcript's filename stem — a mismatch means the spool was captured against a
  rotated-out session, so it cannot keep the composer locked against the fresh
  one (issue #34). NEVER an mtime comparison: the transcript is not byte-frozen
  during a pending window (`queue-operation`/`attachment` entries land live, §5)
  — the former spool-older-than-transcript mtime rule suppressed a genuinely
  pending dialog the moment the operator queued a message (found live
  2026-07-10). A payload with no session identity degrades to the old mtime
  backstop. The per-run files die with the run's private tree at
  stop/rollback (issue #205); an active run's spool survives a lab restart —
  the file persists. (The former blocked marker, `<runtime>/state/<runID>.json`,
  is gone since issue #79 — see above.)

**Appendix payloads (2.1.198 live, ids/paths anonymized — the fixture ground
truth):**

```
PreToolUse:
  {"hook_event_name":"PreToolUse","tool_name":"AskUserQuestion","session_id":"…",
   "transcript_path":"…/<sessionId>.jsonl","cwd":"…","permission_mode":"auto",
   "tool_use_id":"toolu_01KU2pbDQNUNFim79s9FKf6i",
   "tool_input":{"questions":[{"question":"Which flavor of test question do you prefer?",
     "header":"Test","multiSelect":false,"options":[
       {"label":"Option A","description":"The first test option."},
       {"label":"Option B","description":"The second test option."},
       {"label":"Option C","description":"The third test option."}]}]}}

Notification (HISTORICAL — no longer armed since issue #79; kept as the
2.1.198 record of what the removed blocked marker carried):
  {"hook_event_name":"Notification","notification_type":"permission_prompt",
   "message":"Claude needs your permission","session_id":"…","transcript_path":"…","cwd":"…"}

PostToolUse:
  {"hook_event_name":"PostToolUse","tool_name":"AskUserQuestion",
   "tool_use_id":"toolu_01KU2pbDQNUNFim79s9FKf6i","tool_input":{"questions":[…]},
   "tool_response":{"answers":{"Which flavor of test question do you prefer?":"Option B"},"annotations":{}}}
```

Provenance: hook schema + `--settings` semantics read from the 2.1.198 docs and
`claude --help`; the payload shapes captured live in the throwaway session.
When a Claude Code upgrade breaks live dialog capture, re-verify: the settings
`hooks` shape, the PreToolUse/PostToolUse payload field names, the observational exit-0 contract,
and that `--settings` still merges additively — then update the port, the
fixtures, the tests, and this section in one commit.

## 10. Builtin slash-command catalog — bundle extraction (2.1.198, 2026-07-08; re-scraped 2.1.220, 2.1.221, 2.1.265, 2.1.280, 2.1.284 + 2.1.322); read from the live "/" menu since 2.1.357 (2026-12-24)

The command catalog (issue #51 decision 5; `claudecode/commands.go`, served
as `GET /api/v1/runs/{id}/commands`) merges a **pinned builtin table** with
worktree scans. The builtin rows were extracted from the shipped 2.1.198
binary's embedded JS — strings dump via `tr -c '[:print:]' '\n' <
.claude-wrapped`, then matching the `{type:"local|local-jsx|prompt",
name:"…",description:"…",argumentHint:"…",aliases:[…]}` command definitions —
descriptions and argHints **verbatim**, primary names only. Pinned by
`TestCompat_BuiltinCommands_pinned` (clear's exact row, the rows the 2.1.357
pin reworded, and the chat-safe set). **That extraction no longer works**:
since 2.1.339 the binaries are compiled ahead of time and carry no JS source,
so the command-definition match finds nothing. From the 2.1.357 pin on the
table is read from the **live "/" menu** — see the 2.1.357 subsection for the
method. The tables below keep their 2.1.198 notes; the current texts are in
`commands.go`.

Curation rule: **ChatSafe=true** iff the command executes inline and returns
to the prompt; **false** for anything that opens an interactive
picker/editor/UI lab cannot see (never-scrape: lab could neither render nor
answer it) or that fights lab's own management of the session. The provider
returns ALL rows with honest flags; the API layer filters.

Chat-safe rows (served to the composer), in pinned order:

| command | argHint | notes |
| --- | --- | --- |
| `clear` | `[name]` | **Role=clear** (the "New conversation" binding, decision 2). Aliases `reset`,`new` (aliases are documented here, never served). |
| `compact` | `<optional custom summarization instructions>` | |
| `context` | `[all]` | interactive-TUI variant ("colored grid"); a thin-client variant with different text exists, gated off in lab's spawn shape |
| `usage` | | aliases `cost`,`stats` |
| `status` | | prints the status panel inline |
| `export` | `[filename]` | |
| `changelog` | | `release-notes` through 2.1.322; renamed in 2.1.345 ("the old name still works"), so `release-notes` is now an alias and is not served |
| `init` | | description getter is env-dependent (`CLAUDE_CODE_NEW_INIT` alt text); pinned to the default branch |
| `review` | `[pr number]` | type `prompt` — runs as a model turn |
| `security-review` | | type `prompt` |

Curated out (ChatSafe=false, served to the API but filtered from chat), with
the per-row reason:

| command | reason excluded |
| --- | --- |
| `add-dir` | interactive UI; would widen the session beyond lab's worktree isolation |
| `agents` | 2.1.198 ships a removal stub (description literally starts "(removed)"); zero value in chat |
| `config` | opens the settings panel (aliases `settings`) |
| `doctor` | **Reason corrected 2026-08-04** — it is no longer an "interactive diagnostics UI"; by 2.1.221 it is a bundled prompt-skill that runs as a MODEL TURN, so the old reason was factually wrong and would have argued for ChatSafe=true. The verdict stays `false` on the curation rule's *second* clause: its remit is mutating operator-global and project config (disable "dead weight" MCP servers/plugins, deduplicate and trim CLAUDE.md files, rewrite settings) — the same "targeting user-global settings, invasive from lab" objection that excludes `statusline`. |
| `exit` | quits the CLI — kills the session lab manages (aliases `quit`; description getter env-dependent, pinned to "Exit the CLI") |
| `feedback` | interactive submission UI |
| `hooks` | interactive viewer — and lab injects its own hooks (§9) |
| `ide` | IDE-integration UI; no IDE exists in a lab session |
| `install-github-app` | interactive wizard + browser flow |
| `login` / `logout` | machine-level auth is lab's own surface (§3); an in-TUI flow would fight it |
| `mcp` | interactive manager |
| `memory` | opens $EDITOR in the TUI |
| `model` | opens the model picker (the stable local-variant text/argHint are pinned; the TUI getter appends "(currently <model>)" dynamically) |
| `permissions` | interactive rules UI (aliases `allowed-tools`) |
| `plan` | flips plan mode / opens plan surfaces the chat cannot see |
| `privacy-settings` | interactive panel |
| `resume` | session picker; also breaks the run ↔ transcript identity lab tracks (§5 rotation) |
| `rewind` | interactive rewind UI (aliases `checkpoint`,`undo`; description "Restore the code and/or conversation to a previous point") |
| `statusline` | terminal-UI setup flow (type `prompt`) targeting user-global settings — pointless and invasive from lab |
| `terminal-setup` | local-terminal keybinding install; description getter is terminal-dependent, pinned to the default branch |
| `upgrade` | billing/browser flow |
| `usage-credits` | billing configuration UI |

Not in the 2.1.198 bundle at all (checked during extraction, not served, kept
here so the next re-extraction doesn't hunt for them): `output-style` (appeared
as a builtin on 2.1.280 — see that re-scrape; deliberately not pinned), `vim`,
`pr-comments`. Also present in the bundle but deliberately NOT pinned:
internal/hidden/experimental commands (`btw`, `fork`, `radio`, `stickers`,
`heapdump`, `teleport`, …) — the table pins the operator-relevant surface,
not the bundle's entire command registry; re-curate on upgrade.

### 2.1.221 re-scrape (2026-08-04) — no drift, and the size of the standing gap

Re-extracted from the sha256-verified **2.1.221 linux-x64-musl artifact** (the
image input itself, not a twin) and A/B'd against the outgoing 2.1.220 binary
with the same extractor, so a difference could not be an artifact of the regex:

- **Nothing drifted between 2.1.220 and 2.1.221.** Every check below produced
  the same answer on both binaries, so this bump introduced no §10 movement at
  all. All 33 pinned rows are present on 2.1.221; all 33 argHints are verbatim.
- **But the re-scrape found three pinned DESCRIPTIONS that are stale — a
  pre-existing miss, not this bump.** `doctor`, `feedback`, and
  `usage-credits` no longer carry the text pinned from the 2.1.198 scrape, and
  they are equally stale on **2.1.220**, so the drift landed sometime between
  2.1.198 and 2.1.220 and went unnoticed because the 2.1.220 pass re-checked
  only the **ten chat-safe rows** (see its note above, which says exactly
  that). All three are curated-out rows, so nothing chat-facing ever served
  the wrong text, and `TestCompat_BuiltinCommands_pinned` did not catch it
  because it pins `clear`'s row plus the chat-safe set. `commands.go` is
  updated to the 2.1.221 text, quoted verbatim in the commit message:

  | row | pinned text (2.1.198, now wrong) | 2.1.221 bundle text (now pinned) |
  | --- | --- | --- |
  | `feedback` | "Submit feedback, report a bug, or share your conversation" | "Send feedback to Anthropic or report a bug" |
  | `usage-credits` | "Configure usage credits to keep working when you hit a limit" | "Configure usage credits or request them from your admin when you hit a limit" |
  | `doctor` | "Diagnose and verify your Claude Code installation and settings" | "Health-check your setup and fix issues: installation, unused extensions, duplicated or bloated memory files, slow hooks, updates, permissions" |

  `doctor` is a **shape** change, not just a wording one, and it is the
  method-level lesson of this sweep: its row now carries **two** description
  keys — an operator-facing `menuDescription` (the text above, what the TUI
  menu renders) and a `description` that has become a long *model-facing*
  prompt. The old pinned sentence is gone from the bundle entirely. This row
  pins the `menuDescription`, because §10's table is operator autocomplete
  metadata. Checked deliberately: of the 33 pinned rows only `doctor` carries
  a `menuDescription` at 2.1.221 (the other 18 rows that have one are claude's
  bundled *skills*, which lab never pins), so no other row can be silently
  shadowed the same way.
- **Method corrections — read these before the next re-scrape.** This section's
  stated method is no longer sufficient on its own, and the 2026-08-04 sweep
  found three separate ways to get a clean-looking but wrong answer:
  1. The documented `tr -c '[:print:]' '\n'` strings dump **drops any string
     inside a printable run longer than the tool's line limit**, which is most
     of a 30 MB single-line minified bundle. Use it as corroboration only; a
     brace-balanced parse of the JS definitions is the load-bearing read.
  2. A forward regex over `description:"…"` **misses rows that renamed the
     key** (`doctor` → `menuDescription`) and reports them as *absent* rather
     than *changed*. The check that actually settles drift is the REVERSE
     direction: take each pinned string and grep the raw binary for it. That
     is what caught all three stale rows here.
  3. Some rows carry `get description()` instead of a literal, so a
     field-level diff cannot see them at all. §10 already flagged `init`,
     `exit`, `model`, `terminal-setup` — **add `login` to that list**. Their
     getter *bodies* were extracted and diffed textually A/B: byte-identical,
     and every pinned text is still the default branch. Worth knowing:
     `exit`'s getter now branches on background-session kind ("Detach from
     this background session (it keeps running)" vs the pinned "Exit the
     CLI"), and `terminal-setup` now has four branches rather than two.
- **Alias drift (documented here, never served):** `resume` gained
  `aliases:["continue"]` and `feedback` carries `aliases:["share"]`; the alias
  lists above predate both. Aliases are documentation only, so nothing served
  changed.
- **`/status` specifically: byte-identical.** This was the one expected
  break — 2.1.221's changelog says `/status` now shows the session kind
  (`interactive`, or a background job that is `attached`/`unattended`). The
  behavior moved; the **description string did not**. The pinned text
  ("Show Claude Code status including version, model, account, API
  connectivity, and tool statuses") occurs in the 2.1.221 bundle exactly as in
  2.1.220, in the same `status` command definition. A behavior change need not
  move the description — but this is what the verbatim pin exists to catch, so
  it was checked rather than assumed. (Related: the registry entry §12 quotes
  already carries a `"kind":"interactive"` field, so "session kind" is not a
  new concept in the CLI, only newly surfaced in `/status`.)
- **The whole type-literal command registry is byte-identical between 2.1.220
  and 2.1.221**: 105 rows on each, zero added, zero removed, zero description
  changes. The only bundle movement is in claude's own *bundled skills*
  (a separate registry, 31 → 32 rows: `artifact-diagramming` and `prototype`
  added, `code-review` removed) — those are claude-side skills, not builtins,
  and lab's catalog reaches skills only by scanning the worktree, so they
  touch nothing here.

**The standing gap, measured and deliberately left standing.** The pinned table
is 33 rows; the 2.1.221 registry carries **105**. That 72-row delta is
**pre-existing and not this bump's drift** — it is byte-identical on 2.1.220,
so it accumulated between 2.1.198 and 2.1.220 and no earlier pass measured it.
Nearly all of the delta is correctly out: hidden rows (`isHidden` set),
capability-gated rows whose `isEnabled` predicate is false outside a cloud or
IDE context, billing/rate-limit interstitials, terminal-only settings
(`theme`, `color`, `tui`, `scroll-speed`, `keybindings`, `voice`, `fast`,
`effort`), and provider-setup flows (`setup-bedrock`, `setup-vertex`). The rows
a future curation pass should weigh — recorded here **as deliberately omitted
today**, so the next sweep neither re-hunts them nor assumes they were missed:

| candidate | verdict today, and why |
| --- | --- |
| `help` | The strongest add candidate: executes inline, returns to the prompt. Omitted only because widening the *served* composer surface is a product decision, not a pin bump — see the note below. |
| `skills`, `insights`, `recap` | Inline/prompt-type rows that would plausibly be ChatSafe. Same reason as `help`. |
| `fork` | **ChatSafe=false, and it stays out.** See the dedicated decision below. |
| `cd` | ChatSafe=false — "Move this session to a new working directory" relocates the session out of the worktree lab created for it, breaking worktree isolation and the §5 transcript-slug identity in one move. |
| `background`, `stop`, `tasks`, `subtask`, `daemon`, `branch` | ChatSafe=false — session-lifecycle commands that fight lab's own management of the run (lab owns start/stop, the done-signal, and the claim). |
| `diff`, `copy` | ChatSafe=false — `diff` opens a viewer lab cannot render; `copy` targets a clipboard that does not exist on the server-side tmux pane. |

Deliberately NOT widening the served table in this commit: adding rows changes
what the composer offers every operator, which is a product change that wants
its own issue and its own review, whereas this commit is a pin bump plus the
re-verification the bump procedure demands (issue #273 scope: "if you find
yourself rewriting the adapter, stop and report"). The gap is now *measured*
and written down, which it was not before.

**`/fork` — explicit ChatSafe decision: `false`, not served, not pinned.**

It is a **real, visible, enabled** row in a lab session, not dormant
experimental noise — the check matters, because "hidden anyway" would have
been the lazy reason. It ships as **two** `local-jsx` definitions, neither
hidden, both gated `isEnabled:()=>!Nb()`, where `Nb()` requires
`CLAUDE_CODE_COORDINATOR_MODE` — which lab does not set, so the gate is open in
every lab session. Both texts are byte-identical to 2.1.220:

```
"Copy this conversation into a new background session and keep working here"   argumentHint: "[prompt]"
"Spawn a background agent that inherits the full conversation"                 argumentHint: "<directive>"
```

Only the first carries a `load:` handler, so **which of the two an operator
would actually see is not established by static reading** — noted rather than
guessed, and it does not change the verdict, since both describe the same
hazard.

The verdict rests on the curation rule's **second** clause (fights lab's own
management of the session), on three independent grounds:

1. **Transcript identity.** A fork spawns a session lab did not spawn and
   cannot supervise, whose transcript sits outside the run ↔ transcript
   mapping §5 depends on. This is exactly the hazard that already disqualifies
   `/resume`.
2. **Worktree leakage.** 2.1.221 sharpened this one: the changelog records that
   *"sessions forked with `/fork` create a new worktree of their own instead of
   working in the original session's checkout."* Every lab instance **already
   is** a linked git worktree lab created and will prune
   (`internal/gitx/worktree.go` — `git worktree add -b <branch> <path>
   origin/<base>`). A fork cutting its own worktree inside that leaves a
   checkout lab never registered, outside the instance lifecycle, invisible to
   the run's diff and PR, and never cleaned up.
3. **Unsupervised background session** — the same objection as
   `background`/`tasks`.

Three clauses point the same way, so this is settled rather than a judgement
call to re-litigate each sweep; revisit only if lab ever grows a way to adopt a
claude-created worktree as a real instance. **`/subtask` inherits the identical
verdict** — it shares `/fork`'s spawn path in the bundle, so it leaks the same
unsupervised session.

Scanned sources merged after the builtins (both ChatSafe — a custom
command/skill is a prompt template, claude runs it as a normal turn):

- **project**: `<worktree>/.claude/commands/*.md` (name = basename sans
  `.md`) and the seeded skills `<worktree>/.claude/skills/*/SKILL.md`, one
  group sorted alphabetically. Frontmatter keys read: `name`, `description`,
  `argument-hint`, `user-invocable` — a skill with `user-invocable: false` is
  hidden (2.1.198 schema, verbatim: "If false, hides the slash command from
  users; only the model can invoke it via the Skill tool.").
- **user**: `~/.claude/commands/*.md` (injectable for tests), sorted
  alphabetically.

Missing dirs are silently empty; only real I/O failures error.

### 2.1.265 re-scrape (2026-09-09) — three pinned rows updated, `/review` gone

Re-extracted from the sha256-verified 2.1.265 `linux-x64-musl` artifact with a
brace-balanced parse of the command definitions, and A/B'd against the outgoing
2.1.221 binary with the same extractor. The reverse-grep check (take each pinned
string, grep the raw binary for it) — the method §10's 2026-08-04 note made
load-bearing — is what caught every change below.

- **`review` LEFT the builtin table (chat-safe → removed).** 2.1.223 made
  `/review` an alias of `/code-review`; by 2.1.265 the bundle carries **no**
  `review` builtin definition (reverse-grep of the pinned description: 0 on
  2.1.265, 2 on 2.1.221). Its replacement `/code-review` is a bundled **skill**,
  which §10 excludes by rule (lab reaches skills only by scanning the worktree,
  and this is claude's bundled skill registry, not the builtin one). So `review`
  is dropped from `commands.go` and from the chat-safe set in
  `TestCompat_BuiltinCommands_pinned` (10 → 9 chat-safe rows) rather than
  rewritten. This narrows lab's served composer surface by one row — a change
  forced by upstream removing the builtin, not a discretionary curation. If an
  operator surface for `/code-review` is later wanted, that is a deliberate
  product decision (add it as a served skill), the same boundary the standing
  gap draws for the add-candidates below.
- **Two curated-out descriptions reworded** (reverse-grep of the old text: 0 on
  2.1.265), `commands.go` updated:

  | row | pinned text (2.1.221, now wrong) | 2.1.265 bundle text (now pinned) |
  | --- | --- | --- |
  | `memory` | "Open a memory file in your editor" | "Edit CLAUDE.md files and memory settings" |
  | `plan` (argHint) | "[open\|share\|<description>]" | "[open\|<description>]" |

- **New builtins, all deliberately left OUT of the pinned table** (the standing
  gap is a subset by design; new bundle rows never force an add). Recorded here
  so the next sweep neither re-hunts them nor assumes they were missed:
  `list-agents` (aliases `peers`; "List subagents, teammates, and other Claude
  sessions you can message" — an inline add-candidate, same "product decision"
  hold as `help`), `advisor`, `cloud-plugins`, `plugin-types`, `skill-doctor`,
  and `import` gained a `cursor` argHint value. `design` was removed from the
  bundle. `add-dir` gained a second (`local`) variant (cosmetic; the pinned
  description is unchanged). `usage` gained a `menuDescription` while its pinned
  chat-safe description ("…and activity stats") is still present verbatim.
- **The chat-safe rows that stayed pinned are all byte-identical on 2.1.265**
  (`clear`, `compact`, `context`, `usage`, `status`, `export`, `release-notes`,
  `init`, `security-review` — reverse-grep hit each). `clear`'s exact row (the
  §10 anchor, argHint `[name]`, role clear) is unchanged.

### 2.1.280 re-scrape (2026-09-23) — no pinned-row drift, `output-style` appeared

Re-extracted from the sha256-verified 2.1.280 `linux-x64-musl` artifact and
A/B'd against the outgoing 2.1.265 artifact with the reverse-grep method (every
pinned description and argHint from `commands.go` grepped verbatim in each
binary's raw strings dump, plus a name-set diff of the
`type:"local|local-jsx|prompt"` command definitions):

- **All 32 pinned rows are present verbatim on 2.1.280.** Every pinned
  description and argHint hits on both binaries, with identical counts save
  two cosmetic movements: the `<path>` argHint 2 → 1 (`add-dir`'s second
  variant dropped its hint; the pinned row's description still hits twice on
  both) and `config`'s "Open settings" 2 → 3 (a third hit from unrelated
  release-notes text). `clear`'s exact row (the §10 anchor) is unchanged. The
  chat-safe set stays the nine rows 2.1.265 left; `commands.go` and
  `TestCompat_BuiltinCommands_pinned` need no edit.
- **Builtin name set 99 → 100, nothing removed.** The one addition is
  **`output-style`** — `type:"local"`, description "List output styles or
  switch to one", argHint `[style]`, `supportsNonInteractive` (2.1.270 added
  `/output-style [name]`). It was on the "not in the 2.1.198 bundle at all"
  list above and now exists; it executes inline and would plausibly be
  ChatSafe, so it joins `help` / `list-agents` as an add-candidate held by the
  same "widening the served surface is a product decision" rule —
  deliberately NOT pinned; new bundle rows never force an add.

### 2.1.284 re-scrape (2026-09-29) — one pinned argHint reworded (`mcp`), name set unchanged

Re-extracted from the sha256-verified 2.1.284 `linux-x64-musl` artifact and
A/B'd against the outgoing 2.1.280 artifact with the reverse-grep method (all 44
distinct pinned descriptions and argHints from `commands.go` grepped verbatim in
each binary's raw strings dump, plus a name-set diff of the
`type:"local|local-jsx|prompt"` command definitions):

- **`mcp`'s argHint reworded (curated-out row, `commands.go` updated).** The
  pinned `[reconnect <server>|enable|disable [<server>|all]]` hits 2 on 2.1.280
  and **0 on 2.1.284**; the 2.1.284 `local-jsx` definition reads
  `[reconnect (<server>|all)|enable|disable [<server>|all]]` (2.1.284: "Added
  `/mcp reconnect all`"). The description "Manage MCP servers" is unchanged
  (3 hits on both). The row is not chat-safe, so the served composer surface
  does not move; `TestCompat_BuiltinCommands_pinned` needs no edit.
- **The other 43 pinned strings all hit on 2.1.284**, with identical counts
  save three cosmetic movements: `[name]` 132 → 131 and `<path>` 93 → 99
  (unrelated strings sharing the text; `clear`'s and `add-dir`'s own
  definitions are byte-identical on both), and `config`'s "Open settings"
  3 → 2 (the third 2.1.280 hit was release-notes prose, now rotated out; the
  `local-jsx` definition itself is unchanged). `clear`'s exact row (the §10
  anchor) is unchanged. The chat-safe set stays the nine rows 2.1.265 left.
- **Builtin name set: nothing added or removed.** This bump's name extractor
  (a `{type:"local|local-jsx|prompt",name:"…"` prefix match on the raw binary,
  not the brace-balanced parse the 2.1.265/2.1.280 re-scrapes used) yields the
  **same 99 primary names on both binaries**, `output-style` included — so the
  2.1.280 → 2.1.284 name-set diff is empty; the count differs from the 2.1.280
  note's 100 because a definition whose keys do not start `type, name` (the
  `config` `local-jsx` variant is one such shape) is invisible to the prefix
  match, not because the bundle lost a row. The add-candidates (`help`,
  `list-agents`, `output-style`) stay held by the "widening the served surface
  is a product decision" rule.

### 2.1.322 re-scrape (2026-11-10) — one pinned description reworded (`upgrade`), five name-set moves

Re-extracted from the sha256-verified 2.1.322 `linux-x64-musl` artifact and
A/B'd against the outgoing 2.1.284 artifact with the same reverse-grep method:
every distinct pinned description and argHint from `commands.go`, counted
verbatim in each raw binary, plus the prefix-match name-set diff.

- **`upgrade`'s description reworded (curated-out row, `commands.go`
  updated).** The pinned "Upgrade to Max for higher rate limits and more Opus"
  hits 2 on 2.1.284 and **0 on 2.1.322**. The 2.1.322 `local-jsx` definition
  reads "Upgrade your plan for higher rate limits and more Opus". The row is
  not chat-safe, so the served composer surface does not move;
  `TestCompat_BuiltinCommands_pinned` needs no edit.
- **Every other pinned string hits on 2.1.322 with the same count**, except
  the short argHints `<path>` 129 → 151, `<model>` 15 → 17 and `[name]`
  155 → 184. Those count unrelated strings that share the text; the
  `add-dir`, `model` and `clear` definitions themselves are unchanged.
  `clear`'s exact row (the §10 anchor) is unchanged. The chat-safe set stays
  the nine rows.
- **Builtin name set: 99 → 100 names, none of them pinned.** Removed:
  `plugin-types` and the hidden `update` (its `restart` alias became the
  primary name). Added: `restart` (aliases `update`; "Restart Claude Code and
  keep this session"), `project` ("Set the claude.ai Project for this
  session's usage reports"; unrelated to `commandSourceProject`) and
  `use-case` (a Life Sciences picker, `local-jsx`). The pinned names the prefix
  match cannot see (`doctor`, `release-notes`, `rewind`, `security-review`,
  `statusline`, whose definitions do not start `type, name`) are the same set
  on both binaries, and their pinned descriptions all hit. None of the new
  names is a candidate to pin under the "widening the served surface is a
  product decision" rule. `restart` would also fight lab's management of the
  session.

### 2.1.357 re-read (2026-12-24) — twelve pinned rows moved, and the method changed

**The extraction above no longer works.** 2.1.339 "Changed the binaries for
every platform to be compiled ahead of time". The 2.1.357 artifact carries no
JS source, so the `{type:…,name:…,description:…}` definition match and the
prefix-match name-set diff both find nothing. Plain strings survive in a
constant table, so a verbatim reverse-grep still answers "is this text in
the binary", but no longer "which command owns it".

**New method: read the live "/" menu.** In a scratch session under tmux
(2.1.357, `--model haiku`, the §9 settings file), for each pinned name type
`/<name>` into the composer and capture the pane: the highlighted menu row
gives the **description**. Then type a space: the composer line shows the
**argHint** after the name (`❯ /clear  [name]`). Clear the line with `C-u`
between names; widen the window (420 columns here) so long descriptions do
not wrap. This is harness observation of a probe, like the live rig's
picker wait — nothing in production reads the pane. The 2.1.322 menu was
read the same way for the rows in doubt.

- **Eleven texts reworded, `commands.go` updated** (old → new, all read from
  the 2.1.357 menu; the 2.1.322 menu still showed the old `clear`, `mcp` and
  `resume` texts):

  | row | was | is |
  | --- | --- | --- |
  | `clear` | Start a new session with empty context; previous session stays on disk (resumable with /resume) | Start a new session with empty context; loops carry over, and the old one stays in /resume |
  | `context` | Visualize current context usage as a colored grid | Show what fills the context |
  | `status` | Show Claude Code status including version, model, account, API connectivity, and tool statuses | Show version, account, model, MCP servers, and setup warnings |
  | `export` | Export the current conversation to a file or clipboard | Export this session to a file or clipboard |
  | `add-dir` | Add a new working directory | Add a working directory |
  | `mcp` (argHint) | `[reconnect (<server>\|all)\|enable\|disable [<server>\|all]]` | `[reconnect\|enable\|disable (<server>\|all)]` |
  | `plan` | Enable plan mode or view the current session plan | Turn on plan mode or view the plan |
  | `resume` | Resume a previous conversation / `[conversation id or search term]` | Resume a previous session / `[session ID or search term]` |
  | `rewind` | Restore the code and/or conversation to a previous point | Restore earlier code, conversation, or both |
  | `statusline` | Set up Claude Code's status line UI | Set up the status line |
  | `terminal-setup` | Install Shift+Enter key binding for newlines | Set up Shift+Enter for newlines |

  `clear`'s row is the §10 anchor: its description changed, its argHint
  (`[name]`), role and position did not.
- **`release-notes` is now `changelog`** (2.1.345: "Changed `/release-notes`
  to `/changelog` … the old name still works"). The 2.1.357 menu has a
  `/changelog` row and no `/release-notes` row (the alias itself was not
  run). Description unchanged ("View release notes"). The pinned row was
  renamed and keeps its place in the chat-safe order; the chat-safe set is
  still nine rows.
- **Every other pinned row reads as pinned** on the 2.1.357 menu, with three
  differences **left unchanged** — all on curated-out rows, so the served
  surface does not move, and the two argHints read the same on the 2.1.322
  menu, so they are not drift from this bump:
  - `model`: the menu reads "Switch model (currently <model>)" with argHint
    `[model]`; the table pins "Set the AI model for Claude Code" / `<model>`.
    2.1.322 read "Set the AI model for Claude Code (currently <model>)" /
    `[model]`. The pinned description is still a string in the 2.1.357
    binary; whether it is still what a non-TUI surface shows was not
    determined.
  - `doctor`: the menu shows argHint `[prompt-audit [<path>]]` (also on
    2.1.322); the table pins none.
- **Chat-safe verdicts: four are stale.** `usage`, `status`, `export` and
  `changelog` open a panel that replaces the composer until `Escape`, on
  both binaries (the 2.1.357 note above has the footers). The 2.1.198 table
  recorded `status` as printing inline; when each panel appeared was not
  traced. Not changed in this bump; owed a follow-up issue.
- **Name set: not re-diffed.** Without the definition match there is no
  cheap list of all builtin names; the menu was read only for the pinned
  rows. Names seen in passing that are not pinned and stay unpinned under
  the "widening the served surface is a product decision" rule: `access`,
  `advisor`, `artifacts`, `auto-mode-setup`, `effort`.

## 11. Dialog auto-dismiss timeout (CLAUDE_AFK_TIMEOUT_MS) — live (2.1.198, 2026-07-10; re-probed 2.1.221 + 2.1.265 2026-09-09 — see caveat; runs A and B re-driven 2.1.265 + 2.1.280 2026-09-23, caveat closed; runs A and B re-driven 2.1.280 + 2.1.284 2026-09-29; runs A and B re-driven 2.1.284 + 2.1.322 2026-11-10; runs A and B re-driven 2.1.357 2026-12-24)

The 60s picker self-resolve (§5 afkTimeout, §7 Timeout) is the DEFAULT of an
undocumented env knob, not a constant — and lab defeats it for manual runs
(issue #124). Both directions were confirmed live on 2026-07-10 in two
throwaway tmux sessions against real 2.1.198 (runs A and B below).

- **The coupling — an undocumented integer env pair.**
  `CLAUDE_AFK_TIMEOUT_MS` (default 60000; bundle constant `lZe`) is the
  auto-advance timer itself: an undriven picker self-resolves after this
  many ms. Its sibling `CLAUDE_AFK_COUNTDOWN_MS` (default 20000) is
  TUI-display-only. lab overrides ONLY the timeout and never touches the
  countdown.
- **Delivery — the §9 per-run `--settings` file.** The same file that arms
  the dialog-capture hooks gains an `"env"` block —
  `{"env":{"CLAUDE_AFK_TIMEOUT_MS":"<ms>"}}` — merged over the repo-shipped
  settings exactly like the hooks block. The adapter emits it in `Setup`
  (`internal/provider/claudecode/dialogspool.go`; seam
  `provider.LiveSignals`, `SetupOpts.DialogTimeout`).
- **Policy — manual runs effectively never, AFK runs keep upstream's 60s.**
  The DB setting `dialog_timeout_minutes` (floor 0, not seeded) resolves the
  manual-run value: absent/0 → 2147483647 ms (2^31−1, ≈24.8 days —
  effectively never); N>0 → N minutes. An AFK run passes NO entry, so
  upstream's 60s auto-advance stays — unattended best-judgment progress is
  the wanted behavior there.
- **The 2^31−1 cap (run B).** The adapter clamps any resolved value above
  2^31−1: a JS timer delay is a 32-bit signed int, and an overflowed delay
  classically fires IMMEDIATELY — which would auto-dismiss every manual
  dialog on arrival, the exact inversion of the intent. Run B pinned the cap
  value safe live: `{"env":{"CLAUDE_AFK_TIMEOUT_MS":"2147483647"}}` left an
  undriven picker rendered and byte-identical (pane captures) at
  +30s/+62s/+92s, with ZERO `afkTimeoutMs` lines in the transcript — no
  immediate-fire hazard at the cap on 2.1.198, and the 60s default is
  defeated.
- **The knob reaches the picker timer (run A).**
  `{"env":{"CLAUDE_AFK_TIMEOUT_MS":"5000"}}` through `claude --model haiku
  --settings <file>`: an undriven `AskUserQuestion` self-resolved **+5.033s**
  after its `tool_use` (tool_use ts 2026-07-10T20:41:22.287Z → timeout event
  20:41:27.320Z). The timeout event's `toolUseResult` was
  `{"questions":[…],"answers":{},"annotations":{},"afkTimeoutMs":5000}`; the
  `tool_result` content string, verbatim: "No response after 5s — the user
  may be away from keyboard. Proceed using your best judgment based on the
  context so far; you can re-ask this question later if it's still
  relevant."
- **The timeout message text SCALES with the value** ("No response after
  **5s** — …"), so nothing may recognize a timeout by string-matching "after
  60s" — the structural signals are `afkTimeoutMs` + `answers:{}` (§5).
- **No countdown UI.** The picker renders no countdown at all — the footer
  stays `Enter to select · ↑/↓ to navigate · Esc to cancel` until the
  instant the timeout fires — so a pending manual dialog looks identical
  whether it has 24 days or 5 seconds left. Lab-side timeout awareness must
  come from the transcript, never the pane (the never-scrape rule holds).
- **`afkTimeoutMs` echoes the EFFECTIVE value** (run A recorded 5000, not
  60000). lab's readers are safe by construction — `dialogintent.go` keys
  the backstop on `AfkTimeoutMs > 0` and `dialogoutcome.go` on `answers:{}`;
  neither compares against 60000 (verified during the spike, no code change
  needed). Anything new reading these shapes must keep that property.

When a Claude Code upgrade breaks this (a manual dialog vanishes on its own
again, or — worse — dialogs auto-dismiss on arrival), re-verify with the
run-A/B recipe: in a throwaway dir under tmux, write a settings file
`{"env":{"CLAUDE_AFK_TIMEOUT_MS":"5000"}}`, spawn `claude --model haiku
--settings <file>`, prompt an `AskUserQuestion`, leave the picker undriven,
and expect a ~5s self-resolve whose transcript event carries
`afkTimeoutMs:5000` with `answers:{}`; then repeat with `2147483647` and
confirm the picker holds byte-identical past 90s with no `afkTimeoutMs`
line. The env name is undocumented bundle-internal surface (`lZe` on
2.1.198) — on a rename, re-extract it from the shipped bundle (the §10
strings-dump technique) — then update the adapter, the tests, and this
section in one commit.

**2.1.265 caveat (2026-09-09):** a re-probe with
`{"env":{"CLAUDE_AFK_TIMEOUT_MS":"5000"}}` via `--settings` did NOT self-resolve
on EITHER 2.1.221 or 2.1.265 — the picker held past 30s with zero `afkTimeoutMs`
lines, the same non-firing §12 recorded on 2.1.206. The `CLAUDE_AFK_TIMEOUT_MS`
constant is still present in both bundles, and the auto-advance is gated in the
shipped JS on session state (`!hasExternalRacer && …`), so a plain scratch
session under lab's spawn shape may no longer arm it. This is **identical on the
outgoing and incoming pins**, so the bump introduces no §11 drift, and lab's
manual-run policy defeats the timeout regardless — but the run-A/B recipe above
should no longer be trusted to fire the 5s timeout as written until the racer
gating is understood. Owed, not blocking.

**2.1.280 re-probe (2026-09-23) — the caveat above is CLOSED; the run-A/B
recipe fires as written on both binaries.** Run A (`{"env":
{"CLAUDE_AFK_TIMEOUT_MS":"5000"}}` via `--settings`, plain `claude --model
haiku` in a throwaway dir under tmux, an undriven single-select
`AskUserQuestion`): the picker self-resolved after ~5s on **2.1.265 AND
2.1.280**, each transcript carrying exactly one `afkTimeoutMs:5000` line and
the pane reading "No response after 5s — continued without an answer". So the
2026-09-09 non-firing was **session state, not the version** — the very same
2.1.265 artifact fires today — which is what the racer-gating hypothesis
predicted; the recipe as written can be trusted again, and a future non-firing
is a probe-environment question first. Run B on 2.1.280 (the cap value
`2147483647`): the undriven picker held **byte-identical past 95s** with zero
`afkTimeoutMs` lines — no immediate-fire hazard at the cap, so lab's manual-run
policy (§11 policy bullet) is safe on the new pin now that the timer is live
again. Harness note: the trust dialog opens on "No, exit" on both binaries; the
probe script answers it with Down,Enter (a bare Enter quits claude).

**2.1.284 re-probe (2026-09-29) — runs A and B fire as written on both
binaries.** Same recipe, same throwaway-dir-under-tmux rig, driven once per
binary on the PT_INTERP-patched musl artifacts. Run A (`5000`): the undriven
single-select `AskUserQuestion` self-resolved on **2.1.280 AND 2.1.284**, each
transcript carrying exactly one `afkTimeoutMs:5000` line with `answers:{}` and
the pane reading "No response after 5s — continued without an answer". Run B
(`2147483647`): on both binaries the undriven picker was **byte-identical at
+30s/+62s/+95s** to the picker-up capture, still rendered at +95s, with zero
`afkTimeoutMs` lines — no immediate-fire hazard at the cap, so the manual-run
policy (§11 policy bullet) is safe on the new pin. Harness note: this probe
seeds the folder-trust key directly (`hasTrustDialogAccepted`, §4) instead of
answering the dialog; the live recipe rig's dialog fallback now also moves to
the trust row before committing (see the 2.1.284 note).

**2.1.322 re-probe (2026-11-10) — runs A and B fire as written on both
binaries.** Same recipe, with trust seeded directly, driven once per binary
on the PT_INTERP-patched musl artifacts. Run A (`5000`): the undriven
single-select `AskUserQuestion` self-resolved **5.0 s** after the picker came
up on **2.1.284 AND 2.1.322**. Each transcript carried exactly one
`afkTimeoutMs:5000` line with `answers:{}`, and the pane read "No response
after 5s — continued without an answer". Run B (`2147483647`): on both
binaries the undriven picker was **byte-identical at +30s/+62s/+95s** to the
picker-up capture, with zero `afkTimeoutMs` lines. The manual-run policy is
safe on the new pin. Harness note: the probe's composer-ready wait needed
the same `<mode> mode on` marker as the live rig, because the 2.1.322
auto-mode footer drops "? for shortcuts" (the 2.1.322 note).

**2.1.357 re-probe (2026-12-24) — runs A and B fire as written, beside the
Code Mode switch.** Same recipe on the PT_INTERP-patched 2.1.357 musl
artifact only (the 2.1.322 half stands from 2026-11-10), with the env block
in the shape `Setup` now writes: `{"env":{"CLAUDE_CODE_EXPERIMENTAL_CODE_MODE":"0",
"CLAUDE_AFK_TIMEOUT_MS":"<ms>"}}`. Run A (`5000`): the undriven single-select
`AskUserQuestion` self-resolved **5.0 s** after the picker came up; the
transcript carried exactly one `afkTimeoutMs:5000` line with `answers:{}`.
The pane text is now "No response after 5s · continued without an answer"
(a middle dot where 2.1.322 had a dash; lab never matches it). Run B
(`2147483647`): the undriven picker was **byte-identical at +30s/+62s/+95s**
to the picker-up capture, with zero `afkTimeoutMs` lines. So the second key
in the block does not disturb the first, and the manual-run policy is safe
on this pin.

## 12. Spawning WITHOUT `--remote-control` — live (2.1.206, 2026-07-14); recipe arm re-driven live on 2.1.220, 2.1.221, 2.1.265, 2.1.280, 2.1.284, 2.1.322 + 2.1.357

Issue #163 turns `--remote-control` into a lab-gated knob (default off), which
puts four couplings on trial: the process lifecycle (the AFK done-signal's
premise), the dialog-capture hooks (§9), the transcript (§5), and deep-link
capture (§2). All four were driven as a **live A/B** on real Claude Code
**2.1.206** (this host's installed binary; this document's other sections are
pinned at 2.1.198 — the version tested here is 2.1.206 and every value below
is from it):

- **Run A (no remote)** — lab's spawn argv MINUS `--remote-control <session>`:
  `prlimit --nofile=16384:16384 -- claude --permission-mode auto --model haiku
  --effort low --settings <per-run file> "print hello then stop"`, detached in
  a throwaway git worktree under tmux (session `spike163a`, pid **34232**).
- **Run B (control)** — lab's argv verbatim, same everything plus
  `--remote-control spike163b` (session `spike163b`, pid **34235**).
- Both settings files were generated by **lab's own `Provider.Setup`**
  (AFK shape: hooks block, no `env` block), folder trust seeded as usual (§4),
  and every probe below ran lab's **real code** — `SpawnArgv`, `Setup`,
  `LocateTranscript`, `CaptureDeepLink`, `ReadChat`, `AnswerDialog` — against
  those two live sessions. Spawned 2026-07-14 00:46:52 +02:00.

**1. The process does NOT exit on completion — it idles at the composer,
exactly like a remote session. live.** This is the finding the done-signal
invariant rides on, and it holds. Run A's seed turn completed at
`2026-07-13T22:46:55.542Z` (assistant text `"hello"`, followed by the
`system`/`turn_duration` line at `22:46:55.563Z`); pid 34232 was still
`S (sleeping)` at **761 s elapsed** — ~12 min after that turn ended — with the
pane sitting at a live TUI composer (`❯` + the `⏸ manual mode on · ? for
shortcuts · ← for agents` footer). The control (pid 34235) was byte-for-byte
the same story. Neither process exited until `tmux kill-session`. So an idle
interactive claude is the CLI's baseline behavior, not something
`--remote-control` confers — **"session exit is never the done-signal" survives
issue #163 unchanged; only its stated reason was wrong.** CONTEXT.md's
*Done-signal* entry (and its example-dialogue quote) are re-scoped accordingly.

**2. The session registry entry is still written — minus `bridgeSessionId`.
live.** A non-remote claude writes `~/.claude/sessions/<pid>.json` exactly as
§2 describes, with the `bridgeSessionId` key **absent entirely** (not empty):

```
run A (no remote), ~/.claude/sessions/34232.json — verbatim:
{"pid":34232,"sessionId":"3ae51d23-ce25-470d-a474-2f2fb096970c",
 "cwd":"…/scratchpad/spike163/wtA","startedAt":1783982813207,"procStart":"74140040",
 "version":"2.1.206","peerProtocol":1,"kind":"interactive","entrypoint":"cli",
 "name":"wta-ec","nameSource":"derived","status":"idle","updatedAt":1783982815568,
 "statusUpdatedAt":1783982815568}

run B (control) — same shape PLUS: "bridgeSessionId":"session_01GpkNSJvnpoL7uDgRGVhtxD"
```

  So the registry keeps serving `sessionId`/`cwd`/`pid`/`startedAt` (the
  transcript locator's inputs) and stops serving the bridge id (the deep
  link's). The two consumers split cleanly along that line — bullets 3 and 5.

**3. The transcript is unchanged — same path, same slug, same shape. live.**
`LocateTranscript` (lab's real code, against the real registry + projects tree)
resolved run A to
`~/.claude/projects/-tmp-…-scratchpad-spike163-wtA/3ae51d23-ce25-470d-a474-2f2fb096970c.jsonl`
— the §5 rule (`<projects>/<cwd-slug>/<sessionId>.jsonl`) verbatim, located by
the same `sessionIDForDir` registry pass (`registryEntryForDir` since issue #79), with no bridge and no deep link in
play. The JSONL line-type sequence differs from the control only by the
**two remote-only lines** the bridge adds — a `bridge-session` line and the
`system` line lab renders as the `/remote-control is active · Continue here…`
lifecycle message. A non-remote transcript is a remote transcript minus those
two; the chat tailer needs no change.

**4. The dialog-capture hooks, the spool, and the Notification marker fire
identically. live.** `--settings <file>` is an argv flag independent of the
bridge, and the hooks it arms (§9) fire the same in both arms. Driven live in
run A (a mid-session reply pasted with lab's §6 recipe, prompting an
`AskUserQuestion`):

- **PreToolUse → dialog spool**, written ~4 s after the paste
  (`runtime/dialogs/runA.json`, 786 B). Verbatim payload (elided only where
  long), key set identical to §9's 2.1.198 appendix:

  ```
  {"session_id":"3ae51d23-ce25-470d-a474-2f2fb096970c",
   "transcript_path":"…/3ae51d23-….jsonl","cwd":"…/wtA",
   "prompt_id":"32270aa5-fb39-49a4-be77-ce2451e23216","permission_mode":"default",
   "hook_event_name":"PreToolUse","tool_name":"AskUserQuestion",
   "tool_input":{"questions":[{"question":"Which flavor?","header":"Flavor",
     "options":[{"label":"Vanilla","description":"Vanilla flavor"},
                {"label":"Chocolate","description":"Chocolate flavor"}],
     "multiSelect":false}]},
   "tool_use_id":"toolu_01SC5vUxD8M6tCjftn114ALX"}
  ```

- **Notification → blocked marker** (historical — the hook and marker were
  removed by issue #79, §9; this `idle_prompt` landing a minute after the turn
  end is the very behavior that made it wrong), in BOTH arms: each run's
  `runtime/state/<runID>.json` was written unprompted within a minute of its
  seed turn ending (turn end 00:46:55 +02:00, marker mtime 00:47) carrying
  `{"notification_type":"idle_prompt","message":"Claude is waiting for your
  input"}`, and run A's was overwritten with
  `{"notification_type":"permission_prompt","message":"Claude needs your
  permission"}` when the picker went up. Same payload keys as §9.
- **PostToolUse → spool delete**: answering run A's picker through lab's real
  `AnswerDialog` (recipe `[Enter]` on row 0, production pacing, real tmux)
  removed `runtime/dialogs/runA.json` within 3 s, and the transcript recorded
  the §5 resolution shape verbatim: `toolUseResult`
  `{"questions":[…],"answers":{"Which flavor?":"Vanilla"},"annotations":{}}`.

**5. THE ONE REAL DIVERGENCE — a pending `tool_use` IS flushed to the
transcript live without `--remote-control`. live.** §5's flush-on-resolve
("a pending `AskUserQuestion`/`ExitPlanMode` `tool_use` is not written to the
JSONL while it is pending") turns out to be a **remote-control** behavior, not
a Claude Code one. Observed on the same version, same prompt, minutes apart:

- Run A (no remote): the `tool_use` line appeared **immediately**, while the
  picker was still up and unanswered (it stayed pending 5 m 21 s):
  `{"type":"assistant","uuid":"b3022266-…","timestamp":"2026-07-13T22:49:22.668Z",
  "message":{"role":"assistant","content":[{"type":"tool_use",
  "id":"toolu_01SC5vUxD8M6tCjftn114ALX","name":"AskUserQuestion","input":{…}}]}}`
- Run B (control): its transcript carried **no `tool_use` line at all** while
  its picker sat pending for 7+ minutes — flush-on-resolve, exactly as §5 pins.

  **Consequence chain — verified end to end through lab's own code, and it
  already works.** In a non-remote run the spool overlay self-suppresses:
  `pendingDialog`'s answer guard (`toolIDInTranscript`, dialogspool.go) sees the
  spool's `tool_use_id` in the transcript and reads it as *resolved*, so
  `Chat.PendingDialog` is nil. The dialog instead arrives through the transcript
  path: `ReadChat` on the live run A returned `State="question"` with
  `pending_dialog=nil` and a `kind=dialog` message (`answerable=true`,
  `tool_id=toolu_01SC5vUxD8M6tCjftn114ALX`, 3 options) — while the same call on
  run B returned `State="question"` WITH the spool side-channel populated and no
  dialog message. Both compose to the same operator-visible state, and both are
  answerable: `internal/chat`'s `PendingDialog` falls back to `lastDialog(view.
  Messages)` when the side-channel is nil and the state is `question`, and the
  SPA's `pendingDialog()` (RunChat.tsx) does the same messages-scan, rendering
  the interactive card at the transcript position. Answering run A through that
  exact path succeeded (bullet 4). **So the "dormant fallback for a future
  Claude Code that flushes pending `tool_use`" — written speculatively in §5,
  `internal/chat`, and the SPA — is no longer dormant: it is THE live path for
  every non-remote run.** It must never be deleted as dead code, and the spool's
  rotation-staleness guard (§9) still earns its keep for remote runs. Nothing in
  lab needed changing for this; it was already load-bearing by design.

**6. `CaptureDeepLink` misses CLEANLY — no hang, no error. live.** With no
`bridgeSessionId` in the registry entry (bullet 2), `bridgeURLForDir`'s
`e.BridgeSessionID == ""` guard skips it, so the poll runs the full
`bridgeTimeout` and returns the documented miss. Lab's real `CaptureDeepLink`
against live run A, verbatim:

```
WARN deep-link capture missed — the row will show the generic claude.ai fallback link
     component=provider.claudecode session=spike163a worktree=…/wtA
     registry_dir=/var/lib/lab/.claude/sessions timeout=30s
CaptureDeepLink => url="" err=<nil> elapsed=30.152s
```

  (The control returned `url="https://claude.ai/code/session_01GpkNSJvnpoL7uDgRGVhtxD"
  err=<nil>` in `0s`.) The miss is the ADR-0017 contract — `("", nil)`, never an
  error, and `runCapture`'s write-only-on-hit rule means nothing is persisted —
  but it costs a 30 s background poll and one WARN per spawn, and the
  `FallbackOpen` link it advertises (`https://claude.ai/code`, the claude.ai
  session picker) points at a place where a non-remote session **does not
  exist**. Both are lab-owned choices, not Claude couplings: a remote-off run
  should simply not arm capture, and should offer the `tmux attach` affordance
  ADR-0017 already provides for a link-less provider.

**Incidental 2.1.206 drifts observed in BOTH arms — flagged, NOT re-pinned
(they are version drift, not `--remote-control` effects; a #163 finding they
are not).** Recorded here because this spike is the first live probe on 2.1.206
of these paths:

- `permission_mode` in the hook payloads read **`"default"`** in both arms even
  though `--permission-mode auto` was passed, and both panes showed a
  `⏸ manual mode on` footer (§9's 2.1.198 appendix shows `"permission_mode":"auto"`).
  Harmless to lab as it stands — `spooledTool` never reads the field — but the
  spawn flag's effect on 2.1.206 needs its own live re-verification.
- The **60 s afkTimeout did not fire**. §5/§7/§11 pin an undriven picker
  self-resolving after 60 s (the `CLAUDE_AFK_TIMEOUT_MS` default, and no `env`
  block was emitted in these AFK-shape settings files). Run A's picker sat
  undriven **5 m 21 s** and run B's **7 m+**; neither self-resolved, and no
  `afkTimeoutMs` line was ever written. Re-verify §11 against 2.1.206 with its
  own run-A/B recipe before trusting the 60 s number again — the knob defeating
  a timeout that may no longer fire is a *weakened rationale*, not a break.

**Re-verification recipe.** Spawn two throwaway tmux sessions in throwaway git
worktrees with lab's argv, one with and one without `--remote-control`, seed a
prompt that completes, and (a) confirm both pids are alive minutes later at a
composer, (b) prompt an `AskUserQuestion` in each and confirm the PreToolUse
spool, the pending-`tool_use` divergence, and the PostToolUse delete, (c) call
`LocateTranscript` and `CaptureDeepLink` against both. If a future Claude Code
makes a non-remote session **exit** on completion, the AFK done-signal, the
dead-session sweep, and re-adoption all change meaning at once — that is the
first thing this section exists to catch.

## Live re-verification

`TestCompat_Live_authStatusParses` runs `claude auth status --json`
against the installed binary when `LAB_COMPAT_LIVE=1` is set (skipped
otherwise, so CI stays hermetic). Use it after a Claude Code upgrade:

    LAB_COMPAT_LIVE=1 go test ./internal/compat/ -run Live -v

**End-to-end recipe re-verification (issue #51).** `live_recipes_test.go`
adds `TestCompat_Live_askUserQuestionRecipe` and
`TestCompat_Live_exitPlanModeApproval` — plus, since 2026-09-23,
`TestCompat_Live_exitPlanModeRows`, which drives the plan picker's index 1
(approve) and index 2 (reject with typed feedback) from fresh spawns, so every
pinned §7 row semantic is asserted, not just row 0, and, since 2026-12-24,
`TestCompat_Live_chatAboutThis` and `TestCompat_Live_flatPickers` (both
described below) — under the same gate: each spawns a
REAL claude (haiku) in a scratch tmux session, prompts it to raise the
pinned dialog shape, waits for the picker, plays the answer through the real
`DialogKeystrokes`/`AnswerDialog` path with production pacing, then reads
the transcript back and asserts the RECORDED answers (§5 `toolUseResult`)
match the intent — the same comparison the backstop makes. They exist so the
next Claude Code upgrade re-verifies the §7 recipes with one command instead
of a by-hand TUI session; they need tmux + a logged-in claude and take a few
minutes. **Run them against the OUTGOING pin first, then the incoming one, and
diff** — that is what makes a result readable: on the 2.1.221 bump the same
six tests passed with zero skips on both binaries, so "green" meant "no drift"
rather than "green for some other reason". Confirm from the `-v` output that
the tests actually RAN: every one of them carries its own skip-gate (no
`LAB_COMPAT_LIVE=1`, no tmux, no `claude` on PATH, not logged in) and **a
skipped run is not a pass**. (They watch the pane via `capture-pane` to know WHEN the picker is
up — that is the verification harness observing its own probe, not a
production scrape; the recipes themselves stay blind.)

**Two rig rules since the 2.1.357 pin (2026-12-24).** (1) **Every spawn
carries the production `--settings` file** (`Provider.Setup`, written into a
per-test temp dir): the two dialog hooks and the env block that switches Code
Mode off (§9). Without it a 2.1.357 session starts in Code Mode from the
second session of a config dir and the suite would drive a session shape lab
never spawns. (2) **The rig waits for the question text AND the picker footer
("to navigate") before sending a key** (`waitQuestionPicker`). Every prompt in
the file quotes the question, so the question text is on screen from the
moment the prompt is submitted, long before the picker mounts; waiting on it
alone let the first key go out early. The plan tests wait on a picker row
label the prompt does not contain and were never exposed.

**"Chat about this" — `TestCompat_Live_chatAboutThis` (2026-12-24).** It
replaces `TestCompat_Live_chatAboutThisRow`, which drove PR #60's walk onto
the picker's own row; the row is gone since 2.1.339 and the action is one
`Escape` (§7). Same gate, same file, one fresh spawn per shape: a
single-select question, a multi-select question, the two-question form with
the chat on its first question, and the same form with the second option
given for the first question and the chat on the second. Per shape it asserts
that (1) the transcript records a decline stamped
`toolDenialKind:"user-rejected"`, (2) `ReadChat` renders the dialog
`Dismissed` with no `Results` — on the last shape that also shows the earlier
answer was not played — and (3) no backstop warning is emitted. It logs the
pane ten seconds later, where claude is expected to be waiting at the
composer.

**The 2026-11-10 flat-picker failure is explained, not a recipe gap.** The
2.1.322 bump recorded the old row test's `single-select` and `multi-select`
subtests timing out on 2.1.284 and 2.1.322 with the cursor still on row 1,
and suspected dropped keys. The cause was the rig's early wait (rule 2
above) — the keys went out before the picker was up. (Why the two form
subtests passed under the same early wait was not investigated.) With the
wait fixed, all four shapes of the new test pass on 2.1.322 as well as
2.1.357.

**Flat pickers — `TestCompat_Live_flatPickers` (2026-12-24).** The two flat
(single-question) recipes nothing else in the file reaches: the single-select
free-text row (index 2, "Ferret" — type first, then `Enter`) and a
multi-select answer that toggles one option and fills the free-text row
(Onions + "no anchovies", committed on the Submit row). Each asserts the
recorded `toolUseResult.answers` and the rendered `Outcome`. The second is the
live pin for the 2.1.357 picker, which shows no review screen behind a single
multi-select question (§7): **on 2.1.322 it is expected to fail**, because
that picker still ends on the review screen and the new recipe stops there.

**Running the suite from inside a lab instance (how the 2.1.284, 2.1.322 and 2.1.357 bumps did it).**
The rig resolves everything off `$HOME`: it seeds trust into
`$HOME/.claude.json` and reads transcripts under `$HOME/.claude/projects`,
while a lab instance pins `CLAUDE_CONFIG_DIR=$HOME/.claude` (§3a) and keeps
its `.claude.json` inside it — so a bare run inside an instance seeds the
wrong file and every spawn lands on the trust dialog. Use a scratch HOME per
binary: symlink `<scratch>/.claude` → the instance's real config dir (one
credential store, no OAuth-family duplication), copy the real `.claude.json`
to `<scratch>/.claude.json`, and run with `HOME=<scratch>`, every `CLAUDE*`
variable of the outer session unset (`CLAUDE_CONFIG_DIR` included, or the
spawned claude is "nested"), and the binary under test first on `PATH`. On a
NixOS host the sha256-verified `linux-x64-musl` artifact runs after
`patchelf --set-interpreter <nixpkgs musl>/lib/ld-musl-x86_64.so.1` (the
`Containerfile.claude` step; `nix build nixpkgs#musl` provides the loader).
In a container-runner instance the injected image already mounts the loader:
patch to `/opt/lab/lib/ld-musl-x86_64.so.1`, and fetch `patchelf` with
`uvx patchelf` and tmux from the distribution's package if the dev image lacks
them (the 2.1.322 bump did both without root).

**Credential refresh trigger re-verification (issue #222).** The non-interactive
refresh poke (§3b) has no automated live test — it rotates the host's real OAuth
family, which no hermetic run may do — so it is re-verified BY HAND with the §3b
recipe after a Claude Code upgrade: forge the master `.credentials.json`
`expiresAt` 60 s into the past, run `CLAUDE_CONFIG_DIR=<master> claude -p --model
haiku ok`, and confirm `.credentials.json` is rewritten in place with a fresh,
future-`expiresAt` family; then repeat against a valid store and confirm it is
left byte-identical (no rotate-on-every-call regression). The unit tests
(`claudecode.TestRefreshCredentials_*`) pin the argv/env/cwd of the poke and the
`CredentialsSig`-based rotation-detection path against a stubbed binary, but the
trigger itself is a live coupling — re-run this by hand when the poke stops
refreshing a near-expiry store or starts churning a valid one.

**Registry status + `/clear` rotation re-verification (issue #79).** No
automated live test — re-verified BY HAND after a Claude Code upgrade, the way
the 2.1.284 pin was (2026-10-09): spawn a no-remote claude (haiku) in a
scratch dir under tmux and sample `~/.claude/sessions/<pid>.json` plus the
`projects/<slug>/` listing every ~0.5 s while driving (1) a Bash call WITHOUT
`--permission-mode auto` (expect `busy → waiting("permission prompt") → busy →
idle`), (2) an `AskUserQuestion` (`waiting("input needed")`), (3) `/clear`
(expect `sessionId` to rotate within ~1 s with `status` unchanged; note
whether the fresh `<sessionId>.jsonl` exists before the next message and what
its lines are), and (4) a background `Agent` whose main turn ends at once
(expect `busy` for the whole wait, `idle` only after the notification turn).
A new `status` value, a renamed `waitingFor`, a lagging `sessionId`
rotation, or a reshaped `system`/`local_command` line means: update the
fixtures (`registry-*-2.1.284.json`, `transcript-clear-live-*.jsonl`), the
port (`registryStatus`, `foldTranscript`), `TestCompat_RegistryFixtures284_parse`
/ `TestCompat_RegistryStatus_composesReadChat` /
`TestCompat_TranscriptClear284_rendersOnce` /
`TestCompat_ClearRotation_missingTranscript`, and §2/§5 together. If the
rotation ever lags the clear, the issue #79 fallback is a SessionStart hook on
the `clear` source (payload `session_id`/`transcript_path`), pinned in §9.

When any pin above breaks: update the claudecode port, the fixture, the
affected tests, and this document in the same commit.

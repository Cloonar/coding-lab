package claudecode

// Chat surface: locate and read Claude Code's live JSONL transcript, mapped
// into lab's provider-neutral universal schema (issue #7 / ADR-0016), and
// compose the run's conversational state from the transcript plus the hook
// spool's pending dialog and the session registry's status (issues #92/#79 —
// composition is adapter-owned). Every
// exact string here — the cwd→slug rule, the transcript path shape, and the
// JSONL event field names — is a fragile Claude Code coupling pinned in
// internal/compat (§5) against the installed version (2.1.198 at port time).

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"git.cloonar.com/Cloonar/coding-lab/internal/provider"
)

// truncateLimit caps a tool chip's expandable input/output and a local-command
// stdout lifecycle — enough to be useful on a phone, small enough to keep the
// messages payload envelope-sized. The chat is chat-first; full fidelity lives
// in the claude.ai deep link. Dialog prompts are exempt (issue #56 decision 4):
// a plan body renders in full — a cut plan is unreviewable, and plans are
// model-output-bounded — and a question prompt doubles as the key
// toolUseResult.answers records under, so truncating it would break the
// answered-dialog outcome lookup (dialogoutcome.go).
const truncateLimit = 2000

// SlugForDir renders claude's transcript project-directory name for an
// absolute cwd: every byte that is not an ASCII letter or digit becomes '-'.
// So /home/x/.local/state → -home-x--local-state (the '/' before '.local' and
// the '.' both map to '-', doubling). Pinned live against 2.1.198 (compat.md
// §5); exported for the compat slug test.
func SlugForDir(dir string) string {
	var b strings.Builder
	b.Grow(len(dir))
	for _, r := range dir {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			continue
		}
		b.WriteByte('-')
	}
	return b.String()
}

// LocateTranscript implements provider.AgentProvider: find the transcript
// file for the session running in worktree UNDER the instance HOME home
// (issue #202). It reuses the deep-link registry (<home>/.claude/sessions/
// <pid>.json) — the newest live claude whose cwd matches worktree
// (registryEntryForDir) — to read its sessionId, then returns
// <home>/.claude/projects/<slug(worktree)>/<sessionId>.jsonl WHETHER OR NOT
// that file exists yet (issue #79 decision 5): on 2.1.284 /clear rewrites the
// registry's sessionId at clear time, but the fresh transcript is created only
// with the next message. Waiting for the file (the old os.Stat gate) kept core
// on the OLD transcript — whose tail is the assistant's last text, so the run
// read needs_input on a just-cleared session until the operator typed again.
// Returning the computed path lets core adopt the rotation at once, and
// ReadChat reads the still-missing file of an ACTIVE run as the fresh, empty
// conversation. A miss (no matching live process) returns "" with no error,
// exactly like CaptureDeepLink; the caller retries. An empty home is a miss
// too — a run with no per-run home has no instance registry to read, and lab
// never falls back to the master store (isolation by construction; a locate
// miss keeps the run's stored path, see internal/chat/chat.go locateActive).
func (p *Provider) LocateTranscript(_ context.Context, _ /*sessionName*/, worktree, home string) (string, error) {
	if home == "" {
		return "", nil
	}
	e, ok := registryEntryForDir(registryDirUnder(home), worktree)
	if !ok {
		return "", nil
	}
	return transcriptPathFor(home, worktree, e.SessionID), nil
}

// RetainTranscript implements provider.AgentProvider (issue #81): move the
// run's <home>/.claude/projects/<slug>/<sessionId>.jsonl into destDir under
// its own base name, via the shared provider.RetainFile (rename, EXDEV copy
// fallback, strict containment under home; a missing file is ("", nil)).
//
// The transcript file ALONE comes along — deliberately no sidecar. The
// <sessionId>/ sibling dir claude keeps next to the transcript (subagents/
// *.jsonl, tool-results/) is never read by ReadChat: the fold renders a
// subagent as the parent's Task/Agent tool_use + tool_result pair inside the
// main JSONL (toolUseResult carries its report), and an ENDED read consults
// neither the dialog spool (RuntimeDir "") nor the session registry (Home ""),
// so the retained file reads exactly as it did in place. Moving the sidecar
// would only lengthen the retained secrets' footprint (issue #108) for
// nothing ReadChat renders. worktree is unused: the stored path already names
// the identity.
func (p *Provider) RetainTranscript(ctx context.Context, _ /*worktree*/, home, transcriptPath, destDir string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return provider.RetainFile(home, transcriptPath, destDir, p.rename)
}

// transcriptPathFor renders the transcript path shape (compat §5):
// <home>/.claude/projects/<slug(worktree)>/<sessionId>.jsonl.
func transcriptPathFor(home, worktree, sessionID string) string {
	return filepath.Join(projectsDirUnder(home), SlugForDir(worktree), sessionID+".jsonl")
}

// Registry status values (issue #79, compat §2) — the CLI's own activity
// status on the session registry entry, rewritten on every transition.
const (
	registryBusy    = "busy"    // a query is loading OR delegated agents are active
	registryWaiting = "waiting" // a dialog/prompt is on screen; waitingFor names it
	registryIdle    = "idle"    // neither
)

// registryStatus reads the usable registry status for the session in worktree
// under home: the status and waitingFor of the very entry LocateTranscript
// selects (registryEntryForDir — cwd match, live per entryAlive, newest
// startedAt), so
// state and transcript come from one session (issue #79 decision 3). Unusable
// — ok false — when home or worktree is "" (an ended read never consults the
// registry), no live entry matches, or the status is empty or outside
// {busy, waiting, idle} (an unknown future value degrades to the fold, never
// guesses). No age bound on statusUpdatedAt: the status is event-driven, not a
// heartbeat.
func registryStatus(home, worktree string) (status, waitingFor string, ok bool) {
	if home == "" || worktree == "" {
		return "", "", false
	}
	e, found := registryEntryForDir(registryDirUnder(home), worktree)
	if !found {
		return "", "", false
	}
	switch e.Status {
	case registryBusy, registryWaiting, registryIdle:
		return e.Status, strings.TrimSpace(e.WaitingFor), true
	}
	return "", "", false
}

// contextWindows maps a run's SPAWN-TIME model catalog value — exactly as
// persisted on runs.model and delivered in ReadSpec.Model — to the model's RAW
// context-window size, the denominator of the context-occupancy meter (issue
// #243 / ADR-0061). Explicit entries ONLY, never a name heuristic: fable is a
// 1M-context model with no `[1m]` (or any) hint, so parsing the name would lie.
// The `[1m]` distinction lives solely in the spawn value — bare `opus` is the
// 200K window and `opus[1m]` the 1M opt-in — and bare `opus` still appears on
// older run rows even though the current catalog (claudecode.go models) ships
// `opus[1m]`. A value absent here yields a nil meter, never an error. The map is
// adapter-PRIVATE: model catalogs are provider-owned (provider.go:6-8), and the
// shared ModelOption type is deliberately NOT widened with a window field.
var contextWindows = map[string]int64{
	"opus":     200_000,
	"opus[1m]": 1_000_000,
	"sonnet":   200_000,
	"fable":    1_000_000,
	"haiku":    200_000,
}

// ReadChat implements provider.AgentProvider: read the run's conversation and
// compose its conversational state (issue #92 — "what state is my agent in"
// is adapter-owned; core keeps only the lifecycle StateEnded override).
//
// Base read: the JSONL transcript at spec.TranscriptPath, folded into the
// universal schema. spec.TranscriptPath == "" is an active run whose transcript
// is not yet located — an idle empty chat, never an error, with the live
// signals still consulted (a pending dialog can exist before
// LocateTranscript first hits). A non-existent file splits on the read kind
// (issue #79 decision 5): on an ACTIVE read (spec.RuntimeDir or spec.Home
// non-empty) it is the fresh post-/clear identity LocateTranscript names
// before claude writes its first line — an idle empty chat (no messages,
// cursor 0) that the overlays below still compose over; on an ENDED read
// (both empty) it is a retired file — provider.ErrTranscriptGone, WITHOUT
// consulting any signal. Any other open error is returned as-is. Malformed
// lines are skipped, never fatal — a transcript is appended live and its tail
// can be a half-written line.
//
// The base read also composes Chat.ContextUsage (issue #243 / ADR-0061): the
// latest assistant line's prompt-side usage sum over spec.Model's window from
// contextWindows, nil when there is no assistant usage yet or the model is
// unknown/empty — computed before the overlay so every return path carries it.
//
// Unlike the pure ParseTranscript, the read is INTENT-AWARE (issue #51
// decision 3): resolved dialog tools are verified against the answers lab
// recorded at AnswerDialog time, and a mismatch emits a lifecycle warning
// right after the tool result (dialogintent.go). The intent registry is
// in-memory, so a warning present before a lab restart disappears from parses
// after it — accepted, the backstop is advisory-only (compat §5).
//
// State composition, in layered precedence over the transcript fold (issue
// #79 decision 1):
//
//  1. A live spool dialog (spec.RuntimeDir non-empty — pendingDialog) forces
//     StateQuestion and rides Chat.PendingDialog — the side-channel field,
//     never a synthetic message, so seq numbers stay reparse-stable when the
//     real tool_use retro-flushes (issues #89/#90); else a pending dialog the
//     transcript itself shows (fold State == question — the flushed-tool_use
//     path every non-remote run takes, compat §12) stands on its own.
//  2. Registry status "waiting" (registryStatus — read only when spec.Home
//     and spec.Worktree are set) with no dialog composed above →
//     StateNeedsInput: a prompt lab cannot render (a permission request, an
//     elicitation) is on screen.
//  3. Registry "busy" → StateWorking, OVERRIDING the fold: the CLI reports
//     busy while delegated background agents run even after the main turn
//     ended, the case the fold's assistant-text tail would misread as
//     needs_input.
//  4. Registry "idle" → the fold decides exactly as before (needs_input vs
//     idle, the issue #159 pending-work hold kept). Never mapped straight to
//     needs_input: idle cannot tell "turn just ended" from "fresh session".
//  5. No usable registry status (no Home/Worktree, no live matching entry, an
//     empty or unknown status) → the fold alone.
//
// Chat.StateDetail carries the registry's waitingFor whenever the status is
// "waiting" and the composed state is question or needs_input — the reason
// the operator is wanted, rendered after the status phrase and used by the
// push body. The Notification hook's blocked marker this precedence replaces
// is gone (issue #79 decision 2): it fired idle_prompt 60 s after any turn
// end, background agents running or not, and outlived a /clear.
func (p *Provider) ReadChat(spec provider.ReadSpec) (provider.Chat, error) {
	active := spec.RuntimeDir != "" || spec.Home != ""
	chat := provider.Chat{State: provider.StateIdle}
	if spec.TranscriptPath != "" {
		f, err := os.Open(spec.TranscriptPath)
		switch {
		case err == nil:
			var used int64
			chat, used, err = parseTranscript(f, &p.intents)
			_ = f.Close()
			if err != nil {
				return provider.Chat{}, err
			}
			// Compose the context-occupancy meter here, on the base chat, so
			// EVERY return path below carries it (issue #243 / ADR-0061): the
			// overlays mutate State/PendingDialog/StateDetail on this same chat
			// value and never rebuild it, so a meter set here rides through
			// untouched. A positive Used against a KNOWN model window is the only
			// case that fills it; an unknown/empty Model, or no assistant usage at
			// all (used == 0), leaves it nil and the meter hides.
			if used > 0 {
				if limit, ok := contextWindows[spec.Model]; ok {
					chat.ContextUsage = &provider.ContextUsage{Used: used, Limit: limit}
				}
			}
		case os.IsNotExist(err) && active:
			// The fresh post-/clear identity, not written yet (issue #79
			// decision 5): keep the idle empty base and compose the overlays.
		case os.IsNotExist(err):
			return provider.Chat{}, provider.ErrTranscriptGone
		default:
			return provider.Chat{}, err
		}
	}
	status, waitingFor, _ := registryStatus(spec.Home, spec.Worktree)
	switch {
	case spec.RuntimeDir != "" && p.composeSpoolDialog(&chat, spec):
		// Layer 1: the live spool dialog.
	case chat.State == provider.StateQuestion:
		// Layer 1: a transcript-flushed pending dialog stands on its own.
	case status == registryWaiting:
		chat.State = provider.StateNeedsInput // layer 2
	case status == registryBusy:
		chat.State = provider.StateWorking // layer 3: delegated agents still run
	default:
		// Layers 4–5: registry idle or unusable — the fold decides.
	}
	if status == registryWaiting &&
		(chat.State == provider.StateQuestion || chat.State == provider.StateNeedsInput) {
		chat.StateDetail = waitingFor
	}
	return chat, nil
}

// composeSpoolDialog applies a live spool dialog to chat (StateQuestion +
// the side-channel PendingDialog), reporting whether one was pending.
func (p *Provider) composeSpoolDialog(chat *provider.Chat, spec provider.ReadSpec) bool {
	d, ok := p.pendingDialog(spec.RunID, spec.RuntimeDir, spec.TranscriptPath)
	if !ok {
		return false
	}
	chat.State = provider.StateQuestion
	chat.PendingDialog = &d
	return true
}

// ParseTranscript folds the JSONL lines of r into the universal schema. It is
// a pure function of the byte stream — exported so the compat test drives it
// from a captured fixture (Provider.ReadChat layers the intent-aware
// verification and the live-signal state composition on top). See the
// transcript grammar pinned in
// compat.md §5. A scan error (a line beyond the buffer cap, an I/O failure)
// is returned rather than swallowed: silently stopping mid-file would serve a
// truncated chat — and a cursor that moves backwards — forever.
func ParseTranscript(r io.Reader) (provider.Chat, error) {
	chat, _, err := parseTranscript(r, nil)
	return chat, err
}

// parseTranscript is the shared fold; a nil intents skips verification. The
// second result is the context-occupancy sum of the latest assistant usage
// (issue #243 / ADR-0061), 0 when none — ReadChat turns it into
// Chat.ContextUsage against the spawn-time model window; the pure
// ParseTranscript above discards it (no model, so no meter).
func parseTranscript(r io.Reader, intents *intentRegistry) (provider.Chat, int64, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024) // transcripts run to a few MB
	return foldTranscript(sc, intents)
}

func foldTranscript(sc *bufio.Scanner, intents *intentRegistry) (provider.Chat, int64, error) {
	// First pass: which tool_use ids have a matching tool_result (i.e. are
	// answered), and HOW each resolved — the top-level toolUseResult /
	// toolDenialKind of the event carrying the result block, the same ground
	// truth the verification backstop reads (compat §5). Presence in the map
	// means answered; the recorded resolution feeds the answered dialog's
	// Outcome at emission time (issue #56 decision 3). A dialog tool with no
	// entry is a pending dialog.
	//
	// Only a `user` event is that carrier. An "api-request-blob" record echoes
	// the request's messages, tool_result blocks included, but WITHOUT the
	// top-level toolUseResult/toolDenialKind; on 2.1.357 the echo can follow
	// the real user event, and taking it would overwrite the recorded
	// resolution with an empty one — a plan approval or rejection then renders
	// as Dismissed (compat §5, live 2026-12-24).
	var lines [][]byte
	resolutions := map[string]resolvedTool{}
	for sc.Scan() {
		b := append([]byte(nil), sc.Bytes()...)
		lines = append(lines, b)
		var it tItem
		if json.Unmarshal(b, &it) != nil || it.Message == nil {
			continue
		}
		if it.Type != "user" {
			continue
		}
		for _, blk := range it.Message.blocks() {
			if blk.Type == "tool_result" && blk.ToolUseID != "" {
				resolutions[blk.ToolUseID] = resolvedTool{
					toolUseResult: it.ToolUseResult, denialKind: it.ToolDenialKind,
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		return provider.Chat{}, 0, fmt.Errorf("scanning transcript: %w", err)
	}

	var (
		msgs    []provider.Message
		seq     int64
		byTool  = map[string]int{} // tool_use id → index into msgs (result back-patch)
		lastKey string             // classification of the last content-bearing event
		// used is the context-occupancy sum (input + cache_read + cache_creation)
		// of the LATEST assistant line carrying a positive usage — the meter's
		// Used (issue #243 / ADR-0061). 0 when no assistant usage is present,
		// which leaves ContextUsage nil; ReadChat divides it by the model window.
		used int64
		// pending tracks async background work this session spawned — agent /
		// workflow ids added structurally from toolUseResult markers, removed on
		// their terminal task-notification or TaskStop (issue #159). While
		// non-empty, an assistant text tail derives `working`, not needs_input:
		// the CLI will re-invoke the model when the work completes, so pushing
		// the operator at turn end would be spurious. Session rotation (/clear,
		// /rewind) needs no reset — folding restarts on the fresh transcript.
		pending = map[string]struct{}{}
		// echoed holds the uuids of user command-echo lines that rendered a
		// command line, so a system/local_command event pointing at one
		// (parentUuid) does not render the same command twice (issue #79).
		echoed = map[string]struct{}{}
	)
	emit := func(m provider.Message) int {
		seq++
		m.Seq = seq
		msgs = append(msgs, m)
		return len(msgs) - 1
	}
	// resolveNotification applies a task-notification payload to the pending
	// set: the <task-id> leaves the set only when a non-empty <status> tag
	// (wild: completed|failed|killed — any value is terminal) accompanies it; a
	// status-less payload is a Monitor interim <event> and must not remove.
	// Idempotent by construction — duplicate notifications for one id are real
	// (SendMessage resume re-notifies, Monitor notifies per event), and a
	// TaskStop's killed enqueue can precede the TaskStop line in file order, so
	// removal is order-tolerant set-delete, never an error.
	resolveNotification := func(payload string) {
		id := tagContent(payload, "task-id")
		if id == "" || strings.TrimSpace(tagContent(payload, "status")) == "" {
			return
		}
		delete(pending, id)
	}

	for _, b := range lines {
		var it tItem
		if json.Unmarshal(b, &it) != nil {
			continue
		}
		switch it.Type {
		case "system":
			switch {
			case it.Subtype == "bridge_status" && it.Content != "":
				emit(provider.Message{Kind: provider.MessageLifecycle, Time: it.Timestamp, Text: it.Content})
			case it.Subtype == "local_command":
				// The 2.1.284 local-command record (issue #79, compat §5): the
				// command's output rides here (`content`), no longer a user
				// `<local-command-stdout>` line. Rendered like the user echo
				// below — the command line as user text (unless the user
				// `<command-name>` echo this event's parentUuid names already
				// showed it: /clear writes both, and must read as ONE "/clear"),
				// then a non-empty stdout as a lifecycle — and, like it,
				// state-neutral: it never touches lastKey.
				if _, shown := echoed[it.ParentUUID]; !shown {
					if cmd := commandRunLine(it.CommandRun); cmd != "" {
						emit(provider.Message{Kind: provider.MessageText, Role: "user", Time: it.Timestamp, Text: cmd})
					}
				}
				if out := strings.TrimSpace(tagContent(it.Content, "local-command-stdout")); out != "" {
					emit(provider.Message{Kind: provider.MessageLifecycle, Time: it.Timestamp, Text: truncate(out, truncateLimit)})
				}
			}
			continue
		case "queue-operation":
			// Task-notification carrier 1 (issue #159): every notification
			// writes an enqueue first, so this is the earliest removal signal;
			// dequeue/remove repeat the same content and are handled identically
			// (the operation field is deliberately not read). A payload-carrying
			// queue-operation also bumps lastKey: an enqueued notification means
			// the CLI is about to re-invoke the model — the same "(about to be)
			// working" philosophy user:text encodes — closing the needs_input
			// micro-window between enqueue and delivery. Emits no message.
			if payload := strings.TrimSpace(it.Content); strings.HasPrefix(payload, "<task-notification>") {
				resolveNotification(payload)
				lastKey = "task-notification"
			}
			continue
		case "attachment":
			// Task-notification carrier 3 (issue #159): mid-turn delivery rides
			// an attachment{type:"queued_command",commandMode:"task-notification"}
			// with the payload in prompt. Other attachment types and commandModes
			// (task_reminder, edited_text_file, operator-queued messages) stay
			// ignored and state-neutral. Emits no message.
			if it.Attachment != nil && it.Attachment.CommandMode == "task-notification" {
				resolveNotification(strings.TrimSpace(it.Attachment.Prompt))
				lastKey = "task-notification"
			}
			continue
		case "user", "assistant":
			// handled below
		default:
			continue // ai-title / mode / … are not chat
		}
		if it.Message == nil {
			continue
		}
		// Context-occupancy meter (issue #243 / ADR-0061): remember the prompt-
		// side token sum of the LATEST assistant line that reports real usage —
		// roughly what the next request carries back into the window. An absent
		// usage (the <synthetic> API-error line below carries none) or an
		// all-zero one yields 0 via occupancy() and must NOT clobber a real
		// earlier value, so only a positive sum updates; file order then means
		// the last usable line wins. Gated on the fold's own notion of an
		// assistant line (Type "assistant", message present), so a malformed or
		// message-less line the fold already skips contributes no usage either.
		if it.Type == "assistant" {
			if sum := it.Message.Usage.occupancy(); sum > 0 {
				used = sum
			}
		}
		// Pending-work markers on the event's top-level toolUseResult (issue
		// #159, structural — never message-content prose): an async launch
		// (status "async_launched") adds the agent's id (agentId for Agent,
		// taskId for Workflow — the id its notifications will reference); a
		// SendMessage resume (resumedAgentId) re-adds a stopped agent it just
		// re-activated. See pendingWorkResult for what the status gate excludes
		// (background Bash, Monitor, synchronous Agent calls).
		if it.Type == "user" {
			r := decodePendingWork(it.ToolUseResult)
			if r.Status == "async_launched" {
				if id := r.AgentID; id != "" {
					pending[id] = struct{}{}
				} else if r.TaskID != "" {
					pending[r.TaskID] = struct{}{}
				}
			}
			if r.ResumedAgentID != "" {
				pending[r.ResumedAgentID] = struct{}{}
			}
		}
		// Synthetic API-error assistant lines: always-surface, never hidden.
		if it.IsApiErrorMessage {
			emit(provider.Message{Kind: provider.MessageLifecycle, Role: it.Message.Role,
				Time: it.Timestamp, Text: it.Message.text(), Error: true})
			lastKey = "error"
			continue
		}
		for _, blk := range it.Message.blocks() {
			switch blk.Type {
			case "text":
				text := strings.TrimSpace(blk.textField())
				if text == "" || it.IsMeta {
					continue // skip empty and injected-context (isMeta) blocks
				}
				// A local slash-command echo renders as a plain user text
				// message showing the command line, its captured output as a
				// lifecycle message — but NEITHER touches lastKey: echoes are
				// excluded from state derivation (issues #45/#51, compat §5).
				if cmd, stdout, isEcho := commandEcho(text); isEcho {
					if cmd != "" {
						emit(provider.Message{Kind: provider.MessageText, Role: it.Message.Role, Time: it.Timestamp, Text: cmd})
						if it.UUID != "" {
							echoed[it.UUID] = struct{}{}
						}
					}
					if stdout != "" {
						emit(provider.Message{Kind: provider.MessageLifecycle, Time: it.Timestamp, Text: truncate(stdout, truncateLimit)})
					}
					continue
				}
				// Task-notification carrier 2 (issue #159): between-turns
				// delivery is a standalone user message whose plain-string
				// content leads with <task-notification> (no isMeta on these
				// events — compat §5; classified by trimmed prefix, exactly
				// like commandEcho above). Rendering is unchanged — it stays a
				// visible user text message — but it resolves the pending id
				// and takes the task-notification key, which derives working
				// just as user:text did before.
				if strings.HasPrefix(text, "<task-notification>") {
					emit(provider.Message{Kind: provider.MessageText, Role: it.Message.Role, Time: it.Timestamp, Text: text})
					resolveNotification(text)
					lastKey = "task-notification"
					continue
				}
				emit(provider.Message{Kind: provider.MessageText, Role: it.Message.Role, Time: it.Timestamp, Text: text})
				lastKey = it.Message.Role + ":text"
			case "thinking":
				think := strings.TrimSpace(blk.Thinking)
				if think == "" {
					continue
				}
				emit(provider.Message{Kind: provider.MessageText, Role: "assistant", Time: it.Timestamp, Text: think, Thinking: true})
				lastKey = "assistant:thinking"
			case "tool_use":
				// A dialog tool is a DIALOG message whether pending or resolved
				// (issue #56 decision 3): a resolved one carries the recorded
				// answer in Outcome so history renders a compact Q→A summary,
				// never the raw JSON chip it used to demote to. Only genuinely
				// pending dialogs set lastKey="dialog"; a resolved dialog
				// behaves like a resolved tool for state derivation — exactly
				// as its demoted chip did — and is NOT registered in byTool:
				// its Outcome is derived up front from the first pass, there
				// is no chip to back-patch when its tool_result event follows.
				// TaskStop removes its target from the pending set immediately
				// (issue #159) — belt-and-braces with the killed notification
				// that also arrives, sometimes enqueued BEFORE this line in
				// file order (line order ≠ causal order around
				// queue-operations), which set-delete tolerates either way.
				// Everything else about the TaskStop chip — emission, byTool
				// back-patch, lastKey — stays the ordinary tool path below.
				if blk.Name == "TaskStop" {
					if id := str(decodeToolInput(blk.Input)["task_id"]); id != "" {
						delete(pending, id)
					}
				}
				if d, ok := dialogFromToolUse(blk); ok {
					if res, resolved := resolutions[blk.ID]; resolved {
						d.Outcome = outcomeFor(d, res)
						emit(provider.Message{Kind: provider.MessageDialog, Time: it.Timestamp, Dialog: &d})
						lastKey = "tool_use"
						continue
					}
					emit(provider.Message{Kind: provider.MessageDialog, Time: it.Timestamp, Dialog: &d})
					lastKey = "dialog"
					continue
				}
				idx := emit(provider.Message{Kind: provider.MessageTool, Time: it.Timestamp, Tool: toolInfo(blk)})
				byTool[blk.ID] = idx
				lastKey = "tool_use"
			case "tool_result":
				if idx, ok := byTool[blk.ToolUseID]; ok {
					patchToolResult(msgs[idx].Tool, blk)
				}
				lastKey = "tool_result"
				// Verification backstop (issue #51 decision 3): a resolved
				// dialog tool with a recorded answer intent is checked against
				// the event's recorded outcome; a mismatch emits a lifecycle
				// warning immediately after the tool result. Advisory only —
				// it deliberately does not touch lastKey, so the warning never
				// alters state derivation.
				if intents != nil {
					if warn, ok := intents.verify(blk.ToolUseID, resolvedTool{
						toolUseResult: it.ToolUseResult, denialKind: it.ToolDenialKind,
					}); ok && warn != "" {
						emit(provider.Message{Kind: provider.MessageLifecycle, Time: it.Timestamp, Text: warn, Error: true})
					}
				}
			}
		}
	}

	return provider.Chat{Messages: msgs, State: deriveState(msgs, lastKey, len(pending) > 0), Cursor: seq}, used, nil
}

// commandEcho classifies (and parses) Claude Code's local-command breadcrumbs:
// the slash-command echo it writes when the operator runs a local command
// (`<command-name>…`/`<command-message>…`/`<command-args>…`, e.g. /clear,
// /rewind) and that command's captured output (`<local-command-stdout>…`).
// These carry no isMeta flag (compat.md §5); text is already trimmed, and tag
// order varies with leading whitespace between tags, so classification is a
// trimmed-prefix match and extraction is by tag, never by position.
//
// History: issue #45 DROPPED echoes entirely (they formerly derived `working`
// and stuck the composer on Interrupt after /clear — the state half of that
// fix stands, see foldTranscript: echoes never touch lastKey). Issue #51
// decision 2 reverses the rendering half: the operator's sent command is real
// conversational context, so the echo maps to a visible user text message
// showing the command line — cmd is "<command-name value>[ <command-args
// value>]" (e.g. "/clear", "/foo args") — and a non-empty stdout maps to a
// follow-up lifecycle message. An echo with no extractable command name (or
// an empty stdout) yields empty strings and renders nothing, degrading to the
// old drop. On 2.1.284 the output moved to a `system`/`local_command` event
// (foldTranscript's system case renders it, issue #79); the user
// `<command-name>` echo is still written, and this function still parses it.
func commandEcho(text string) (cmd, stdout string, isEcho bool) {
	switch {
	case strings.HasPrefix(text, "<local-command-stdout>"):
		return "", strings.TrimSpace(tagContent(text, "local-command-stdout")), true
	case strings.HasPrefix(text, "<command-name>"),
		strings.HasPrefix(text, "<command-message>"),
		strings.HasPrefix(text, "<command-args>"):
		cmd = strings.TrimSpace(tagContent(text, "command-name")) // carries the slash, live: "/clear"
		if cmd == "" {
			return "", "", true
		}
		if args := strings.TrimSpace(tagContent(text, "command-args")); args != "" {
			cmd += " " + args
		}
		return cmd, "", true
	}
	return "", "", false
}

// tagContent extracts the first <tag>…</tag> body from s, or "" — the minimal
// pull-by-tag parse the echo breadcrumbs need (they are flat, single-level
// pseudo-XML; a real parser would pin more than the coupling warrants).
func tagContent(s, tag string) string {
	open, close := "<"+tag+">", "</"+tag+">"
	i := strings.Index(s, open)
	if i < 0 {
		return ""
	}
	rest := s[i+len(open):]
	j := strings.Index(rest, close)
	if j < 0 {
		return ""
	}
	return rest[:j]
}

// deriveState reduces the transcript tail to one conversational state
// (issue #7 decision 11). A pending dialog dominates; otherwise the last
// content-bearing event decides: the assistant's own prose ends its turn
// (needs input), while a just-sent user message, a running tool, or a fresh
// tool result mean the agent is (about to be) working.
//
// pendingWork (issue #159) is the async hold: while background agents or
// workflows this session spawned are still running, the assistant's ended
// turn does NOT mean the operator's turn — the CLI re-invokes the model when
// the work completes — so assistant:text derives working instead of
// needs_input and no spurious push fires. Only that one edge is softened: an
// API error stays needs_input unconditionally (errors must surface past
// pending work), and structured live signals (spool dialog, registry
// waiting/busy — ReadChat's layered overlay, issue #79) already outrank
// whatever the transcript derives.
func deriveState(msgs []provider.Message, lastKey string, pendingWork bool) string {
	if len(msgs) == 0 {
		return provider.StateIdle
	}
	// A pending dialog is the last dialog message with Answerable-or-not; its
	// presence anywhere as the final content event means the agent is blocked.
	// Pending ONLY (issue #56 decision 3): an answered dialog (Outcome set)
	// stays a dialog message in history, and a transcript tail of one — the
	// retro-flushed tool_use whose tool_result event carries no message of its
	// own — means the agent just resumed, never that it is waiting.
	if last := msgs[len(msgs)-1]; last.Kind == provider.MessageDialog &&
		last.Dialog != nil && last.Dialog.Outcome == nil {
		return provider.StateQuestion
	}
	switch lastKey {
	case "assistant:text":
		if pendingWork {
			return provider.StateWorking
		}
		return provider.StateNeedsInput
	case "user:text", "tool_use", "tool_result", "assistant:thinking", "task-notification":
		return provider.StateWorking
	case "dialog":
		return provider.StateQuestion
	case "error":
		return provider.StateNeedsInput
	default:
		return provider.StateIdle
	}
}

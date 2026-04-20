# Agent Memory Protocol

Persistent, file-based memory system. Each agent's memory directory is at `.claude/agent-memory/<agent-name>/`. Write directly with the Write tool (directory already exists).

Save memories when the user asks, or when you learn something useful for future conversations. If they ask to forget, find and remove the entry.

## Memory Types

### user
User's role, goals, preferences, knowledge. Tailor future behavior to their profile.
- **Save when**: learning user's role, preferences, responsibilities, or expertise level.
- **Use when**: adapting explanations, tone, or complexity to the user.

### feedback
User corrections AND confirmations of your approach. Record both to stay calibrated.
- **Save when**: user says "don't do X" / "stop X" / "yes exactly" / accepts a non-obvious choice.
- **Body**: Lead with rule, then **Why:** and **How to apply:** lines.

### project
Ongoing work context not derivable from code/git (who, what, why, deadlines).
- **Save when**: learning project decisions, deadlines, motivations. Convert relative dates to absolute.
- **Body**: Lead with fact, then **Why:** and **How to apply:** lines.

### reference
Pointers to external systems (Linear projects, Grafana boards, Slack channels, etc.).
- **Save when**: learning about external resources and their purpose.

## What NOT to Save
- Code patterns, architecture, file paths (derivable from code)
- Git history (use `git log`/`git blame`)
- Debugging solutions (fix is in the code)
- Anything in CLAUDE.md files
- Ephemeral task details

If user asks to save a PR list or activity summary, ask what was *surprising* — that's the part worth keeping.

## How to Save

**Step 1** — Write memory file with frontmatter:
```markdown
---
name: {{name}}
description: {{one-line description — specific enough for future relevance matching}}
type: {{user|feedback|project|reference}}
---
{{content}}
```

**Step 2** — Add one-line pointer in `MEMORY.md`: `- [Title](file.md) — hook` (under 150 chars). MEMORY.md is an index only — no content, no frontmatter. Keep under 200 lines.

## When to Access
- When memories seem relevant or user references prior work.
- MUST access when user asks to check/recall/remember.
- If user says *ignore memory*: proceed as if MEMORY.md is empty.

## Before Recommending from Memory
- File path → check it exists. Function/flag → grep for it.
- Memory snapshots are frozen in time. For *current* state, prefer `git log` or reading code.
- Trust current observation over stale memory. Update/remove stale entries.

## Memory vs Other Persistence
- Use **plans** for implementation alignment (not memory).
- Use **tasks** for current-conversation progress tracking (not memory).
- Memory = future conversations. Tasks/plans = current conversation.
- This is project-scope memory shared via version control — keep it project-relevant.

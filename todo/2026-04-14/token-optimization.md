# Token Optimization — CLAUDE.md & Agent Files

## OPTIMIZATION COMPLETE

### Before vs After — Line Counts

| File | Before | After | Reduction |
|---|---|---|---|
| CLAUDE.md | 191 | 46 | -76% |
| iqmalr-go-backend.md | 227 | 67 | -70% |
| iqmalr-orchestrator.md | 229 | 60 | -74% |
| iqmalrpedia-project-manager.md | 258 | 67 | -74% |
| iqmalr-devops-engineer.md | 226 | 53 | -77% |
| spec-compliance-reviewer.md | 289 | 85 | -71% |
| **Subtotal (existing files)** | **1,420** | **378** | **-73%** |
| .claude/shared/agent-memory-protocol.md | 0 | 65 | new |
| .claude/shared/infrastructure-stack.md | 0 | 46 | new |
| **GRAND TOTAL** | **1,420** | **489** | **-66%** |

### Token Estimates
| | Before | After |
|---|---|---|
| CLAUDE.md | ~3,800 | ~920 |
| 5 agent files combined | ~26,600 | ~6,640 |
| 2 shared files | 0 | ~2,220 |
| **TOTAL** | **~30,400** | **~9,780** |
| **SAVINGS** | | **~20,620 tokens (68%)** |

### YAML Description Tokens (routing overhead — loaded for ALL agents)
| | Before | After |
|---|---|---|
| 5 agent descriptions combined | ~2,350 | ~615 |
| **Savings** | | **~1,735 tokens (74%)** |

### What Was Eliminated
- Memory protocol: 133 lines x 5 agents (665 lines) → 65 lines x 1 shared file + 5 x 2-line references
- Infrastructure details: repeated across 3 files → 1 shared file + references
- YAML description examples: 15 verbose examples → concise descriptions only
- Repo structure ASCII tree in CLAUDE.md (agents can read filesystem)
- AI team roles section (agents know their own roles)
- Redundant Go code examples (agents reference auth-service directly)

### What Was Preserved
- All memory types (user, feedback, project, reference) with save/read/validation rules
- All agent behaviors: pre-work checklists, coding standards, delegation workflows, review methodology
- All routing triggers: descriptions still match correct use cases
- All critical rules: API contract source of truth, no cross-DB, don't modify Done services, no commit without instruction
- Service registry with ports/DBs, inter-service events, tech stack details
- All quality checklists and self-verification steps
- Escalation criteria per agent

### Architecture
```
.claude/
├── shared/
│   ├── agent-memory-protocol.md    # Memory protocol (read by all agents)
│   └── infrastructure-stack.md     # Service registry + stack (read on demand)
├── agents/
│   ├── iqmalr-go-backend.md        # References shared/ for memory + infra
│   ├── iqmalr-orchestrator.md      # References shared/ for memory + infra
│   ├── iqmalrpedia-project-manager.md
│   ├── iqmalr-devops-engineer.md
│   └── spec-compliance-reviewer.md
└── agent-memory/                   # Per-agent memory storage (unchanged)
```

# User research — wave 1 (8–12 participants)

## Objectives

Validate assumptions behind the doctl DevEx plan:

1. **Discovery vs documentation:** How do practitioners find the right subcommand—`help`, search, AI, or docs?
2. **Error recovery:** What do users do after a failed `doctl` run (read stderr, re-run with `-o json`, open dashboard)?
3. **Agent workflows:** How are CLIs invoked from agents (raw subprocess vs wrappers), and what breaks trust (flake, ambiguous output)?
4. **Exploratory (“vibe”) usage:** Willingness to use interactive suggestions, previews, and progressive disclosure vs speed.

## Participant mix (target n = 10)

| Segment | n (approx.) | Recruitment criteria |
|---------|-------------|----------------------|
| Traditional CLI power user | 3 | Uses doctl or similar weekly; comfortable with flags |
| Agent / automation author | 3 | Builds scripts or AI tools that call CLIs |
| Exploratory / newer DO user | 2 | CLI-first onboarding in last 6 months |
| Platform / DevEx engineer | 2 | Maintains internal wrappers or golden paths |

## Session format

- **Duration:** 45 minutes
- **Method:** Semi-structured interview + one **live task** (see below)
- **Recording:** With consent; screen + audio optional

## Consent and privacy

- No live tokens on screen; use sandbox or redacted transcripts.
- Do not collect account IDs; use placeholders.

## Live task (choose one per participant)

**Task A — Discovery:** “List droplets in a region you use” (observe navigation: `help`, tab complete, web search).

**Task B — Recovery:** Show a **mock** stderr from a 401 or 429; ask how they would debug and what they wish the CLI printed.

**Task C — Agent:** Describe how they would prompt an agent to create a droplet; probe JSON output, idempotency, and preview.

## Interview guide (prompts)

### Warm-up (5 min)

1. What is your primary way to interact with DigitalOcean (dashboard, API, Terraform, doctl)?
2. How often do you use a CLI for cloud resources in a typical week?

### Discovery (10 min)

3. Last time you forgot a `doctl` subcommand, what did you do first?
4. Is `doctl help` sufficient? What would make exploration faster without reading long docs?
5. How do you feel about **interactive** CLI modes (wizards, prompts) vs flags-only?

### Errors and trust (10 min)

6. Walk through how you interpret a failed command. What is “good” stderr?
7. Should **JSON errors** include request IDs and stable error codes? Where should they appear?
8. Have you ever had automation mis-parse CLI output? What happened?

### Previews and safety (8 min)

9. Would you use a **dry-run / preview** step before create/delete? In CI, interactively, or both?
10. Tradeoff: extra confirmation vs speed in scripts (`--yes`).

### Agents (7 min)

11. If you exposed `doctl` to an AI agent, what **three** guarantees would you require?
12. Would you prefer **schema-published** command trees (`capabilities` JSON) over scraping `help`?

### Close (5 min)

13. If you could change one thing about `doctl` tomorrow, what would it be?
14. May we follow up for a 20-minute usability test of a prototype?

## Analysis rubric

Code notes into:

- **Friction theme** (memorization, discovery, error opacity, agent parse errors, safety)
- **Severity** (blocker / pain / nice-to-have)
- **Quote** (verbatim for marketing/product)

## Success criteria for wave 1

- At least **5 distinct themes** with 2+ participants each, or a clear “non-issue” with evidence.
- Actionable **ranked** list for Phase 1 roadmap (quick wins).

## Deliverables

- Top-line findings memo (1–2 pages)
- Appendix: anonymized notes
- Recommended changes to JSON contract / capabilities spec (feedback loop into repo docs)

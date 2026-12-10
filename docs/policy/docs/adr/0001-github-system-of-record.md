---
status: accepted
---

# Use GitHub as the workflow system of record

Use GitHub for this project's work items, documentation, and pull requests, so work and decisions have one authoritative home. The development policy was originally derived from `agross/dev` and is now maintained independently in this repository. Interactive work may start from a direct human request without a matching issue; record its scope and evidence in the conversation and resulting pull request. Apply `interactive-agent` to any issue tracking interactive work so Hermes excludes it, even when `ready-for-agent` is also present. Unattended implementation requires `ready-for-agent` and absence of `interactive-agent`. The human owner retains merges and production release decisions.

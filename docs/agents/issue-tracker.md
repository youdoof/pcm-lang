# Issue tracker: local Markdown

One directory per feature under `.scratch/<feature-slug>/`. It's Git-ignored, so a fresh clone has none of it.

- **Spec:** `spec.md`
- **Tickets:** one file per ticket at `issues/<NN>-<slug>.md`, numbered from `01`
- **Triage state:** exactly one plain `Status: <label>` line near the top of the file (labels in `triage-labels.md`)
- **Comments:** appended at the bottom under `## Comments`
- **Publish:** when a skill says "publish to the issue tracker", create the file, and the directory if needed
- **Fetch:** when a skill says "fetch the ticket", read the file at the path or number the user gives

## Wayfinding (`/wayfinder`)

- **Map:** `.scratch/<effort>/map.md`, with Notes / Decisions-so-far / Fog sections
- **Child ticket:** `issues/NN-<slug>.md`, with the question in the body. A `Type:` line holds `research`, `prototype`, `grilling` or `task`. `Status:` is `claimed` or `resolved`.
- **Blocking:** a `Blocked by: NN, NN` line. The ticket is unblocked once every ticket it lists is `resolved`.
- **Frontier:** open, unblocked, unclaimed tickets. The lowest number wins.
- **Claim:** set `Status: claimed` and save before doing any work.
- **Resolve:** append the answer under `## Answer`, set `Status: resolved`, then add a gist and link to the map's Decisions-so-far.

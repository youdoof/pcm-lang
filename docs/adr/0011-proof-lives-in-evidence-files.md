# Proof lives in evidence files, not on the pages

The pages used to state a fact and its proof in the same sentences: build, date, setup and result. Readers who only wanted to write a script had to read around it. Runs are now recorded in `docs/evidence/`, one file per page, and the page keeps a short label with a link. The files are on GitHub and are not part of the site.

## Considered Options

- **Proof in place.** Rejected. It keeps claim and proof together, but the pages read like test reports.
- **One file per test session, linked from many pages.** Rejected. It matches how runs are made, but a reader who follows a link lands in a long log.
- **A recorded run for every statement.** Rejected. Much of what the maintainer knows comes from years of use. It gets its own label, Known from use, instead of waiting or being called observed.

## Consequences

- A claim and its proof can drift apart. `make verify` checks that the links between them work; people check that the proof fits.
- A new Observed in CALYPSO statement needs a change in two files.

# Site addresses carry no CALYPSO version

The docs site covers CALYPSO 2021 only, but its addresses do not say so:
`/pcm-lang/reference/control-flow/` always means CALYPSO 2021. If a later
version is ever covered, its pages get a prefix, such as
`/pcm-lang/2022/reference/control-flow/`, and the existing addresses keep their
meaning. This keeps addresses short, and a link someone saved never starts
describing a different version.

## Considered Options

- **The version in every address from the start**, such as
  `/pcm-lang/2021/reference/control-flow/`. Rejected. It is explicit, but it
  lengthens every address for a second version that may never come.
- **Addresses without a version that always show the newest one.** Rejected. A
  saved link would silently change from 2021 behavior to another version's.

## Consequences

- Every Reference page must say "CALYPSO 2021" visibly, because the address does
  not.
- If a later version is added, the shortest addresses still lead to 2021, not to
  the newest version.
- Differences between versions can still be noted on the existing pages instead
  of adding a prefix. This decision does not choose between the two.
- Tool guides never carry a CALYPSO version in their address.

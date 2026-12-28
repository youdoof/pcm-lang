# clearParameter

## Behavior

`clearParameter()` clears temporary values and normally keeps stored plan definitions. A plan configured to use older behavior can lose its stored plan definitions as well; that compatibility case is unverified (not verified on an installed 2021 build). The CALYPSO 2021 PCM manual says the no-argument call keeps parameters entered directly in the plan; see “PCM functions: Measurement-specific and measurement plan-specific functions” (`clearParameter`, p. 1-84).

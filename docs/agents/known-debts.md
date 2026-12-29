# Known debts

Places where the linter knowingly falls short. These are follow-up candidates: each one gets its own ticket.

- **Text slots:** some slots still go through the masked scan for the string-index and expression-shape checks: a case line with a match that does not parse, any condition slot the parser rejects (or an `if` header with text after `then`), and a `for` header the verdict faults or that holds a name like `a$b`. A condition slot that parses, a sound `for` header's fields, and a case line's matches are read from their trees; a `goto` line is never read as an expression. The read advisory reads the same trees, and a slot with no tree is its per-stop note.
- **Names with `$`, `:` or a comma:** a slot that holds one (`a$b`) gets a verdict and no tree, so the tree checks and the read advisory skip it. Giving it a tree adds findings, so it waits for a minor release.
- **Target index:** a parse failure in the target-index slot is recorded as a limitation and not reported.

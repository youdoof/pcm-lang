---
name: strElement
group: String Handling
task: Search and cut Strings
description: "One element of a text that a separator divides, chosen by its position."
calls:
  - strElement(index, separator, text)
arguments:
  - name: index
  - name: separator
  - name: text
labels: [Documented, Observed in CALYPSO]
manual: p. 1-66
old_notes: "Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). **Documented:** the manual’s second example, `strElement(4,\"e\",\"here,we,are,again\")`, prints `ar` (p. 1-66). This page counts `,ar` as the fourth element, because splitting at every `e` gives `h`, `r`, `,w`, `,ar`, and `,again`."
old_citation: "“Character string functions in PCM” (p. 1-66)"
---

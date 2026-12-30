---
name: lowerableRT
group: CMM Access
task: Rotary table
description: "Raises or lowers the lowerable rotary table, or returns its status."
calls:
  - lowerableRT(action)
arguments:
  - name: action
labels: [Documented]
manual: p. 1-114
old_notes: "`action` is `\"UP\"`, `\"DOWN\"` or `\"STATUS\"`. Without a lowerable rotary table, the call returns 9999 (p. 1-115). The manual’s syntax line prints a stray degree sign before the name."
old_citation: "“PCM functions: CMM-specific functions and travel commands” (p. 1-114)"
---

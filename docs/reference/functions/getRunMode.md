---
name: getRunMode
group: CMM Access
task: Run state
description: Tells you whether the CMM is in a given run state.
calls:
  - getRunMode(state)
arguments:
  - name: state
    type: String
    text: The name of the state, such as `"simulation"`. The names are listed under Notes.
returns:
  type: Boolean
  text: "`true` if the CMM is in that state."
labels: [Documented]
manual: p. 1-113
---

## Notes

- These are the names for `state`, and when each one gives `true`:
  - `"inspectionRunning"`: a measurement plan runs automatically
  - `"cmmCNC"`: CMM CNC
  - `"autoRun"`: AutoRun
  - `"aai"`: AAI
  - `"F9Start"`: the run was started with F9 on the control console
  - `"subsequentEvaluation"`: Subsequent Evaluation
  - `"simulation"`: Simulation
  - `"manCNC"`: manual CNC mode
  - `"planSimulation"`: measurement plan simulation

# upBeat® Visual Report Benchmark — run summary

**MOCK RESULTS: scripted scorer fixtures built from the answer key. These are NOT model results.**

- Created: 2026-12-03T16:30:04Z
- Seed 42, 1 pair(s) per family, difficulty standard, families window_strip, trend_alignment, date_disambiguation

| Model | Scope | Case accuracy | Paired accuracy | Wrong | Invalid | Provider errors | Failed pairs repeating a choice |
|---|---|---|---|---|---|---|---|
| MOCK-oracle | all | 6/6 (100.0%) | 3/3 (100.0%) | 0 | 0 | 0 | 0 |
| MOCK-oracle | window_strip | 2/2 (100.0%) | 1/1 (100.0%) | 0 | 0 | 0 | 0 |
| MOCK-oracle | trend_alignment | 2/2 (100.0%) | 1/1 (100.0%) | 0 | 0 | 0 | 0 |
| MOCK-oracle | date_disambiguation | 2/2 (100.0%) | 1/1 (100.0%) | 0 | 0 | 0 | 0 |
| MOCK-sticky | all | 3/6 (50.0%) | 0/3 (0.0%) | 3 | 0 | 0 | 3 |
| MOCK-sticky | window_strip | 1/2 (50.0%) | 0/1 (0.0%) | 1 | 0 | 0 | 1 |
| MOCK-sticky | trend_alignment | 1/2 (50.0%) | 0/1 (0.0%) | 1 | 0 | 0 | 1 |
| MOCK-sticky | date_disambiguation | 1/2 (50.0%) | 0/1 (0.0%) | 1 | 0 | 0 | 1 |

Accuracy denominators include invalid replies and provider errors.

## Failures

- MOCK-sticky · window_strip · t-7a4fca967d81 · expected C · wrong · `D`
- MOCK-sticky · trend_alignment · t-65e429c3d155 · expected C · wrong · `A`
- MOCK-sticky · date_disambiguation · t-84a927b7094e · expected A · wrong · `D`

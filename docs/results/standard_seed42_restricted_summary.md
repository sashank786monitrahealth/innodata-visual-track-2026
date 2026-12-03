# upBeat® Visual Report Benchmark — run summary

**Live model results from Vertex AI.**

- Created: 2026-12-03T16:55:58Z
- Seed 42, 30 pair(s) per family, difficulty standard, families window_strip, trend_alignment, date_disambiguation

- Answer mode: **restricted** (reply constrained to A-D by structured output)

| Model | Scope | Case accuracy | Paired accuracy | Wrong | Invalid | Provider errors | Failed pairs repeating a choice |
|---|---|---|---|---|---|---|---|
| gemini-3.8-flash | all | 180/180 (100.0%) | 90/90 (100.0%) | 0 | 0 | 0 | 0 |
| gemini-3.8-flash | window_strip | 60/60 (100.0%) | 30/30 (100.0%) | 0 | 0 | 0 | 0 |
| gemini-3.8-flash | trend_alignment | 60/60 (100.0%) | 30/30 (100.0%) | 0 | 0 | 0 | 0 |
| gemini-3.8-flash | date_disambiguation | 60/60 (100.0%) | 30/30 (100.0%) | 0 | 0 | 0 | 0 |
| gemini-3.5-flash-lite | all | 123/180 (68.3%) | 50/90 (55.6%) | 57 | 0 | 0 | 25 |
| gemini-3.5-flash-lite | window_strip | 60/60 (100.0%) | 30/30 (100.0%) | 0 | 0 | 0 | 0 |
| gemini-3.5-flash-lite | trend_alignment | 13/60 (21.7%) | 0/30 (0.0%) | 47 | 0 | 0 | 18 |
| gemini-3.5-flash-lite | date_disambiguation | 50/60 (83.3%) | 20/30 (66.7%) | 10 | 0 | 0 | 7 |

Accuracy denominators include invalid replies and provider errors.

## Failures

- gemini-3.5-flash-lite · trend_alignment · t-65e429c3d155 · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-081cb2490fcc · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-139e355f489f · expected B · wrong · `C`
- gemini-3.5-flash-lite · trend_alignment · t-aa3b1a7223e9 · expected D · wrong · `B`
- gemini-3.5-flash-lite · trend_alignment · t-a31b8bdf5c3a · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-b12bf551d52f · expected D · wrong · `C`
- gemini-3.5-flash-lite · trend_alignment · t-046c928c7beb · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-53a32c87fd54 · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-390fe9fc3e90 · expected A · wrong · `C`
- gemini-3.5-flash-lite · trend_alignment · t-b9782bd022d2 · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-05de0505b677 · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-2f15d63e95d8 · expected D · wrong · `B`
- gemini-3.5-flash-lite · trend_alignment · t-3c8d0be0a842 · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-64c6ea892fd5 · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-7916f67b28c3 · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-0210f788fbe4 · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-88b5b1ea196c · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-b49768df7ae8 · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-bc45aa28f0a6 · expected C · wrong · `B`
- gemini-3.5-flash-lite · trend_alignment · t-bf9b3da87cef · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-781c34a2898c · expected C · wrong · `B`
- gemini-3.5-flash-lite · trend_alignment · t-d4cc395175a5 · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-67e9b024aceb · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-a1169d044a94 · expected A · wrong · `D`
- gemini-3.5-flash-lite · trend_alignment · t-0ed98120b03d · expected B · wrong · `D`
- gemini-3.5-flash-lite · trend_alignment · t-7ce15f8bb78d · expected C · wrong · `B`
- gemini-3.5-flash-lite · trend_alignment · t-268c14192a77 · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-31447ad8c833 · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-13f2c41977cf · expected A · wrong · `B`
- gemini-3.5-flash-lite · trend_alignment · t-9c537e6081ce · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-0d6385e50d1f · expected B · wrong · `D`
- gemini-3.5-flash-lite · trend_alignment · t-e7ce3d8a6991 · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-4812644b1c68 · expected C · wrong · `B`
- gemini-3.5-flash-lite · trend_alignment · t-30a9f4fa18da · expected D · wrong · `C`
- gemini-3.5-flash-lite · trend_alignment · t-ea36e115ccc6 · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-bc8a9f4a10f9 · expected C · wrong · `B`
- gemini-3.5-flash-lite · trend_alignment · t-4faa6dc9ec6e · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-1cb4aa791953 · expected A · wrong · `C`
- gemini-3.5-flash-lite · trend_alignment · t-f7f69f3856c2 · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-c3d0a0fb67a4 · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-ffeda45b965c · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-96a96db48925 · expected B · wrong · `D`
- gemini-3.5-flash-lite · trend_alignment · t-a5bb8b8cc802 · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-06f5f0e1b9a5 · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-26b5d95299c0 · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-ad5ec72a7b74 · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-c977fa45eea7 · expected D · wrong · `A`
- gemini-3.5-flash-lite · date_disambiguation · t-56d81bfd24e4 · expected D · wrong · `A`
- gemini-3.5-flash-lite · date_disambiguation · t-f638ad93972f · expected D · wrong · `A`
- gemini-3.5-flash-lite · date_disambiguation · t-e20075c4b38a · expected D · wrong · `C`
- gemini-3.5-flash-lite · date_disambiguation · t-2c80cd61a656 · expected B · wrong · `C`
- gemini-3.5-flash-lite · date_disambiguation · t-25bc457c2fca · expected D · wrong · `A`
- gemini-3.5-flash-lite · date_disambiguation · t-bf2c513b4e5e · expected C · wrong · `A`
- gemini-3.5-flash-lite · date_disambiguation · t-1e03e834abb1 · expected C · wrong · `A`
- gemini-3.5-flash-lite · date_disambiguation · t-a693d051cf84 · expected D · wrong · `A`
- gemini-3.5-flash-lite · date_disambiguation · t-26c0b5df3501 · expected C · wrong · `A`
- gemini-3.5-flash-lite · date_disambiguation · t-c6a3c389f5b8 · expected D · wrong · `B`

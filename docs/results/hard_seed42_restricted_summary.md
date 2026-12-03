# upBeat® Visual Report Benchmark — run summary

**Live model results from Vertex AI.**

- Created: 2026-12-03T17:08:49Z
- Seed 42, 30 pair(s) per family, difficulty hard, families window_strip, trend_alignment, date_disambiguation

- Answer mode: **restricted** (reply constrained to A-D by structured output)

| Model | Scope | Case accuracy | Paired accuracy | Wrong | Invalid | Provider errors | Failed pairs repeating a choice |
|---|---|---|---|---|---|---|---|
| gemini-3.8-flash | all | 180/180 (100.0%) | 90/90 (100.0%) | 0 | 0 | 0 | 0 |
| gemini-3.8-flash | window_strip | 60/60 (100.0%) | 30/30 (100.0%) | 0 | 0 | 0 | 0 |
| gemini-3.8-flash | trend_alignment | 60/60 (100.0%) | 30/30 (100.0%) | 0 | 0 | 0 | 0 |
| gemini-3.8-flash | date_disambiguation | 60/60 (100.0%) | 30/30 (100.0%) | 0 | 0 | 0 | 0 |
| gemini-3.5-flash-lite | all | 123/180 (68.3%) | 50/90 (55.6%) | 57 | 0 | 0 | 13 |
| gemini-3.5-flash-lite | window_strip | 57/60 (95.0%) | 27/30 (90.0%) | 3 | 0 | 0 | 0 |
| gemini-3.5-flash-lite | trend_alignment | 17/60 (28.3%) | 3/30 (10.0%) | 43 | 0 | 0 | 9 |
| gemini-3.5-flash-lite | date_disambiguation | 49/60 (81.7%) | 20/30 (66.7%) | 11 | 0 | 0 | 4 |

Accuracy denominators include invalid replies and provider errors.

## Failures

- gemini-3.5-flash-lite · window_strip · t-49af99535bdd · expected D · wrong · `B`
- gemini-3.5-flash-lite · window_strip · t-06f30a39b869 · expected D · wrong · `A`
- gemini-3.5-flash-lite · window_strip · t-1739e30ea605 · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-14d5f6c9f431 · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-392996b4e2bd · expected A · wrong · `C`
- gemini-3.5-flash-lite · trend_alignment · t-6ec27ed48f6d · expected C · wrong · `B`
- gemini-3.5-flash-lite · trend_alignment · t-45d101f3b71f · expected B · wrong · `C`
- gemini-3.5-flash-lite · trend_alignment · t-174780652f6b · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-aadc9dba80fa · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-b1ae818eb387 · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-9b2537f2aa5e · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-807e592243ce · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-3c865b28a105 · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-cec6900a971b · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-ea9006c49f5f · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-0e218aad66b2 · expected A · wrong · `B`
- gemini-3.5-flash-lite · trend_alignment · t-2d99fd9964de · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-1b3cf57b00ff · expected A · wrong · `D`
- gemini-3.5-flash-lite · trend_alignment · t-75bdaacf4f64 · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-ae92fb9e08b5 · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-aebc8c4542c9 · expected A · wrong · `C`
- gemini-3.5-flash-lite · trend_alignment · t-d34c3352e98c · expected B · wrong · `C`
- gemini-3.5-flash-lite · trend_alignment · t-2e8f11e76254 · expected D · wrong · `B`
- gemini-3.5-flash-lite · trend_alignment · t-288c0baad89c · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-814237a76c3e · expected B · wrong · `D`
- gemini-3.5-flash-lite · trend_alignment · t-031ba91d4a2a · expected B · wrong · `C`
- gemini-3.5-flash-lite · trend_alignment · t-2ae1260ace30 · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-3ce71f407093 · expected A · wrong · `C`
- gemini-3.5-flash-lite · trend_alignment · t-ed4f40e5631c · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-c12a1f5c143a · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-b08cb78d9c13 · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-0081ce09a06e · expected A · wrong · `B`
- gemini-3.5-flash-lite · trend_alignment · t-13310f6ba549 · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-7300e77e0f99 · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-8869e930f7dc · expected C · wrong · `B`
- gemini-3.5-flash-lite · trend_alignment · t-1aaedb281e5a · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-8b8f7206990b · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-a4fbd8e1ff17 · expected D · wrong · `C`
- gemini-3.5-flash-lite · trend_alignment · t-44a969e14819 · expected B · wrong · `C`
- gemini-3.5-flash-lite · trend_alignment · t-4a6a029a800c · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-9f29afc2557b · expected D · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-addd5e394414 · expected C · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-ed7aea93e3d9 · expected A · wrong · `B`
- gemini-3.5-flash-lite · trend_alignment · t-1169505d8598 · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-47e8269e7ee3 · expected B · wrong · `A`
- gemini-3.5-flash-lite · trend_alignment · t-fd8f77406a11 · expected D · wrong · `A`
- gemini-3.5-flash-lite · date_disambiguation · t-5ecd5f06f416 · expected C · wrong · `B`
- gemini-3.5-flash-lite · date_disambiguation · t-54a856ed204b · expected D · wrong · `A`
- gemini-3.5-flash-lite · date_disambiguation · t-3109ea604e32 · expected D · wrong · `A`
- gemini-3.5-flash-lite · date_disambiguation · t-1baa9f6b5a8a · expected D · wrong · `B`
- gemini-3.5-flash-lite · date_disambiguation · t-6cf2a255bf2e · expected D · wrong · `C`
- gemini-3.5-flash-lite · date_disambiguation · t-6709b03a46b0 · expected D · wrong · `B`
- gemini-3.5-flash-lite · date_disambiguation · t-1134108508bc · expected D · wrong · `C`
- gemini-3.5-flash-lite · date_disambiguation · t-c6db8f7f8b52 · expected D · wrong · `A`
- gemini-3.5-flash-lite · date_disambiguation · t-27766d557a0d · expected C · wrong · `A`
- gemini-3.5-flash-lite · date_disambiguation · t-42566fcdb119 · expected D · wrong · `A`
- gemini-3.5-flash-lite · date_disambiguation · t-b3d8f8bc8db0 · expected B · wrong · `A`

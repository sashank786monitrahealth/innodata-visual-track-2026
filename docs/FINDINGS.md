# Model findings

Live Vertex AI runs, 3 December 2026. Seed 42, 30 pairs per family, 180 images per
difficulty, both models on identical task IDs and identical images (image hashes
match across conditions), location `global`, default model settings, strict
grading. Two conditions: **free-form** replies and replies **restricted** to A–D by
structured output. 1,440 requests in the four full runs, no provider errors.

Run summaries: free-form [standard](results/standard_seed42_summary.md) and
[hard](results/hard_seed42_summary.md); restricted
[standard](results/standard_seed42_restricted_summary.md) and
[hard](results/hard_seed42_restricted_summary.md).

## Headline

| Model | Condition | Standard: cases | Standard: pairs | Hard: cases | Hard: pairs |
|---|---|---|---|---|---|
| gemini-3.8-flash | free-form | 175/180 (97.2%) | 85/90 (94.4%) | 173/180 (96.1%) | 83/90 (92.2%) |
| gemini-3.8-flash | restricted | 180/180 (100%) | 90/90 (100%) | 180/180 (100%) | 90/90 (100%) |
| gemini-3.5-flash-lite | free-form | 20/180 (11.1%) | 2/90 (2.2%) | 25/180 (13.9%) | 1/90 (1.1%) |
| gemini-3.5-flash-lite | restricted | 123/180 (68.3%) | 50/90 (55.6%) | 123/180 (68.3%) | 50/90 (55.6%) |

## Restricted condition by family

| Model | Difficulty | Family | Case accuracy | Paired accuracy | Wrong | Invalid |
|---|---|---|---|---|---|---|
| gemini-3.8-flash | both | each of the three | 60/60 | 30/30 | 0 | 0 |
| gemini-3.5-flash-lite | standard | window_strip | 60/60 | 30/30 | 0 | 0 |
| | | trend_alignment | 13/60 | 0/30 | 47 | 0 |
| | | date_disambiguation | 50/60 | 20/30 | 10 | 0 |
| gemini-3.5-flash-lite | hard | window_strip | 57/60 | 27/30 | 3 | 0 |
| | | trend_alignment | 17/60 | 3/30 | 43 | 0 |
| | | date_disambiguation | 49/60 | 20/30 | 11 | 0 |

## Strengths

- **gemini-3.8-flash answered all 360 restricted cases correctly**, including the
  12 images whose free-form replies had been invalid. It gave no wrong letter in
  either condition.
- **gemini-3.5-flash-lite is strong at window-to-strip matching** when the format
  is enforced: 117/120 images, 57/60 pairs.

## Weaknesses

- **Trend alignment, flash-lite:** 30/120 correct (25%), the rate expected from
  picking one of four at random, and 3/60 pairs. Of the 90 wrong choices, 42 were
  the event with a rise just *before* it, 39 the event followed by a *fall*, and 9
  a flat event. This pattern is consistent with noticing a large heart-rate change
  but not placing its direction or timing relative to the marker. It also leaned
  to letter A (73 of 120 choices; A was correct 27 times).
- **Date disambiguation, flash-lite:** 99/120 images, 40/60 pairs. Of 21 errors,
  10 had the right time on the wrong date, 8 the right date at the wrong time, and
  3 had both wrong.
- **Window-to-strip, flash-lite:** all 3 errors were on `hard`.
- **Format compliance in free-form:** flash-lite ignored "Reply with A, B, C, or D"
  in 310 of 360 replies, including all 120 trend replies. gemini-3.8-flash did so in
  12 of 360, 11 of them on trend alignment.

## One failure in detail

Task `t-65e429c3d155`, standard, restricted. Event C (12:40) is followed by a rise
of 32 bpm in 20 minutes: expected **C**. Event A (10:55) sits at the top of a spike:
a 32 bpm rise before it and a 30 bpm fall after it. gemini-3.8-flash answered **C**;
gemini-3.5-flash-lite answered **A**.

![Trend alignment page where flash-lite chose the event after a rise](results/example_trend_failure.png)

## What changing the condition did (flash-lite)

Of its 310 invalid free-form replies, the same images under restriction gave 199
correct and 111 wrong answers. Free-form flash-lite scores therefore mostly
reflect format, not its choice on the image.

Restriction is not a pure format switch. In restricted runs flash-lite returned one
output token per request and reported no reasoning tokens, so it answered without
written or internal reasoning. Its restricted scores describe **direct
answering**. They do not show what it could reach by reasoning first and then
giving a clean letter. gemini-3.8-flash reported about 131,900 reasoning tokens
over its 360 restricted requests (about 370 each).

## Execution metrics

| Model | Condition | Difficulty | Median latency | 95th percentile | Input tokens | Output tokens | Reasoning tokens |
|---|---|---|---|---|---|---|---|
| gemini-3.8-flash | free-form | standard | 4.7 s | 8.0 s | 198,180 | 1,374 | not recorded |
| gemini-3.8-flash | free-form | hard | 5.8 s | 25.0 s | 198,180 | 1,612 | not recorded |
| gemini-3.8-flash | restricted | standard | 5.8 s | 19.8 s | 199,440 | 161 | 57,285 |
| gemini-3.8-flash | restricted | hard | 5.0 s | 24.8 s | 199,440 | 174 | 74,612 |
| gemini-3.5-flash-lite | free-form | standard | 2.0 s | 2.9 s | 198,180 | 31,562 | not recorded |
| gemini-3.5-flash-lite | free-form | hard | 1.8 s | 2.6 s | 198,180 | 32,632 | not recorded |
| gemini-3.5-flash-lite | restricted | standard | 1.5 s | 2.3 s | 199,440 | 180 | 0 reported |
| gemini-3.5-flash-lite | restricted | hard | 1.4 s | 2.0 s | 199,440 | 180 | 0 reported |

180 requests per row, measured at the client with 4 requests in flight. Token counts
are as reported by the API.

## Partial check of invalid free-form replies (flash-lite)

Saved replies are cut off at 500 characters, usually before the conclusion. In the
window and date families, where the visible text stated a time next to "shaded
window", it matched the true window (standard: 38 window and 28 date replies; hard:
24 window and 23 date replies; 10 minutes tolerance). Stated dates also matched
(28 standard, 27 hard). This checks an early reading step only, not the final
answer.

Taking the first bold letter of an invalid reply would be unsafe: of 13 replies
that opened that way, 10 matched the expected answer, and some went on to question
their own opening letter. They remain invalid.

## What this means for the benchmark

- The benchmark separates the two models in both conditions, and the three families
  separate different skills for flash-lite.
- **It does not yet find a visual weakness in gemini-3.8-flash.** Neither `hard` nor
  either condition produced a wrong letter. A more demanding setting is needed.
- `hard` did not lower flash-lite's restricted total (123/180 at both levels).
- One seed and 30 pairs per family per difficulty; treat small differences as noise.

## Reproducing

```bash
export GOOGLE_CLOUD_PROJECT=YOUR_PROJECT_ID VERTEX_LOCATION=global
go run ./cmd/factory eval -mode live -seed 42 -pairs 30 -out out/live-standard
go run ./cmd/factory eval -mode live -seed 42 -pairs 30 -difficulty hard -out out/live-hard
go run ./cmd/factory eval -mode live -answer-mode restricted -seed 42 -pairs 30 -out out/restricted-standard
go run ./cmd/factory eval -mode live -answer-mode restricted -seed 42 -pairs 30 -difficulty hard -out out/restricted-hard
```

Each command makes 360 billed requests. Model replies can differ between runs.

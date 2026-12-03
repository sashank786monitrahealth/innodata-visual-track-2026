# Technical explanation

## Practical impact

Tools that read ambulatory reports for people (summarisers, report assistants,
automated checks) have to connect separate parts of a page: a marker on a
timeline, the strip carrying that timestamp, a trend plot. If a model links the
wrong strip to an event, everything it says afterwards describes the wrong moment.
This benchmark measures that linking step with answers computed in advance, on
synthetic pages that can be shared and regenerated without patient data. It is a
screening test for a capability, not evidence that any model is fit for clinical
use.

## Core assumptions

- Linking page elements is a necessary skill for report reading, and can be tested
  without asking for clinical interpretation.
- A pair of images that differ only in the decisive detail, and need different
  answers, separates reading the page from guessing or repeating a letter.
- A reply that is not a lone letter is a failure of the requested format. It is
  reported as invalid, separately from a wrong answer.
- Typed scene data is the ground truth. No model takes part in creating or grading
  answers.

## Model choice

The defaults are two tiers of the same family on Vertex AI: `gemini-3.8-flash` and
the lighter `gemini-3.5-flash-lite`. The practical question is whether the cheaper,
faster tier is good enough for this task. Both accept an image and text through the
same API and credentials, so the request is identical and only the model ID
differs. Any other two multimodal models available in the project can be set with
`MODEL_A` and `MODEL_B`.

## Pipeline

```
seed + settings → typed Scene → verifier → renderer → PNG + question ─→ evaluator → strict parser → grade → report
                       │            └─ reference answer (private) ───────────────────────┘
```

## Typed scene and generator

`scene.Scene` is the only source of truth: events, strips (label → event ID),
window, date lanes, per-minute heart-rate samples and page geometry. Randomness is
a PCG stream keyed by a SHA-256 of generator version, seed, family, pair index and
difficulty, so the same settings reproduce the same scenes, task IDs and answers.
PNG bytes are also identical for the same build.

## Renderer

`internal/render` draws 1600×1200 pages with the Go standard image library and the
embedded Go fonts (no system fonts). The layout follows the structure of an
ambulatory report (header, timeline, ECG paper with beat marks and R-R intervals,
dotted heart-rate plot). ECG traces are sums of Gaussian bumps from a per-strip
random seed that is independent of which strip is correct. R-R labels describe the
fabricated trace and play no part in any question.

## Answer verification

`scene.Solve` derives the answer from scene data alone and returns
`ErrAmbiguous` unless exactly one choice qualifies with a visual margin:

| Check | standard | hard |
|---|---|---|
| minimum event spacing | 60 min | 40 min |
| minimum distance of any event from a window edge | 18 min | 12 min |
| trend: qualifying rise | ≥ 22 bpm | ≥ 19 bpm |
| trend: every other event | ≤ 7 bpm | ≤ 9 bpm |

The stated rule is 15 bpm; scenes with any event between the two bounds are
rejected. Date scenes must cross exactly two dates with two clock times, so neither
alone identifies an event. A batch is also rejected unless each pair has the same
question and strip order, different images and different expected choices.

Independent checks in the tests: for the window families the answer is re-derived
from the **pixels** (find the shaded area by colour, find the marker inside it), and
text boxes are checked for clipping and overlap across many seeds. The trend family
has no pixel-level re-derivation; it relies on the solver and visual review.

## Meaningful variation

- Event spacing and count of hours on the axis, so the target's position changes.
- Strip order is a permutation that differs from timeline order, and a target strip
  is never at its event's chronological rank. "Second marker, so strip B" always fails.
- Window position, with the target off-centre.
- Trend: event letters are shuffled over time. Distractors are a rise that happens
  *before* an event, a fall after an event, and flat.
- Date: dates, gaps between dates, which of three rows is empty, both clock times.
- Margins, plot size and tick spacing.
- `hard` difficulty: longer axes, sparser labels, closer events, more noise.

Rewording is never used as variation: the question text is fixed per family.

Known regularities a test-wise solver could use: the two answers in a pair always
differ, and the correct strip is never at the windowed event's chronological rank.
Score pairs on independent requests (as done here) and keep this in mind when
comparing against a chance level.

## Google ADK workflow

SDKs: `google.golang.org/adk/v2` v2.9.0, `google.golang.org/genai` v1.77.0.

For each model, `gemini.NewModel` creates a Vertex AI model using Application
Default Credentials, wrapped in an `llmagent` with no instruction, no tools and no
history. Each case runs in a fresh in-memory session through `runner.Runner`, with
one user message: inline PNG bytes plus the question. ADK normally adds an identity
system instruction to a root agent; a `BeforeModelCallback` removes it. In free mode the request
that reaches the wire contains the image, the question, an empty generation config
and ADK's `adk_agent_name: visual_eval` label. `TestVertexWireFormat` asserts this
against a local fake endpoint. Model default settings (temperature, thinking) are
used. Failed HTTP calls are retried by the SDK (up to 4 attempts).

## Answer modes and run control

| Mode | Wire difference | What it measures |
|---|---|---|
| `free` (default) | empty generation config | format compliance and correctness together |
| `restricted` | `responseMimeType: text/x.enum`, `responseSchema` enum A–D | which letter the model picks when the format is enforced |

Contents (image and question) are byte-identical between modes, which
`TestRestrictedModeChangesOnlyTheOutputConstraint` asserts. The same strict parser
grades both. Reports record the mode, and restricted result files carry
`_restricted` in their names, so the two are never merged by accident. Restricted
mode also removes the chance to write out reasoning in the reply, so a difference
between modes is not only a format effect.

The CLI prints progress. Ctrl+C (or SIGTERM) stops a run and saves finished
requests to files marked `_incomplete`; requests cut off by the stop are listed as
not run, not as provider errors, and pair figures count only complete pairs.
Replies are stored up to 16,000 characters.

## Grading

Accepted: `A`, `A.`, `(A)`, `**A**` (and the same for B–D), ignoring surrounding
whitespace. Everything else, including lowercase letters and sentences, is
**invalid**. Transport errors, quota errors and blocked or empty responses are
**provider errors**. Case accuracy = correct / all finished cases; paired accuracy = pairs
with both correct / all pairs. Invalid and errored cases stay in the denominators
and are counted separately.

## Reference material

The team's bucket export was inspected locally only, to understand layout and the
event-to-strip join (exact episode ID in the strip file name). Nothing from it is in
this project: no files, identifiers, values or traces. The benchmark runs with no
archive and no bucket.

## Tools and models used

Built with Anthropic's Claude as a coding agent. Libraries: Gin, Google ADK for Go,
Google Gen AI Go SDK, golang.org/x/image. Models under test are configurable.

## Limitations

- Synthetic pages are cleaner than real reports; results do not predict performance
  on real documents, and say nothing about clinical ability.
- Trend pages print each event's time under its marker.
- Small default batches give wide uncertainty; use 30 or more pairs per family
  before drawing conclusions.
- No persistence and no built-in authentication.

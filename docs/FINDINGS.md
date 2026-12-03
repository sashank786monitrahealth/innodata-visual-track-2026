# Model findings

**No live model results exist yet.** The build environment had no Vertex AI access.
The mock results in `samples/` test the scorer and say nothing about any model.

Track 2 asks for findings on model strengths and weaknesses, so run this before
submitting:

```bash
export GOOGLE_CLOUD_PROJECT=YOUR_PROJECT_ID VERTEX_LOCATION=global
go run ./cmd/factory eval -mode live -seed 42 -pairs 30 -difficulty standard -out out/live-standard
go run ./cmd/factory eval -mode live -seed 42 -pairs 30 -difficulty hard     -out out/live-hard
```

That is 360 billed requests per command. Then fill in from `summary_live.md`, and
copy those result files next to this one.

| Model | Difficulty | Family | Case accuracy (n) | Paired accuracy (n) | Invalid | Provider errors |
|---|---|---|---|---|---|---|
| | | | | | | |

Questions to answer from the results:

1. Which family has the lowest paired accuracy for each model?
2. How often does a failed pair repeat the same letter (ignoring the change)?
3. For three failures, open the image and the raw reply: was it axis reading, date
   matching, before/after confusion, or answer format?
4. Does `hard` separate the two models?

Report provider errors separately and rerun if there are any.

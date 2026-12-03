# upBeat® Visual Report Benchmark

Innodata AI Hackathon 2026, **Track 2: Visual Task Factory** · Team upBeat AI
(Sashank Bhogu, team leader; Sai Sreekar Sesham; Sakshi Sisodiya)

A seeded factory that draws synthetic ambulatory ECG report pages, asks a question
that can only be answered from the page, computes the reference answer in Go before
any model is called, and runs identical cases against two multimodal models.

It tests report navigation and visual reasoning. It does **not** ask for clinical
interpretation or diagnosis, and all data on the pages is fabricated.

| Family | The model must | What changes between the two images of a pair |
|---|---|---|
| `window_strip` | find the event in the shaded window, read its time off the axis, pick the strip with that timestamp | the window moves to another event |
| `trend_alignment` | align event times with a heart-rate chart and find the one followed by a rise of 15 bpm or more in 20 minutes | the heart-rate shapes of two events swap |
| `date_disambiguation` | pick the strip matching both date and clock time | the window moves to the same time on another date |

A model passes a pair only if it answers both images correctly.

## Quick start (offline, no cloud account)

Needs Go 1.26.10 or newer (an older Go with `GOTOOLCHAIN=auto` downloads it).
The first build downloads Go modules.

```bash
cd innodata-visual-track-2026   # your clone of this repository
go test ./...
go run ./cmd/server          # open http://localhost:8080
```

In the browser: **Generate pair**, then **Run mock evaluation**.

Command line:

```bash
go run ./cmd/factory eval -mode mock -seed 42 -pairs 5 -out out/mock
go run ./cmd/factory generate -seed 7 -pairs 10 -difficulty hard -out out/batch
go run ./cmd/factory eval -mode mock -in out/batch -out out/mock-hard
```

The two mocks are scorer fixtures built from the answer key, **not models**:
`MOCK-oracle` passes every pair; `MOCK-sticky` repeats its first choice after the
image changes, so it scores 50% on cases and 0 pairs. Their output is labelled
MOCK in the UI, file names and exports.

## Quick start with Docker (no Go needed)

```bash
docker build -t upbeat-bench .
docker run --rm -p 8080:8080 upbeat-bench        # open http://localhost:8080

# command line inside the container, writing results to ./out
mkdir -p out
docker run --rm --user "$(id -u):$(id -g)" -v "$PWD/out:/out" \
  --entrypoint /factory upbeat-bench eval -mode mock -seed 42 -pairs 5 -out /out/mock
```

## Batch layout

```
images/<task_id>.png       model-visible
model_inputs.json          model-visible: task_id, image, prompt
private/answer_key.json    expected answers, pairing, full typed scenes
private/settings.json      seed and settings that reproduce the batch
```

Never give `private/` to a model. The built-in evaluators send only the PNG bytes
and the question.

## Live evaluation on Vertex AI

```bash
gcloud auth application-default login
export GOOGLE_CLOUD_PROJECT=YOUR_PROJECT_ID
export VERTEX_LOCATION=global              # model endpoint, separate from Cloud Run region
export MODEL_A=gemini-3.8-flash            # defaults
export MODEL_B=gemini-3.5-flash-lite
go run ./cmd/factory eval -mode live -seed 42 -pairs 10 -out out/live-standard
go run ./cmd/factory eval -mode live -seed 42 -pairs 10 -difficulty hard -out out/live-hard
```

Each command makes 120 model requests (30 pairs × 2 images × 2 models), which are
billed. Start with `-pairs 1` (12 requests). The command exits non-zero if any
request failed at the provider; the report is still written.

### Answer modes

`-answer-mode free` (default) leaves the reply unconstrained.
`-answer-mode restricted` asks Gemini to reply with one of A–D through structured
output. Images, questions and grading do not change.

```bash
go run ./cmd/factory eval -mode live -answer-mode restricted -seed 42 -pairs 1 -out out/restricted-smoke
```

In the browser, use **Live answer format**. The run prints progress; Ctrl+C saves
what has finished to files marked `_incomplete`.

Model IDs and locations change over time. If a call returns 404, check the current
Vertex AI model list and set `MODEL_A`, `MODEL_B` or `VERTEX_LOCATION`.

| Variable | Default | Meaning |
|---|---|---|
| `PORT` | `8080` | server port (set by Cloud Run) |
| `GOOGLE_CLOUD_PROJECT` | unset | required for live mode |
| `VERTEX_LOCATION` | `global` | Vertex AI model location |
| `MODEL_A`, `MODEL_B` | see above | two different model IDs |

## Deploy to Cloud Run

Replace `YOUR_PROJECT_ID` with your Google Cloud project ID, then run from the project folder.

```bash
export PROJECT_ID=YOUR_PROJECT_ID REGION=asia-south1 SERVICE=upbeat-visual-task-factory
export SA=upbeat-bench@${PROJECT_ID}.iam.gserviceaccount.com

gcloud config set project $PROJECT_ID
gcloud services enable run.googleapis.com cloudbuild.googleapis.com \
  artifactregistry.googleapis.com aiplatform.googleapis.com

# Dedicated runtime identity with Vertex AI access only (no bucket access).
gcloud iam service-accounts create upbeat-bench --display-name="upBeat benchmark runtime"
gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:$SA" --role="roles/aiplatform.user"
# Allow your own account to deploy a service that runs as it.
gcloud iam service-accounts add-iam-policy-binding $SA \
  --member="user:$(gcloud config get-value account)" --role="roles/iam.serviceAccountUser"

gcloud run deploy $SERVICE --source . --project $PROJECT_ID --region $REGION \
  --service-account $SA --no-allow-unauthenticated \
  --cpu 1 --memory 1Gi --timeout 300 --concurrency 8 --max-instances 1 \
  --set-env-vars GOOGLE_CLOUD_PROJECT=$PROJECT_ID,VERTEX_LOCATION=global,MODEL_A=gemini-3.8-flash,MODEL_B=gemini-3.5-flash-lite
```

Source deploys use Cloud Build; if it reports a missing permission on the build
service account, follow the role it names in the error.

### Smoke test

In one terminal:

```bash
gcloud run services proxy $SERVICE --project $PROJECT_ID --region $REGION --port 8081
```

In another:

```bash
curl -fsS http://localhost:8081/health
curl -fsS http://localhost:8081/api/config
curl -fsS -X POST http://localhost:8081/api/runs -H 'Content-Type: application/json' \
  -d '{"mode":"mock","seed":42,"pairs":1}' | head -c 600; echo
# Live: 12 billed model requests
curl -fsS -X POST http://localhost:8081/api/runs -H 'Content-Type: application/json' \
  -d '{"mode":"live","seed":42,"pairs":1}' > live-smoke.json
grep -o '"source":"[a-z]*"' live-smoke.json
grep -o '"provider_errors":[0-9]*' live-smoke.json | sort | uniq -c
```

Expect `"source":"live"` and `"provider_errors":0`. Then open
<http://localhost:8081> for the UI.

**Public access.** The service is deployed private on purpose: anyone who can reach
it can trigger billed model calls, and the demo UI shows expected answers. If judges
need a public URL, either deploy a second, mock-only service without
`GOOGLE_CLOUD_PROJECT` using `--allow-unauthenticated`, or open this one briefly and
remove access afterwards. The app has no authentication of its own; it only limits
batch size and allows one live run at a time per instance.

## Storage

Nothing is persisted by the server. Runs are held in memory (last 50) and are lost
on restart or redeploy; download what you want to keep. Images are regenerated from
their seed on demand. Cloud Storage persistence is **not** implemented, and the app
never reads or writes any bucket.

## Optional: Harbor export

Track 2 does not require Harbor (the guidelines apply it to Track 1). For use with
agent harnesses, cases can also be exported as Harbor task directories:

```bash
go run ./cmd/factory harbor -seed 42 -pairs 1 -out out/harbor
harbor run -p out/harbor/<task_id> -a oracle -k 1 -o out/jobs -y   # needs harbor==0.25.* and Docker
```

Each image is a separate task, so Harbor reports per-case reward, not paired
accuracy. The agent under test needs a way to view the PNG.

## More

- [Technical explanation](docs/TECHNICAL.md)
- [Demo script](docs/DEMO_SCRIPT.md)
- [Model findings](docs/FINDINGS.md)
- [Validation evidence](docs/VALIDATION.md) (`make mutation` repeats the mutation checks)
- [Synthetic samples](samples/README.md)

```
cmd/server, cmd/factory   web server and CLI
internal/scene            typed scene, seeded generator, answer verifier
internal/render           PNG renderer
internal/factory          batches, model input vs. answer key
internal/eval             mocks, ADK/Vertex evaluator, grading, reports
internal/web              Gin API and embedded browser demo
internal/harbor           optional Harbor export
scripts                   mutation checks
```

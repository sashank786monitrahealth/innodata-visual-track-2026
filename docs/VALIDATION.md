# Validation evidence

Run on 3 December 2026, Linux amd64, Go 1.26.10, Docker 29.9.3. Raw output is in
`docs/logs/`.

| Check | Result |
|---|---|
| `gofmt -l .` | no files |
| `go vet ./...` | clean |
| `go test ./...` | all packages with tests pass |
| 300 seeds × 3 families × 2 difficulties | one answer per image, pair answers differ, all four letters used |
| Pixel re-derivation (window and date families, 10 seeds × 2 difficulties) | agrees with solver |
| Text clipping and overlap (15 seeds × 3 families × 2 difficulties) | none |
| Container build, run with `PORT=9099`, 1 GiB | health, config, 15-pair mock run pass; live returns 503 without a project |
| Browser (Chromium), mock run and generate | images load, no console errors, no sideways scroll at 390 px |
| Live mode with a project but no credentials | exits with a "default credentials" error |
| Harbor 0.25.0 export, seed 42 (6 tasks) | `nop` reward 0 and `oracle` reward 1 on all 6 |
| Mutation checks (`make mutation`, `docs/logs/mutations.txt`) | 10 of 10 deliberate defects detected |
| Restricted mode request, against a local fake endpoint | same image and question as free mode; adds only the A–D enum constraint |
| Stopped run (unit test) | finished results kept, labelled incomplete, no false provider errors |
| Container CLI as a non-root user with a mounted `out/` | 5-pair mock run writes results |
| Live Vertex AI runs by the team (`docs/results/`), free-form, made with the build before restricted mode | 720 requests, no provider errors; see `FINDINGS.md` |
| Live Vertex AI runs by the team, restricted mode (`docs/results/*_restricted_summary.md`) | 12-request smoke test, then 720 requests; no provider errors, no invalid replies |
| Cloud Run deployment by the team | `/health` ok and `/api/config` shows live configured |

Harbor export and the narrow-screen check were run on the earlier build and not
repeated.

The container was built here from a temporary copy of the Dockerfile that added this
environment's network proxy certificate, with the Go image taken from
`mirror.gcr.io`. The shipped Dockerfile has no proxy settings.

## Manual fixes and operational issues

- First Cloud Run deploy failed with `iam.serviceaccounts.actAs` denied for a
  dedicated runtime service account; the deploying account needs
  `roles/iam.serviceAccountUser` on it.
- In the live runs the command line showed no progress and saved only at the end.
  Progress output and saving on interrupt were added afterwards.
- Saved replies in the live runs were cut at 500 characters; the limit is now
  16,000.
- No generated task or answer key was edited by hand.

## Failures found and fixed during the build

1. The ADK agent was first configured in single-turn mode, which ADK rejects for a
   root agent, so every live request would have failed. Mock tests did not catch it;
   the fake-model and fake-endpoint tests did. Fixed by using the default mode and
   removing ADK's identity instruction in a callback.
2. The first pixel-level test counted the legend swatch as part of the shaded
   window. The test was corrected; the renderer was not at fault.

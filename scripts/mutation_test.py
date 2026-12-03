#!/usr/bin/env python3
"""Mutation checks: break the implementation on purpose; the tests must fail.

Usage (from the project root): python3 scripts/mutation_test.py [PROJECT_DIR]
Each mutation is applied to a temporary copy; the project itself is not changed.
"""
import os
import shutil
import subprocess
import sys
import tempfile

MUTATIONS = [
    ("internal/scene/verify.go", "if len(inside) != 1 {", "if len(inside) < 1 {", "window may hold several events"),
    ("internal/scene/verify.go", "if len(winners) != 1 {", "if len(winners) < 1 {", "several rising events accepted"),
    ("internal/scene/verify.go", "answer = st.Label", "answer = s.Strips[0].Label", "solver picks first strip"),
    ("internal/eval/score.go", "`^(?:([A-D])|", "`(?:([A-D])|", "parser accepts sentences"),
    ("internal/eval/score.go", 'return "", ProviderError', 'return "", Invalid', "provider error counted as invalid"),
    ("internal/eval/report.go", "passed = passed && r.Status == Correct", "passed = passed || r.Status == Correct", "pair passes on one image"),
    ("internal/eval/live.go", "req.Config.SystemInstruction = nil\n", "\n", "ADK identity instruction left in request"),
    ("internal/eval/live.go", "restrict(req.Config)\n", "\n", "restricted mode silently unconstrained"),
    ("internal/eval/eval.go", "return // the run was stopped", "_ = 0 // the run was stopped", "stopped requests counted as provider errors"),
    ("internal/render/render.go", "c.res.Shade = image.Rect(xAt(plot, s.AxisStart, s.AxisEnd, w.Start)", "c.res.Shade = image.Rect(120+xAt(plot, s.AxisStart, s.AxisEnd, w.Start)", "shade drawn in wrong place"),
]


def main():
    src = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else ".")
    detected = 0
    for path, old, new, name in MUTATIONS:
        with tempfile.TemporaryDirectory() as tmp:
            work = os.path.join(tmp, "p")
            shutil.copytree(src, work, ignore=shutil.ignore_patterns(".git", "out", "bin"))
            target = os.path.join(work, path)
            with open(target, encoding="utf-8") as f:
                code = f.read()
            if old not in code:
                print("MISSING   " + name, flush=True)
                continue
            with open(target, "w", encoding="utf-8") as f:
                f.write(code.replace(old, new, 1))
            build = subprocess.run(["go", "vet", "./..."], cwd=work, capture_output=True, text=True)
            test = subprocess.run(["go", "test", "./..."], cwd=work, capture_output=True, text=True)
            if "build failed" in test.stdout:
                print("BUILDFAIL " + name, flush=True)
                print(build.stderr, file=sys.stderr)
            elif test.returncode:
                detected += 1
                print("DETECTED  " + name, flush=True)
            else:
                print("SURVIVED  " + name, flush=True)
    print(f"{detected} of {len(MUTATIONS)} deliberate defects detected")
    return 0 if detected == len(MUTATIONS) else 1


if __name__ == "__main__":
    sys.exit(main())

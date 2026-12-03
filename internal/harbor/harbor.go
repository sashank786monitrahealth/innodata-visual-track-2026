// Package harbor exports cases as Harbor task directories so that a
// vision-capable agent can be run against them. Track 2 does not require this.
package harbor

import (
	"fmt"
	"os"
	"path/filepath"

	"upbeat-visual-task-factory/internal/factory"
)

const dockerfile = `FROM debian:bookworm-slim
WORKDIR /app
COPY report.png /app/report.png
`

// testScript applies the same strict answer grammar as the Go grader.
const testScript = `#!/bin/bash
mkdir -p /logs/verifier
reward=0
if [ -f /app/answer.txt ]; then
  got="$(tr -d '\r' < /app/answer.txt | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//')"
  want="$(cat /tests/expected.txt)"
  case "$got" in
    "$want"|"$want."|"($want)"|"($want)."|"**$want**"|"**$want**.") reward=1 ;;
  esac
fi
echo "$reward" > /logs/verifier/reward.txt
`

// Export writes one task directory per case. Only instruction.md and the
// environment are visible to the agent under test.
func Export(b *factory.Batch, dir string) error {
	for _, c := range b.Cases {
		root := filepath.Join(dir, c.TaskID)
		files := map[string]string{
			"task.toml": `version = "1.0"

[metadata]
category = "visual-reasoning"
synthetic = true

[verifier]
timeout_sec = 60.0

[agent]
timeout_sec = 300.0

[environment]
build_timeout_sec = 600.0
`,
			"instruction.md": fmt.Sprintf("Look at the image `/app/report.png`.\n\n%s\n\nWrite only the letter to `/app/answer.txt`.\n", c.Question),

			"environment/Dockerfile": dockerfile,
			"environment/report.png": string(c.PNG),
			"solution/solve.sh":      fmt.Sprintf("#!/bin/bash\necho %s > /app/answer.txt\n", c.Expected),
			"tests/expected.txt":     c.Expected + "\n",
			"tests/test.sh":          testScript,
		}
		for name, content := range files {
			p := filepath.Join(root, name)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return err
			}
			mode := os.FileMode(0o644)
			if filepath.Ext(name) == ".sh" {
				mode = 0o755
			}
			if err := os.WriteFile(p, []byte(content), mode); err != nil {
				return err
			}
		}
	}
	return nil
}

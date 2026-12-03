package eval

import (
	"fmt"

	"google.golang.org/genai"

	"upbeat-visual-task-factory/internal/scene"
)

// AnswerMode controls how a live model is allowed to reply. The image, the
// question and the grader are identical in both modes.
type AnswerMode string

const (
	// ModeFree leaves the reply unconstrained; format compliance is graded.
	ModeFree AnswerMode = "free"
	// ModeRestricted asks the API to constrain the reply to one of A-D.
	ModeRestricted AnswerMode = "restricted"
)

func (m AnswerMode) orFree() AnswerMode {
	if m == "" {
		return ModeFree
	}
	return m
}

// ParseAnswerMode validates a mode name; empty means free.
func ParseAnswerMode(s string) (AnswerMode, error) {
	switch m := AnswerMode(s).orFree(); m {
	case ModeFree, ModeRestricted:
		return m, nil
	}
	return "", fmt.Errorf(`answer mode must be "free" or "restricted", got %q`, s)
}

// restrict applies Gemini's enum structured output to a request.
func restrict(c *genai.GenerateContentConfig) {
	c.ResponseMIMEType = "text/x.enum"
	c.ResponseSchema = &genai.Schema{Type: genai.TypeString, Enum: append([]string(nil), scene.Letters...)}
}

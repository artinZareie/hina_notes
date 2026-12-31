package prompts

import (
	"bytes"
	"embed"
	"strings"
	"text/template"
)

//go:embed system_prompt.txt regenerate_angle.txt continue_generation.txt
var promptFS embed.FS

var (
	systemPromptTmpl    *template.Template
	regenerateAngleText string
	continueGenText     string
)

func init() {
	rawSystem, err := promptFS.ReadFile("system_prompt.txt")
	if err != nil {
		panic(err)
	}
	systemPromptTmpl = template.Must(template.New("system_prompt").Parse(string(rawSystem)))

	rawRegen, err := promptFS.ReadFile("regenerate_angle.txt")
	if err != nil {
		panic(err)
	}
	regenerateAngleText = strings.TrimSpace(string(rawRegen))

	rawContinue, err := promptFS.ReadFile("continue_generation.txt")
	if err != nil {
		panic(err)
	}
	continueGenText = strings.TrimSpace(string(rawContinue))
}

type SystemPromptData struct {
	PersonaName           string
	PersonaSystemPrompt   string
	Topic                 string
	ExplanationStyle      string
	HasProfile            bool
	Role                  string
	LearningLevel         string
	Goals                 string
	Interests             string
	Background            string
	DifferentAngle        bool
	RegenerateInstruction string
}

func BuildSystemPrompt(data SystemPromptData) (string, error) {
	if data.DifferentAngle {
		data.RegenerateInstruction = regenerateAngleText
	}
	var buf bytes.Buffer
	if err := systemPromptTmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return strings.TrimSpace(buf.String()), nil
}

func ContinueInstruction() string {
	return continueGenText
}

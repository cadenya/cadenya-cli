package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	cadenya "go.cadenya.com/cadenya-go"
)

const testBundleKey = "test-bundle"

// writeBundle writes files, keyed by path under the bundle directory, and
// returns that directory.
func writeBundle(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// agentFiles is a bundle with one agent, one variation and one skill.
func agentFiles() map[string]string {
	return map[string]string{
		"agents/support.yaml": "spec:\n  description: Answers support questions\n",
		"agents/support/default.yaml": `spec:
  modelConfig:
    modelId: getting-started-key.openai-gpt-4-1
  skillAssignments:
    - skillId: external_id:refund-policy
      execution: SKILL_EXECUTION_SUB_AGENT
`,
		"agents/support/skills/refund-policy.yaml": `metadata:
  name: Refund policy
spec:
  description: Use when a customer asks for a refund.
  content: |
    Refunds are available for 30 days.
`,
	}
}

func loadError(t *testing.T, files map[string]string) string {
	t.Helper()
	_, err := Load(writeBundle(t, files), testBundleKey)
	if err == nil {
		t.Fatal("expected Load to fail")
	}
	return err.Error()
}

func TestLoadReadsAgentSkills(t *testing.T) {
	b, err := Load(writeBundle(t, agentFiles()), testBundleKey)
	if err != nil {
		t.Fatal(err)
	}
	r := b.Resources[Key{Kind: Skill, Parent: "support", ExternalID: "refund-policy"}]
	if r == nil {
		t.Fatalf("skill not loaded; have %v", b.Resources)
	}
	spec := r.Spec.(*SkillSpec)
	if spec.Key != "refund-policy" {
		t.Errorf("key = %q, want the external ID", spec.Key)
	}
	if spec.Content == nil || !strings.Contains(*spec.Content, "30 days") {
		t.Errorf("content = %v", spec.Content)
	}
	want := "content,metadata.externalId,metadata.labels,metadata.name,spec.description,spec.key"
	if r.Mask != want {
		t.Errorf("mask = %q, want %q", r.Mask, want)
	}
}

func TestLoadSkillWithoutContentKeepsBodyOutOfMask(t *testing.T) {
	files := agentFiles()
	files["agents/support/skills/refund-policy.yaml"] = "spec:\n  key: refunds\n  description: Use for refunds.\n"
	b, err := Load(writeBundle(t, files), testBundleKey)
	if err != nil {
		t.Fatal(err)
	}
	r := b.Resources[Key{Kind: Skill, Parent: "support", ExternalID: "refund-policy"}]
	if hasMaskField(r.Mask, "content") {
		t.Errorf("mask %q must not send content", r.Mask)
	}
	if r.Spec.(*SkillSpec).Key != "refunds" {
		t.Errorf("key = %q", r.Spec.(*SkillSpec).Key)
	}
}

func hasMaskField(mask, field string) bool {
	return strings.Contains(","+mask+",", ","+field+",")
}

func TestLoadRejectsInvalidSkills(t *testing.T) {
	cases := map[string]struct{ spec, want string }{
		"key":         {"spec:\n  key: Refund_Policy\n  description: d\n", "spec.key"},
		"description": {"spec:\n  content: body\n", "spec.description"},
		"blank body":  {"spec:\n  description: d\n  content: \"  \"\n", "spec.content"},
		"large body":  {"spec:\n  description: d\n  content: " + strings.Repeat("a", maxSkillContentBytes+1) + "\n", "at most"},
		"unknown":     {"spec:\n  description: d\n  allowedTools: []\n", "unknown field"},
	}
	for name, tc := range cases {
		files := agentFiles()
		files["agents/support/skills/refund-policy.yaml"] = tc.spec
		if got := loadError(t, files); !strings.Contains(got, tc.want) {
			t.Errorf("%s: error %q does not mention %q", name, got, tc.want)
		}
	}
}

func TestLoadResolvesSkillReferencesWithinTheVariationsAgent(t *testing.T) {
	files := agentFiles()
	files["agents/billing.yaml"] = "spec:\n  description: Billing\n"
	files["agents/billing/default.yaml"] = `spec:
  modelConfig:
    modelId: getting-started-key.openai-gpt-4-1
  skillAssignments:
    - skillId: external_id:refund-policy
`
	got := loadError(t, files)
	if !strings.Contains(got, "missing local agentSkill") || !strings.Contains(got, "billing") {
		t.Errorf("error %q should say billing has no such skill", got)
	}
}

func TestLoadRejectsARepeatedSkillKeyOnOneVariation(t *testing.T) {
	files := agentFiles()
	files["agents/support/skills/refund-policy-canary.yaml"] = "spec:\n  key: refund-policy\n  description: Canary.\n  content: body\n"
	files["agents/support/default.yaml"] = `spec:
  modelConfig:
    modelId: getting-started-key.openai-gpt-4-1
  skillAssignments:
    - skillId: external_id:refund-policy
    - skillId: external_id:refund-policy-canary
`
	if got := loadError(t, files); !strings.Contains(got, "more than once") {
		t.Errorf("error %q should name the repeated key", got)
	}
}

func TestLoadRejectsSkillExecutionAndCount(t *testing.T) {
	files := agentFiles()
	files["agents/support/default.yaml"] = `spec:
  modelConfig:
    modelId: getting-started-key.openai-gpt-4-1
  skillAssignments:
    - skillId: external_id:refund-policy
      execution: BACKGROUND
`
	if got := loadError(t, files); !strings.Contains(got, "execution must be") {
		t.Errorf("error %q should list the execution modes", got)
	}
	var many strings.Builder
	many.WriteString("spec:\n  modelConfig:\n    modelId: getting-started-key.openai-gpt-4-1\n  skillAssignments:\n")
	for i := 0; i <= maxSkillAssignments; i++ {
		many.WriteString("    - skillId: agentskill_01\n")
	}
	files["agents/support/default.yaml"] = many.String()
	if got := loadError(t, files); !strings.Contains(got, "at most 32") {
		t.Errorf("error %q should give the limit", got)
	}
}

func TestLoadMemoryLayerBelongsToAnAgent(t *testing.T) {
	files := agentFiles()
	files["memoryLayers/playbooks.yaml"] = "spec:\n  agentId: external_id:support\n  description: Playbooks\n"
	b, err := Load(writeBundle(t, files), testBundleKey)
	if err != nil {
		t.Fatal(err)
	}
	r := b.Resources[Key{Kind: MemoryLayer, ExternalID: "playbooks"}]
	if got := r.Spec.(*cadenya.MemoryLayerSpecParam).AgentID; got != "external_id:support" {
		t.Errorf("agentId = %q", got)
	}

	files["memoryLayers/playbooks.yaml"] = "spec:\n  description: Playbooks\n"
	if got := loadError(t, files); !strings.Contains(got, "spec.agentId is required") {
		t.Errorf("error %q should require an agent", got)
	}
	files["memoryLayers/playbooks.yaml"] = "spec:\n  agentId: external_id:nobody\n"
	if got := loadError(t, files); !strings.Contains(got, "missing local agent") {
		t.Errorf("error %q should name the missing agent", got)
	}
	files["memoryLayers/playbooks.yaml"] = "spec:\n  agentId: external_id:support\n  type: MEMORY_LAYER_TYPE_SKILLS\n"
	if got := loadError(t, files); !strings.Contains(got, "unknown field") {
		t.Errorf("error %q should reject the removed type field", got)
	}
}

func TestLoadRejectsRemovedMemoryLayerAssignments(t *testing.T) {
	files := agentFiles()
	files["agents/support/default.yaml"] = `spec:
  modelConfig:
    modelId: getting-started-key.openai-gpt-4-1
  memoryLayerAssignments: []
`
	if got := loadError(t, files); !strings.Contains(got, "unknown field") {
		t.Errorf("error %q should reject memoryLayerAssignments", got)
	}
}

func TestOrderCreatesAgentsBeforeWhatBelongsToThem(t *testing.T) {
	at := map[Kind]int{}
	for i, k := range Order {
		at[k] = i
	}
	for _, k := range []Kind{Skill, MemoryLayer, Variation} {
		if at[k] < at[Agent] {
			t.Errorf("%s is ordered before agent", k)
		}
	}
	if at[Variation] < at[Skill] {
		t.Error("variations assign skills, so skills come first")
	}
}

func TestLoadRejectsTwoLayersInOneScope(t *testing.T) {
	files := agentFiles()
	files["memoryLayers/playbooks.yaml"] = "spec:\n  agentId: external_id:support\n"
	files["memoryLayers/facts.yaml"] = "spec:\n  agentId: external_id:support\n"
	if got := loadError(t, files); !strings.Contains(got, "one memory layer per episodicKey") {
		t.Errorf("error %q should explain the scope rule", got)
	}
	files["memoryLayers/facts.yaml"] = "spec:\n  agentId: external_id:support\n  episodicKey: facts\n"
	if _, err := Load(writeBundle(t, files), testBundleKey); err != nil {
		t.Errorf("layers with different episodic keys should load: %v", err)
	}
}

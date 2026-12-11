package config

import (
	"fmt"
	"strings"

	cadenya "go.cadenya.com/cadenya-go"
)

// AssignmentTarget points to a mutable target ID within an SDK union.
type AssignmentTarget struct {
	Kind Kind
	ID   *string
}

// Key parses the target as an external_id: reference. agent is the external
// ID of the agent the referring resource belongs to: a skill is identified
// within its agent, so a variation can only reference its own agent's skills.
// It reports false for a canonical ID, which needs no resolving.
func (t AssignmentTarget) Key(agent string) (Key, bool, error) {
	key, local, err := ReferenceKey(t.Kind, *t.ID)
	if local && t.Kind == Skill {
		key.Parent = agent
	}
	return key, local, err
}

// AssignmentTargets returns pointers to the IDs a variation's assignments and
// skill assignments target, so callers can check or rewrite them in place.
// Agent pool assignments aren't included: bundles don't manage pools.
func AssignmentTargets(spec *cadenya.AgentVariationSpec) []AssignmentTarget {
	var result []AssignmentTarget
	for i := range spec.Assignments {
		if target, ok := assignmentTarget(&spec.Assignments[i]); ok {
			result = append(result, target)
		}
	}
	for i := range spec.SkillAssignments {
		result = append(result, AssignmentTarget{Skill, &spec.SkillAssignments[i].SkillID})
	}
	return result
}

// MemoryLayerTargets exposes the agent a memory layer belongs to.
func MemoryLayerTargets(spec *cadenya.MemoryLayerSpecParam) []AssignmentTarget {
	return []AssignmentTarget{{Agent, &spec.AgentID}}
}

func assignmentTarget(a *cadenya.VariationAssignment) (AssignmentTarget, bool) {
	switch {
	case a.ToolSetID != nil:
		return AssignmentTarget{ToolSet, &a.ToolSetID.ToolSetID}, true
	case a.ToolID != nil:
		return AssignmentTarget{Tool, &a.ToolID.ToolID}, true
	case a.SubAgentID != nil:
		return AssignmentTarget{Agent, &a.SubAgentID.SubAgentID}, true
	}
	return AssignmentTarget{}, false
}

// AssignmentID returns the ID a single assignment targets.
func AssignmentID(a cadenya.VariationAssignment) (string, bool) {
	target, ok := assignmentTarget(&a)
	if !ok {
		return "", false
	}
	return *target.ID, true
}

// WidgetTargets exposes a widget's agent and pinned variation references.
func WidgetTargets(spec *cadenya.WidgetSpec) []AssignmentTarget {
	result := []AssignmentTarget{{Agent, &spec.AgentID}}
	if spec.VariationID != nil {
		result = append(result, AssignmentTarget{Variation, spec.VariationID})
	}
	return result
}

// ReferenceKey parses an external_id: reference to a resource of kind. It
// reports false for a canonical ID, which needs no resolving.
func ReferenceKey(kind Kind, value string) (Key, bool, error) {
	if !strings.HasPrefix(value, "external_id:") {
		return Key{}, false, nil
	}
	id := strings.TrimPrefix(value, "external_id:")
	key := Key{Kind: kind, ExternalID: id}
	if kind == Skill && strings.Contains(id, "/") {
		return Key{}, false, fmt.Errorf("skill references must use external_id:<skill-external-id>; a variation offers its own agent's skills")
	}
	if kind == Tool || kind == Variation {
		parts := strings.Split(id, "/")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			if kind == Variation {
				return Key{}, false, fmt.Errorf("variation references must use external_id:<agent-external-id>/<variation-external-id>")
			}
			return Key{}, false, fmt.Errorf("tool references must use external_id:<tool-set-external-id>/<tool-external-id>")
		}
		key.Parent, key.ExternalID = parts[0], parts[1]
	}
	return key, true, nil
}

// ValidateReferences checks that every external_id: reference in the bundle
// points at a resource in the bundle.
func (b *Bundle) ValidateReferences() error {
	// Cadenya keeps one layer per agent and episodic key (a bundle cannot
	// narrow a layer to a tenant or subject), so two would collide on create.
	scopes := map[[2]string]string{}
	for _, r := range b.Sorted(MemoryLayer) {
		spec := r.Spec.(*cadenya.MemoryLayerSpecParam)
		for _, ref := range MemoryLayerTargets(spec) {
			key, local, err := ref.Key("")
			if err != nil {
				return fmt.Errorf("%s: %w", r.File, err)
			}
			if local && b.Resources[key] == nil {
				return fmt.Errorf("%s: spec.agentId references missing local %s", r.File, key)
			}
		}
		scope := [2]string{strings.TrimSpace(spec.AgentID), spec.EpisodicKey}
		if other := scopes[scope]; other != "" {
			return fmt.Errorf("%s: an agent has one memory layer per episodicKey, and %s already uses this one; merge their entries or set a different spec.episodicKey", r.File, other)
		}
		scopes[scope] = r.File
	}
	for _, r := range b.Sorted(Variation) {
		// The model loads a skill by its key, so a variation offers each key once.
		skillKeys := map[string]bool{}
		for _, ref := range AssignmentTargets(r.Spec.(*cadenya.AgentVariationSpec)) {
			if strings.TrimSpace(*ref.ID) == "" {
				return fmt.Errorf("%s: assignment target must not be blank", r.File)
			}
			key, local, err := ref.Key(r.Parent)
			if err != nil {
				return fmt.Errorf("%s: %w", r.File, err)
			}
			if !local {
				continue
			}
			target := b.Resources[key]
			if target == nil {
				return fmt.Errorf("%s: assignment references missing local %s", r.File, key)
			}
			if skill, ok := target.Spec.(*SkillSpec); ok {
				if skillKeys[skill.Key] {
					return fmt.Errorf("%s: spec.skillAssignments offers the skill key %q more than once", r.File, skill.Key)
				}
				skillKeys[skill.Key] = true
			}
		}
	}
	for _, r := range b.Sorted(Widget) {
		spec := r.Spec.(*cadenya.WidgetSpec)
		agent, agentLocal, err := ReferenceKey(Agent, spec.AgentID)
		if err != nil {
			return fmt.Errorf("%s: %w", r.File, err)
		}
		if agentLocal && b.Resources[agent] == nil {
			return fmt.Errorf("%s: spec.agentId references missing local %s", r.File, agent)
		}
		if spec.VariationID == nil {
			continue
		}
		variation, local, err := ReferenceKey(Variation, *spec.VariationID)
		if err != nil {
			return fmt.Errorf("%s: spec.variationId: %w", r.File, err)
		}
		if !local {
			continue
		}
		if b.Resources[variation] == nil {
			return fmt.Errorf("%s: spec.variationId references missing local %s", r.File, variation)
		}
		// The API requires the pinned variation to belong to the widget's agent.
		if !agentLocal || variation.Parent != agent.ExternalID {
			return fmt.Errorf("%s: spec.variationId must be a variation of spec.agentId", r.File)
		}
	}
	return nil
}

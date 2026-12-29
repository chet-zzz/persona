package assistant

import (
	"slices"

	"github.com/nwverse/persona/server/internal/assistant/settings/prvalidation"
	"github.com/nwverse/persona/server/internal/assistant/task/taskapp"
	"github.com/nwverse/persona/server/internal/assistantwire"
	"github.com/nwverse/persona/server/internal/wireids"
)

func cleanCriterionArtifacts(t Todo, callerMachine string, input []assistantwire.CriterionArtifact) ([]assistantwire.CriterionArtifact, error) {
	return cleanCriterionArtifactsForSession(t, callerMachine, "", input, prvalidation.Settings{})
}

func cleanCriterionArtifactsForSession(t Todo, callerMachine, callerSession string, input []assistantwire.CriterionArtifact, prVal prvalidation.Settings) ([]assistantwire.CriterionArtifact, error) {
	baseDir := taskapp.ResolveAgentArtifactBase(callerMachine, callerSession, len(t.Agents), func(i int) (string, string, string, bool) {
		a := t.Agents[i]
		return a.MachineID, a.SessionID, a.Cwd, a.DismissedAt == nil && a.ReleasedAt == nil
	})
	var facts []prvalidation.ObservedPR
	for _, f := range t.OtherPRs {
		facts = append(facts, prvalidation.ObservedPR{URL: f.URL, HeadOID: f.HeadOID})
	}
	if t.PRStatus != nil {
		facts = append(facts, prvalidation.ObservedPR{URL: t.PRStatus.URL, HeadOID: t.PRStatus.HeadOID})
	}
	return taskapp.CleanCriterionArtifactsWithBase(input, wireids.MachineID(callerMachine), baseDir, func(a *assistantwire.CriterionArtifact) error {
		m := ciPRURL.FindStringIndex(a.URL)
		return prVal.ValidateCriterionPRWithFacts(a, m != nil && m[0] == 0, triageNormalizePRURL, facts)
	}, func(machine wireids.MachineID) bool {
		return slices.ContainsFunc(t.Agents, func(agent TodoAgent) bool { return agent.MachineID == string(machine) && agent.DismissedAt == nil })
	})
}

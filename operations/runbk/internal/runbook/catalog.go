package runbook

import "sort"

type Definition struct {
	Name     string
	Purpose  string
	Sections []string
	Body     string
}

var definitions = map[string]Definition{
	"deployment": {"deployment", "Verify a staged service deployment and stop safely on failed signals.", []string{"Context", "Preconditions", "Change plan", "Verification", "Abort criteria", "Rollback", "Evidence"}, deployment},
	"incident":   {"incident", "Coordinate incident roles, mitigation, communication, and handoff.", []string{"Current state", "Roles", "Impact", "Mitigation", "Communication", "Handoff", "Closure"}, incident},
	"migration":  {"migration", "Apply and verify a data migration with explicit pause and rollback decisions.", []string{"Context", "Preconditions", "Backup", "Execution", "Verification", "Abort criteria", "Recovery"}, migration},
	"restore":    {"restore", "Restore a backup and prove data integrity without risking the source.", []string{"Context", "Authorization", "Recovery point", "Restore", "Integrity checks", "Service return", "Evidence"}, restore},
	"rollback":   {"rollback", "Reverse a harmful release while preserving diagnosis evidence.", []string{"Trigger", "Authority", "Preserve evidence", "Rollback", "Verification", "Escalation", "Follow-up"}, rollback},
	"cost":       {"cost", "Review material cost changes and assign concrete corrective actions.", []string{"Scope", "Inputs", "Review", "Anomalies", "Actions", "Approvals", "Evidence"}, cost},
	"teardown":   {"teardown", "Remove an environment without losing required data or shared resources.", []string{"Scope", "Authorization", "Inventory", "Preservation", "Destruction", "Verification", "Evidence"}, teardown},
}

func Names() []string {
	names := make([]string, 0, len(definitions))
	for name := range definitions {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func Lookup(name string) (Definition, bool) { d, ok := definitions[name]; return d, ok }

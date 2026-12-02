package target

import (
	"strings"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/environments"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// environmentRequired rejects an operation when aliases are registered and the
// caller did not select one. It never picks the first, prod or a remembered
// alias, and the common engine turns the category into exit code 2.
func (r *Resolver) environmentRequired(names []string) error {
	cat := i18n.OrKorean(r.catalog)
	joined := strings.Join(names, ", ")
	return core.Fail(core.Diagnostic{
		Category: core.CategoryEnvironmentRequired,
		Severity: core.SeverityError,
		Message:  i18n.Msg(msgEnvironmentRequired, joined).String(cat),
		Detail:   joined,
		NextActions: []string{
			i18n.Msg(msgEnvironmentRequiredActionOne).String(cat),
			i18n.Msg(msgEnvironmentRequiredActionTwo).String(cat),
			i18n.Msg(msgEnvironmentRequiredActionThree).String(cat),
		},
	})
}

func (r *Resolver) environmentInputConflict() error {
	cat := i18n.OrKorean(r.catalog)
	return core.Fail(core.Diagnostic{
		Category: core.CategoryEnvironmentConflict,
		Severity: core.SeverityError,
		Message:  i18n.Msg(msgEnvironmentInputConflict).String(cat),
		NextActions: []string{
			i18n.Msg(msgEnvironmentInputConflictActionOne).String(cat),
			i18n.Msg(msgEnvironmentInputConflictActionTwo).String(cat),
		},
	})
}

func (r *Resolver) environmentUnknownWithoutAliases(name string) error {
	cat := i18n.OrKorean(r.catalog)
	return core.Fail(core.Diagnostic{
		Category: core.CategoryEnvironmentUnknown,
		Severity: core.SeverityError,
		Message:  i18n.Msg(msgEnvironmentUnknownNone, name).String(cat),
		Detail:   name,
		NextActions: []string{
			i18n.Msg(msgEnvironmentUnknownNoneActionOne).String(cat),
			i18n.Msg(msgEnvironmentUnknownNoneActionTwo).String(cat),
		},
	})
}

// environmentLimitsDiagnostic is always shown for a selected alias so the user
// never reads "environment" as complete isolation of host resources.
func (r *Resolver) environmentLimitsDiagnostic() core.Diagnostic {
	cat := i18n.OrKorean(r.catalog)
	return core.Diagnostic{
		Category:    core.CategoryEnvironmentLimits,
		Severity:    core.SeverityInfo,
		Message:     i18n.Msg(msgEnvironmentLimits).String(cat),
		NextActions: []string{i18n.Msg(msgEnvironmentLimitsAction).String(cat)},
	}
}

// environmentWarnings detects visible explicit-project-name sharing and static
// host-resource overlaps across the aliases of this folder. It never changes
// the target and never claims complete isolation.
func (r *Resolver) environmentWarnings(catalog environments.Catalog, selected core.Environment, tgt core.Target, explicitProjectName string) []core.Diagnostic {
	cat := i18n.OrKorean(r.catalog)
	var warnings []core.Diagnostic
	selectedDecls, selectedErr := environments.ReadDeclarations(tgt.Files)

	projectName := explicitProjectName
	if projectName == "" && selectedErr == nil {
		projectName = selectedDecls.ProjectName
	}
	if projectName != "" && len(catalog.Environments) > 1 {
		shared := []string{selected.Name}
		for _, other := range catalog.Environments {
			if other.Name == selected.Name {
				continue
			}
			if explicitProjectName != "" {
				shared = append(shared, other.Name)
				continue
			}
			otherFiles := r.filesForAlias(other, tgt.ProjectDir)
			decls, err := environments.ReadDeclarations(otherFiles)
			if err != nil || decls.ProjectName == "" || decls.ProjectName != projectName {
				continue
			}
			shared = append(shared, other.Name)
		}
		if len(shared) > 1 {
			warnings = append(warnings, core.Diagnostic{
				Category: core.CategoryProjectNameShared,
				Severity: core.SeverityWarning,
				Message:  i18n.Msg(msgProjectNameShared, quoteNames(shared), projectName).String(cat),
				Detail:   projectName + ": " + strings.Join(shared, ", "),
				NextActions: []string{
					i18n.Msg(msgProjectNameSharedActionOne).String(cat),
					i18n.Msg(msgProjectNameSharedActionTwo).String(cat),
				},
			})
		}
	}

	if selectedErr != nil {
		return warnings
	}
	for _, other := range catalog.Environments {
		if other.Name == selected.Name {
			continue
		}
		otherFiles := r.filesForAlias(other, tgt.ProjectDir)
		otherDecls, err := environments.ReadDeclarations(otherFiles)
		if err != nil {
			continue
		}
		conflicts := environments.Compare(selectedDecls, otherDecls)
		if len(conflicts) == 0 {
			continue
		}
		var lines []string
		for _, c := range conflicts {
			line := c.Kind + " " + c.Resource
			if c.Service != "" || c.Other != "" {
				line += ": " + c.Service + " ↔ " + c.Other
			}
			lines = append(lines, line)
		}
		warnings = append(warnings, core.Diagnostic{
			Category: core.CategoryEnvironmentOverlap,
			Severity: core.SeverityWarning,
			Message:  i18n.Msg(msgEnvironmentOverlap, selected.Name, other.Name).String(cat),
			Detail:   strings.Join(lines, "\n"),
			NextActions: []string{
				i18n.Msg(msgEnvironmentOverlapActionOne).String(cat),
				i18n.Msg(msgEnvironmentOverlapActionTwo).String(cat),
			},
		})
	}
	return warnings
}

func quoteNames(names []string) string {
	quoted := make([]string, 0, len(names))
	for _, name := range names {
		quoted = append(quoted, "'"+name+"'")
	}
	return strings.Join(quoted, ", ")
}

// filesForAlias returns the alias Compose files, falling back to the same
// standard discovery the alias itself would use. It only feeds warnings; the
// real selection path validates files before this point.
func (r *Resolver) filesForAlias(env core.Environment, projectDir string) []string {
	if len(env.Files) > 0 {
		return env.Files
	}
	files, _, err := r.discoverIn(projectDir, false)
	if err != nil {
		return nil
	}
	return files
}

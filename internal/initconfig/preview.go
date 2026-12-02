package initconfig

import (
	"fmt"
	"path/filepath"
	"strings"
)

func previewText(p *prepared) string {
	var b strings.Builder
	b.WriteString(text(msgPreviewTitle))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "%s: %s\n", text(msgPreviewMode), p.input.modeLabel())
	fmt.Fprintf(&b, "%s: %s\n", text(msgPreviewService), p.input.Service)
	if p.input.Mode == ModeDockerfile {
		fmt.Fprintf(&b, "%s", text(msgBuildContext, p.input.Context, p.input.Dockerfile))
	} else {
		fmt.Fprintf(&b, "%s", text(msgPreviewImage, p.input.Image))
	}
	pathLine := p.dest.Path
	if p.overwrite {
		pathLine += text(msgPreviewOverwrite)
	}
	fmt.Fprintf(&b, "%s: %s\n", text(msgPreviewPath), pathLine)
	fmt.Fprintf(&b, "%s: %s\n", text(msgPreviewName), p.validation.ProjectName)
	if p.dest.Outside {
		fmt.Fprintf(&b, "%s", text(msgPreviewWarning, text(msgNoticeOutside)))
	}
	b.WriteString("\n")
	b.WriteString(text(msgPreviewContent))
	b.WriteString(":\n")
	b.WriteString(p.spec.Content)
	if !strings.HasSuffix(p.spec.Content, "\n") {
		b.WriteString("\n")
	}
	b.WriteString(text(msgPreviewEnd))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "%s", text(msgPreviewValidation, text(msgPreviewCheck), p.validation.Command, strings.Join(p.validation.Services, ", ")))
	fmt.Fprintf(&b, "%s: %s\n", text(msgPreviewCreates), p.dest.Path)
	resourceLines := resourceTexts(p.resources)
	if len(resourceLines) > 0 {
		b.WriteString(text(msgPreviewResources))
		b.WriteString(":\n")
		for _, line := range resourceLines {
			fmt.Fprintf(&b, "- %s\n", line)
		}
	}
	if p.overwrite {
		fmt.Fprintf(&b, "%s", text(msgPreviewApprovalLine, text(msgPreviewApproval), text(msgApprovalOverwrite)))
	}
	if len(p.notices) > 0 {
		b.WriteString("\n")
		b.WriteString(text(msgPreviewRef))
		b.WriteString(":\n")
		for _, notice := range p.notices {
			fmt.Fprintf(&b, "- %s\n", notice)
		}
	}
	fmt.Fprintf(&b, "\n%s: %s\n", text(msgPreviewNext), p.nextCommand)
	if p.nextCommand == text(msgNextCommand) {
		b.WriteString(text(msgPreviewInDir))
		b.WriteString("\n")
	}
	b.WriteString(text(msgNoRun))
	b.WriteString("\n")
	return b.String()
}

func resourceTexts(resources []Resource) []string {
	out := make([]string, 0, len(resources))
	for _, resource := range resources {
		if resource.Kind == "file" {
			continue
		}
		out = append(out, fmt.Sprintf("%s %s — %s", resourceLabel(resource.Kind), resource.Name, resource.Detail))
	}
	return out
}

func resourceLabel(kind string) string {
	switch kind {
	case "named_volume":
		return text(msgResourceNamedVolume)
	case "anonymous_volume":
		return text(msgResourceAnonymousVolume)
	case "bind":
		return text(msgResourceHostPath)
	case "network":
		return text(msgResourceNetwork)
	case "file":
		return text(msgResourceFile)
	default:
		return kind
	}
}

// nextCommandFor names the command that uses the saved file. A standard file
// in the project root is discovered by the next `dcraft up`; any other path
// must be selected explicitly from its own directory, because Compose resolves
// relative paths and the default project name from the first file's directory.
func nextCommandFor(dest Destination, projectDir, projectName string) string {
	base := filepath.Base(dest.Path)
	command := ""
	if filepath.Clean(dest.Dir) == filepath.Clean(projectDir) {
		for _, name := range standardComposeFiles {
			if base == name {
				command = text(msgNextCommand)
				break
			}
		}
	}
	if command == "" {
		command = fmt.Sprintf("cd %s && dcraft up -f %s", shellQuote(dest.Dir), shellQuote(base))
	}
	if name := strings.TrimSpace(projectName); name != "" {
		command += " -p " + shellQuote(name)
	}
	return command
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

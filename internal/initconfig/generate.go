package initconfig

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Spec is the generated, validated-ready Compose file and the effects shown to
// the user. It contains no resolved secret values and no inferred runtime
// settings.
type Spec struct {
	Input        Input
	Destination  Destination
	Content      string
	NamedVolumes []string
	Binds        []Bind
	Resources    []Resource
	Notices      []string
}

// Bind is one host bind mount the generated file references. dcraft never
// creates these host paths.
type Bind struct {
	HostPath string
	Target   string
	Home     bool
}

// Resource is one file or Compose resource the operation touches or the later
// `dcraft up` may create.
type Resource struct {
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Detail string `json:"detail,omitempty"`
}

type composeDocument struct {
	Services map[string]composeService `yaml:"services"`
	Volumes  map[string]composeVolume  `yaml:"volumes,omitempty"`
}

type composeService struct {
	Image       string        `yaml:"image,omitempty"`
	Build       *composeBuild `yaml:"build,omitempty"`
	Ports       []string      `yaml:"ports,omitempty"`
	Volumes     []string      `yaml:"volumes,omitempty"`
	Environment any           `yaml:"environment,omitempty"`
	Command     []string      `yaml:"command,omitempty"`
	Restart     string        `yaml:"restart,omitempty"`
}

type composeBuild struct {
	Context    string `yaml:"context"`
	Dockerfile string `yaml:"dockerfile,omitempty"`
}

type composeVolume struct{}

func buildSpec(projectDir string, input Input, dest Destination) (*Spec, error) {
	spec := &Spec{Input: input, Destination: dest}
	service := composeService{
		Ports:   append([]string{}, input.Ports...),
		Command: append([]string{}, input.Command...),
		Restart: input.Restart,
	}
	env, err := parseEnvironment(input.Env)
	if err != nil {
		return nil, err
	}
	if len(env) > 0 {
		if input.wizard {
			service.Environment = append([]string{}, input.Env...)
		} else {
			service.Environment = env
		}
	}

	named := map[string]bool{}
	for _, raw := range input.Volumes {
		volume, err := parseVolume(raw)
		if err != nil {
			return nil, err
		}
		emitted := raw
		if volume.Bind {
			bind := Bind{Target: volume.Target, Home: volume.Home}
			switch {
			case volume.Home:
				bind.HostPath = volume.Source
			case filepath.IsAbs(volume.Source):
				bind.HostPath = filepath.Clean(volume.Source)
			default:
				abs := filepath.Clean(filepath.Join(projectDir, volume.Source))
				rel, relErr := relativePath(dest.Dir, abs)
				if relErr != nil {
					return nil, inputErrDetail(text(msgVolumeInvalid), text(msgVolumeRelative, raw))
				}
				bind.HostPath = abs
				emitted = joinVolume(rel, volume.Target, volume.Mode)
			}
			spec.Binds = append(spec.Binds, bind)
		}
		if volume.Named {
			named[volume.Source] = true
		}
		if volume.Source == "" {
			spec.Resources = append(spec.Resources, Resource{
				Kind: "anonymous_volume", Name: volume.Target, Detail: text(msgAnonymousVolumeNotice),
			})
		}
		service.Volumes = append(service.Volumes, emitted)
	}

	document := composeDocument{Services: map[string]composeService{input.Service: service}}
	if len(named) > 0 {
		document.Volumes = make(map[string]composeVolume, len(named))
		for name := range named {
			document.Volumes[name] = composeVolume{}
		}
		spec.NamedVolumes = make([]string, 0, len(named))
		for name := range named {
			spec.NamedVolumes = append(spec.NamedVolumes, name)
		}
		sort.Strings(spec.NamedVolumes)
	}

	switch input.Mode {
	case ModeDockerfile:
		contextAbs := resolvePath(projectDir, input.Context)
		info, statErr := os.Stat(contextAbs)
		if statErr != nil {
			return nil, inputErrDetail(text(msgContextMissing), text(msgBuildContextLine, contextAbs))
		}
		if !info.IsDir() {
			return nil, inputErrDetail(text(msgContextNotDir), contextAbs)
		}
		dockerfileAbs := input.Dockerfile
		if !filepath.IsAbs(dockerfileAbs) {
			dockerfileAbs = filepath.Join(contextAbs, dockerfileAbs)
		}
		dockerfileAbs = filepath.Clean(dockerfileAbs)
		info, statErr = os.Stat(dockerfileAbs)
		if statErr != nil {
			return nil, inputErrDetail(text(msgDockerfileMiss), fmt.Sprintf("Dockerfile: %s", dockerfileAbs))
		}
		if !info.Mode().IsRegular() {
			return nil, inputErrDetail(text(msgDockerfileNotReg), dockerfileAbs)
		}
		contextRel, relErr := relativePath(dest.Dir, contextAbs)
		if relErr != nil {
			contextRel = filepath.ToSlash(contextAbs)
		}
		dockerfileRel, relErr := filepath.Rel(contextAbs, dockerfileAbs)
		if relErr != nil {
			dockerfileRel = filepath.ToSlash(dockerfileAbs)
		}
		service.Build = &composeBuild{
			Context:    filepath.ToSlash(contextRel),
			Dockerfile: filepath.ToSlash(dockerfileRel),
		}
		document.Services = map[string]composeService{input.Service: service}
		spec.Notices = append(spec.Notices, text(msgNoticeExpose))
	case ModeImage:
		service.Image = input.Image
		document.Services = map[string]composeService{input.Service: service}
	default:
		return nil, inputErr(text(msgModeInvalid))
	}

	content, err := renderCompose(document)
	if err != nil {
		return nil, inputErrDetail(text(msgOutputInvalid), err.Error())
	}
	spec.Content = content

	spec.Resources = append(spec.Resources, Resource{
		Kind: "file", Name: dest.Path, Detail: text(msgSavedByDcraft),
	})
	for _, name := range spec.NamedVolumes {
		spec.Resources = append(spec.Resources, Resource{
			Kind: "named_volume", Name: name, Detail: text(msgCreatedByCompose),
		})
	}
	for _, bind := range spec.Binds {
		detail := text(msgHostPathNotice)
		if bind.Home {
			detail = text(msgHomePathNotice)
		}
		spec.Resources = append(spec.Resources, Resource{
			Kind: "bind", Name: bind.HostPath, Detail: detail,
		})
	}
	if len(env) > 0 {
		spec.Notices = append(spec.Notices, text(msgNoticeEnvPlain))
	}
	if dest.Outside {
		spec.Notices = append(spec.Notices, text(msgNoticeOutside))
	}
	spec.Notices = append(spec.Notices, text(msgNoticeEditable))
	return spec, nil
}

func renderCompose(document composeDocument) (string, error) {
	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)
	if err := encoder.Encode(document); err != nil {
		return "", err
	}
	if err := encoder.Close(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func resolvePath(projectDir, raw string) string {
	if filepath.IsAbs(raw) {
		return filepath.Clean(raw)
	}
	return filepath.Clean(filepath.Join(projectDir, raw))
}

// relativePath renders a path relative to the Compose file's directory. A
// relative bind source must keep its "." prefix or Compose would read it as a
// named volume instead of a host path.
func relativePath(fromDir, target string) (string, error) {
	rel, err := filepath.Rel(fromDir, target)
	if err != nil {
		return "", err
	}
	rel = filepath.ToSlash(rel)
	if rel == "" {
		return ".", nil
	}
	if rel != "." && !strings.HasPrefix(rel, ".") && !filepath.IsAbs(rel) {
		rel = "./" + rel
	}
	return rel, nil
}

func joinVolume(source, target, mode string) string {
	value := source + ":" + target
	if mode != "" {
		value += ":" + mode
	}
	return value
}

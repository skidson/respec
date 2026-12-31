package spec

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

var (
	skillNameRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	kebabIDRe   = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
)

// Validate checks a Skill against the Agent Skills specification, the Portable
// Metadata v1 schema, supporting resource references, script integrity, and
// cross-field consistency rules.
func Validate(skill *Skill) ValidationResult {
	res := ValidationResult{
		SkillName: skill.Frontmatter.Name,
		SkillDir:  skill.Dir,
	}
	if res.SkillName == "" {
		res.SkillName = skill.DirName
	}

	add := func(sev Severity, code, field, msg string) {
		res.Issues = append(res.Issues, ValidationIssue{
			Severity: sev,
			Code:     code,
			Field:    field,
			Message:  msg,
		})
	}

	// 1. Standard Agent Skills frontmatter validation
	name := skill.Frontmatter.Name
	if name == "" {
		add(SeverityError, "AS001", "name", "required field 'name' is missing or empty")
	} else {
		if len(name) > 64 {
			add(SeverityError, "AS002", "name", fmt.Sprintf("name exceeds 64 characters (%d)", len(name)))
		}
		if !skillNameRe.MatchString(name) {
			add(SeverityError, "AS003", "name", fmt.Sprintf("name %q must use lowercase alphanumeric characters and single hyphens, without leading/trailing hyphens", name))
		}
		if skill.DirName != "" && name != skill.DirName {
			add(SeverityError, "AS004", "name", fmt.Sprintf("name %q does not match parent directory name %q", name, skill.DirName))
		}
	}

	desc := strings.TrimSpace(skill.Frontmatter.Description)
	if desc == "" {
		add(SeverityError, "AS005", "description", "required field 'description' is missing or empty")
	} else if len(desc) > 1024 {
		add(SeverityError, "AS006", "description", fmt.Sprintf("description exceeds 1024 characters (%d)", len(desc)))
	}

	if len(skill.Frontmatter.Compatibility) > 500 {
		add(SeverityError, "AS007", "compatibility", fmt.Sprintf("compatibility exceeds 500 characters (%d)", len(skill.Frontmatter.Compatibility)))
	}

	if strings.TrimSpace(skill.Body) == "" {
		add(SeverityWarning, "AS008", "body", "SKILL.md instruction body is empty")
	}

	// 2. Portable metadata validation
	if skill.Portable.Present {
		validatePortable(skill, add)
	}

	// 3. Supporting resource references & script integrity
	validateResources(skill, add)

	return res
}

func validatePortable(skill *Skill, add func(Severity, string, string, string)) {
	schema := SchemaByKey()
	p := skill.Portable

	if p.Version == "" {
		add(SeverityError, "PM001", "metadata.portable.version", "portable.version is required when portable.* metadata keys are present")
	}

	// Check every raw portable.* key in deterministic order
	keys := make([]string, 0, len(p.Raw))
	for k := range p.Raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		val := strings.TrimSpace(p.Raw[k])
		fs, known := schema[k]
		if !known {
			add(SeverityError, "PM002", "metadata."+k, fmt.Sprintf("unknown portable metadata key %q", k))
			continue
		}
		if val == "" {
			add(SeverityError, "PM003", "metadata."+k, fmt.Sprintf("portable metadata key %q must not be empty", k))
			continue
		}

		if fs.MultiValue {
			items := splitCSV(val)
			if len(items) == 0 {
				add(SeverityError, "PM003", "metadata."+k, fmt.Sprintf("portable metadata key %q must contain at least one value", k))
				continue
			}
			seen := make(map[string]bool)
			for _, item := range items {
				if seen[item] {
					add(SeverityWarning, "PM004", "metadata."+k, fmt.Sprintf("duplicate value %q in %s", item, k))
				}
				seen[item] = true
				if len(fs.Allowed) > 0 {
					if !slices.Contains(fs.Allowed, item) {
						add(SeverityError, "PM005", "metadata."+k, fmt.Sprintf("invalid value %q for %s (allowed: %s)", item, k, strings.Join(fs.Allowed, ", ")))
					}
				} else if !kebabIDRe.MatchString(item) {
					add(SeverityError, "PM006", "metadata."+k, fmt.Sprintf("identifier %q in %s must be lowercase kebab-case", item, k))
				}
			}
		} else {
			if len(fs.Allowed) > 0 && !slices.Contains(fs.Allowed, val) {
				add(SeverityError, "PM005", "metadata."+k, fmt.Sprintf("invalid value %q for %s (allowed: %s)", val, k, strings.Join(fs.Allowed, ", ")))
			}
			if k == "portable.timeout" {
				if d, err := time.ParseDuration(val); err != nil || d <= 0 {
					add(SeverityError, "PM007", "metadata.portable.timeout", fmt.Sprintf("invalid duration %q (expected positive duration like 30s, 5m, 1h)", val))
				}
			}
		}
	}

	// Cross-field conflict rules
	if len(p.Invocation) > 1 && slices.Contains(p.Invocation, "disabled") {
		add(SeverityError, "PM010", "metadata.portable.invocation", "portable.invocation cannot combine 'disabled' with other invocation modes")
	}
	if p.Network == "none" && (p.HasCapability("network") || p.HasCapability("browser")) {
		add(SeverityError, "PM011", "metadata.portable.network", "portable.network is 'none' but portable.capabilities requires 'network' or 'browser'")
	}
	if p.SideEffects == "none" && p.HasCapability("filesystem-write") {
		add(SeverityError, "PM012", "metadata.portable.side-effects", "portable.side-effects is 'none' but portable.capabilities includes 'filesystem-write'")
	}
	if p.Execution == "delegated" && p.Context == "shared" {
		add(SeverityWarning, "PM013", "metadata.portable.execution", "portable.execution is 'delegated' while portable.context is 'shared'; delegated execution typically implies isolated context")
	}
	if p.SideEffects == "destructive" && (p.Confirmation == "" || p.Confirmation == "none") {
		add(SeverityWarning, "PM014", "metadata.portable.confirmation", "portable.side-effects is 'destructive' without confirmation requirement (consider 'before-destructive-actions' or 'always')")
	}
}

func validateResources(skill *Skill, add func(Severity, string, string, string)) {
	for _, ref := range skill.ReferencedPaths {
		if strings.HasPrefix(ref, "..") {
			add(SeverityError, "RES001", "body", fmt.Sprintf("referenced path %q escapes the skill directory", ref))
			continue
		}
		fullPath := filepath.Join(skill.Dir, filepath.FromSlash(ref))
		if _, err := os.Stat(fullPath); err != nil {
			add(SeverityError, "RES002", "body", fmt.Sprintf("referenced supporting file %q does not exist", ref))
		}
	}

	for _, r := range skill.Resources {
		if r.Category == "scripts" {
			if r.Size == 0 {
				add(SeverityWarning, "SCR001", r.RelPath, fmt.Sprintf("script %q is empty", r.RelPath))
				continue
			}
			fullPath := filepath.Join(skill.Dir, filepath.FromSlash(r.RelPath))
			data, err := os.ReadFile(fullPath)
			if err == nil {
				ext := strings.ToLower(filepath.Ext(r.RelPath))
				if (ext == ".sh" || ext == ".bash" || ext == ".zsh" || ext == ".py") && !strings.HasPrefix(string(data), "#!") {
					add(SeverityWarning, "SCR002", r.RelPath, fmt.Sprintf("script %q is missing a shebang line (e.g., #!/usr/bin/env bash)", r.RelPath))
				}
			}
			if !r.Executable {
				add(SeverityWarning, "SCR003", r.RelPath, fmt.Sprintf("script %q does not have the executable bit set", r.RelPath))
			}
		}
	}
}

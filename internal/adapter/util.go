package adapter

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/skidson/respec/internal/spec"
	"github.com/skidson/respec/internal/yamlutil"
)

const ManifestFileName = ".respec-manifest.json"

// InstallManifest tracks files written by respec so updates and uninstalls
// never destructively remove unmanaged directories or canonical sources.
type InstallManifest struct {
	ManagedBy string   `json:"managed_by"`
	Harness   string   `json:"harness"`
	SkillName string   `json:"skill_name"`
	SourceDir string   `json:"source_dir"`
	Files     []string `json:"files"`
}

// ResolveSkillsRoot determines the parent skills directory for an InstallTarget.
func ResolveSkillsRoot(a HarnessAdapter, target InstallTarget) (string, error) {
	switch target.Scope {
	case "", ScopeProject:
		base := target.BaseDir
		if base == "" {
			var err error
			base, err = os.Getwd()
			if err != nil {
				return "", err
			}
		}
		return filepath.Join(base, filepath.FromSlash(a.DefaultProjectDir())), nil
	case ScopeUser:
		return a.DefaultUserDir()
	case ScopeCustom:
		if target.BaseDir == "" {
			return "", fmt.Errorf("custom install scope requires a target directory")
		}
		return filepath.Abs(target.BaseDir)
	default:
		return "", fmt.Errorf("unknown install scope %q", target.Scope)
	}
}

// RenderSkillMD formats an OrderedMap frontmatter and Markdown body into a SKILL.md document.
func RenderSkillMD(fm *yamlutil.OrderedMap, body string) []byte {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString(yamlutil.Marshal(fm))
	b.WriteString("---\n\n")
	b.WriteString(strings.TrimLeft(body, "\n"))
	if !strings.HasSuffix(body, "\n") {
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

// BaseFrontmatter creates a deterministic copy of the standard Agent Skills
// frontmatter fields (name, description, license, compatibility, metadata).
func BaseFrontmatter(skill *spec.Skill) *yamlutil.OrderedMap {
	fm := yamlutil.NewOrderedMap()
	fm.Set("name", skill.Frontmatter.Name)
	fm.Set("description", skill.Frontmatter.Description)
	if skill.Frontmatter.License != "" {
		fm.Set("license", skill.Frontmatter.License)
	}
	if skill.Frontmatter.Compatibility != "" {
		fm.Set("compatibility", skill.Frontmatter.Compatibility)
	}
	if len(skill.Frontmatter.Metadata) > 0 {
		meta := yamlutil.NewOrderedMap()
		keys := make([]string, 0, len(skill.Frontmatter.Metadata))
		for k := range skill.Frontmatter.Metadata {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			meta.Set(k, skill.Frontmatter.Metadata[k])
		}
		fm.Set("metadata", meta)
	}
	return fm
}

// CollectResourceFiles reads all supporting resource files from a canonical skill
// in deterministic order (excluding SKILL.md and adapters/*.yaml).
func CollectResourceFiles(skill *spec.Skill) ([]GeneratedFile, error) {
	files := make([]GeneratedFile, 0, len(skill.Resources))
	for _, r := range skill.Resources {
		fullPath := filepath.Join(skill.Dir, filepath.FromSlash(r.RelPath))
		data, err := os.ReadFile(fullPath)
		if err != nil {
			return nil, fmt.Errorf("read resource %s: %w", r.RelPath, err)
		}
		mode := os.FileMode(0o644)
		if r.Executable {
			mode = 0o755
		}
		files = append(files, GeneratedFile{
			RelPath: r.RelPath,
			Content: data,
			Mode:    mode,
		})
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].RelPath < files[j].RelPath
	})
	return files, nil
}

// WriteBuildToDir writes a BuildResult into a destination directory deterministically.
func WriteBuildToDir(res BuildResult, destDir string) ([]string, error) {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return nil, err
	}
	written := make([]string, 0, len(res.Files))
	for _, f := range res.Files {
		outPath := filepath.Join(destDir, filepath.FromSlash(f.RelPath))
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return nil, err
		}
		mode := f.Mode
		if mode == 0 {
			mode = 0o644
		}
		if err := os.WriteFile(outPath, f.Content, mode); err != nil {
			return nil, err
		}
		written = append(written, f.RelPath)
	}
	sort.Strings(written)
	return written, nil
}

// StandardInstall implements safe, deterministic installation (copy or symlink)
// with manifest tracking and canonical-source protection.
func StandardInstall(a HarnessAdapter, skill *spec.Skill, target InstallTarget) (InstallResult, error) {
	buildRes, err := a.Build(skill)
	if err != nil {
		return InstallResult{}, err
	}
	skillsRoot, err := ResolveSkillsRoot(a, target)
	if err != nil {
		return InstallResult{}, err
	}
	destDir := filepath.Join(skillsRoot, skill.Frontmatter.Name)

	// Guard: never overwrite canonical source directory!
	absSource, err := filepath.Abs(skill.Dir)
	if err != nil {
		return InstallResult{}, err
	}
	absDest, err := filepath.Abs(destDir)
	if err != nil {
		return InstallResult{}, err
	}
	if absSource == absDest {
		return InstallResult{}, fmt.Errorf("refusing to install %q over its own canonical source directory %s", skill.Frontmatter.Name, absSource)
	}

	res := InstallResult{
		Harness:       a.Name(),
		SkillName:     skill.Frontmatter.Name,
		DestDir:       absDest,
		Compatibility: buildRes.Compatibility,
		Warnings:      append([]string(nil), buildRes.Warnings...),
	}

	// Check existing destination safely
	if info, statErr := os.Lstat(absDest); statErr == nil {
		isSymlink := info.Mode()&os.ModeSymlink != 0
		_, hasManifest := os.Stat(filepath.Join(absDest, ManifestFileName))
		if !isSymlink && hasManifest != nil && !target.Force {
			return InstallResult{}, fmt.Errorf("destination %s already exists and is not managed by respec (pass --force to overwrite)", absDest)
		}
		if !target.DryRun {
			if isSymlink {
				if err := os.Remove(absDest); err != nil {
					return InstallResult{}, err
				}
			} else {
				if err := os.RemoveAll(absDest); err != nil {
					return InstallResult{}, err
				}
			}
		}
	}

	if target.Symlink {
		// Symlink only when canonical SKILL.md and directory require no generated modifications.
		canSymlink := canDirectlySymlink(skill, buildRes)
		if canSymlink {
			if !target.DryRun {
				if err := os.MkdirAll(filepath.Dir(absDest), 0o755); err != nil {
					return InstallResult{}, err
				}
				if err := os.Symlink(absSource, absDest); err != nil {
					return InstallResult{}, err
				}
			}
			res.Symlinked = true
			return res, nil
		}
		res.Warnings = append(res.Warnings, "symlink requested but adapter generated harness-specific files; copying built artifacts to preserve canonical source")
	}

	if target.DryRun {
		for _, f := range buildRes.Files {
			res.FilesWritten = append(res.FilesWritten, f.RelPath)
		}
		return res, nil
	}

	written, err := WriteBuildToDir(buildRes, absDest)
	if err != nil {
		return InstallResult{}, err
	}

	manifest := InstallManifest{
		ManagedBy: "respec",
		Harness:   a.Name(),
		SkillName: skill.Frontmatter.Name,
		SourceDir: absSource,
		Files:     written,
	}
	mBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return InstallResult{}, err
	}
	mBytes = append(mBytes, '\n')
	if err := os.WriteFile(filepath.Join(absDest, ManifestFileName), mBytes, 0o644); err != nil {
		return InstallResult{}, err
	}
	res.FilesWritten = written
	return res, nil
}

func canDirectlySymlink(skill *spec.Skill, buildRes BuildResult) bool {
	if len(buildRes.Files) != len(skill.Resources)+1 {
		return false
	}
	origBytes, err := os.ReadFile(filepath.Join(skill.Dir, "SKILL.md"))
	if err != nil {
		return false
	}
	for _, f := range buildRes.Files {
		if f.RelPath == "SKILL.md" {
			return sha256Hex(origBytes) == sha256Hex(f.Content)
		}
	}
	return false
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// StandardUninstall removes a respec-managed installed skill without touching canonical source.
func StandardUninstall(a HarnessAdapter, skillName string, target InstallTarget) error {
	skillsRoot, err := ResolveSkillsRoot(a, target)
	if err != nil {
		return err
	}
	destDir := filepath.Join(skillsRoot, skillName)
	info, err := os.Lstat(destDir)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("skill %q is not installed at %s", skillName, destDir)
		}
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return os.Remove(destDir)
	}
	if _, err := os.Stat(filepath.Join(destDir, ManifestFileName)); err != nil && !target.Force {
		return fmt.Errorf("refusing to remove %s: not managed by respec (missing %s; pass --force to override)", destDir, ManifestFileName)
	}
	return os.RemoveAll(destDir)
}

// CommonSafetyAssessments appends standard advisory assessments for safety/constraint
// portable fields that no harness natively enforces in skill manifests.
func CommonSafetyAssessments(p spec.PortableMetadata) ([]FeatureAssessment, []string) {
	var features []FeatureAssessment
	var manual []string

	if p.Confirmation != "" && p.Confirmation != "none" {
		features = append(features, FeatureAssessment{
			Feature:    "portable.confirmation",
			Value:      p.Confirmation,
			Status:     StatusApproximate,
			Detail:     "Enforced via skill instructions and runtime approval prompts rather than a declarative frontmatter field.",
			ManualStep: "Ensure harness approval mode is not set to auto-approve destructive or external actions.",
		})
		manual = append(manual, "Verify harness approval settings align with portable.confirmation="+p.Confirmation+".")
	}
	if p.Network == "none" {
		features = append(features, FeatureAssessment{
			Feature:    "portable.network",
			Value:      p.Network,
			Status:     StatusUnsupported,
			Detail:     "Skill manifests cannot disable network access at the sandbox layer.",
			ManualStep: "Run the harness in an offline/sandboxed mode if strict network isolation is required.",
		})
		manual = append(manual, "Enforce network=none via harness sandbox or OS firewall configuration.")
	} else if p.Network != "" {
		features = append(features, FeatureAssessment{
			Feature: "portable.network",
			Value:   p.Network,
			Status:  StatusApproximate,
			Detail:  "Advisory metadata; runtime network availability depends on the harness environment.",
		})
	}
	if p.Timeout != "" {
		features = append(features, FeatureAssessment{
			Feature: "portable.timeout",
			Value:   p.Timeout,
			Status:  StatusUnsupported,
			Detail:  "Skill manifests do not support per-skill execution timeouts.",
		})
	}
	if p.Concurrency != "" && p.Concurrency != "single" {
		features = append(features, FeatureAssessment{
			Feature: "portable.concurrency",
			Value:   p.Concurrency,
			Status:  StatusUnsupported,
			Detail:  "Skill manifests do not support declarative concurrency limits.",
		})
	}
	return features, manual
}

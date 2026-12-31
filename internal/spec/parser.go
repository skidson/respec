package spec

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/skidson/respec/internal/yamlutil"
)

var (
	markdownLinkRe = regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	backtickPathRe = regexp.MustCompile("`((?:\\./)?(?:scripts|references|assets|resources|examples)/[A-Za-z0-9._/-]+)`")
)

// ParseDir loads a canonical skill from a directory containing SKILL.md.
func ParseDir(dir string) (*Skill, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve skill dir %q: %w", dir, err)
	}
	info, err := os.Stat(absDir)
	if err != nil {
		return nil, fmt.Errorf("stat skill dir %q: %w", dir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%q is not a directory", dir)
	}

	skillMDPath := filepath.Join(absDir, "SKILL.md")
	rawBytes, err := os.ReadFile(skillMDPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", skillMDPath, err)
	}

	fmText, body, err := splitFrontmatter(string(rawBytes))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", skillMDPath, err)
	}

	fmMap, err := yamlutil.Parse(fmText)
	if err != nil {
		return nil, fmt.Errorf("%s frontmatter: %w", skillMDPath, err)
	}

	skill := &Skill{
		Dir:            absDir,
		DirName:        filepath.Base(absDir),
		RawFrontmatter: fmMap,
		Body:           body,
		AdapterConfigs: make(map[string]*yamlutil.OrderedMap),
	}

	skill.Frontmatter = extractFrontmatter(fmMap)
	skill.Portable = extractPortable(skill.Frontmatter.Metadata)
	skill.ReferencedPaths = extractReferencedPaths(body)

	if err := scanResourcesAndAdapters(absDir, skill); err != nil {
		return nil, err
	}

	return skill, nil
}

// DiscoverSkills finds all skill directories under rootDir (containing SKILL.md).
func DiscoverSkills(rootDir string) ([]*Skill, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, err
	}
	var dirs []string
	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != absRoot && (strings.HasPrefix(name, ".") || name == "node_modules" || name == "dist" || name == "build") {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "SKILL.md" {
			dirs = append(dirs, filepath.Dir(path))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(dirs)
	skills := make([]*Skill, 0, len(dirs))
	for _, d := range dirs {
		sk, err := ParseDir(d)
		if err != nil {
			return nil, err
		}
		skills = append(skills, sk)
	}
	return skills, nil
}

func splitFrontmatter(content string) (string, string, error) {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	if !strings.HasPrefix(normalized, "---\n") {
		return "", "", fmt.Errorf("SKILL.md must begin with YAML frontmatter delimited by ---")
	}
	rest := normalized[4:]
	lines := strings.Split(rest, "\n")
	endIdx := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "---" {
			endIdx = i
			break
		}
	}
	if endIdx == -1 {
		return "", "", fmt.Errorf("unterminated YAML frontmatter (missing closing ---)")
	}
	fm := strings.Join(lines[:endIdx], "\n")
	body := strings.Join(lines[endIdx+1:], "\n")
	body = strings.TrimLeft(body, "\n")
	return fm, body, nil
}

func extractFrontmatter(m *yamlutil.OrderedMap) Frontmatter {
	fm := Frontmatter{
		Metadata: make(map[string]string),
	}
	fm.Name, _ = m.GetString("name")
	fm.Description, _ = m.GetString("description")
	fm.License, _ = m.GetString("license")
	fm.Compatibility, _ = m.GetString("compatibility")
	if v, ok := m.Get("allowed-tools"); ok {
		switch tv := v.(type) {
		case string:
			fm.AllowedTools = tv
		case []any:
			parts := make([]string, 0, len(tv))
			for _, item := range tv {
				parts = append(parts, fmt.Sprintf("%v", item))
			}
			fm.AllowedTools = strings.Join(parts, " ")
		}
	}
	if metaVal, ok := m.Get("metadata"); ok {
		if metaMap, ok := metaVal.(*yamlutil.OrderedMap); ok {
			for _, k := range metaMap.Keys {
				if sv, ok := metaMap.GetString(k); ok {
					fm.Metadata[k] = sv
				}
			}
		}
	}
	return fm
}

func extractPortable(meta map[string]string) PortableMetadata {
	p := PortableMetadata{
		Raw: make(map[string]string),
	}
	for k, v := range meta {
		if !strings.HasPrefix(k, "portable.") {
			continue
		}
		p.Present = true
		p.Raw[k] = v
		switch k {
		case "portable.version":
			p.Version = strings.TrimSpace(v)
		case "portable.type":
			p.Type = strings.TrimSpace(v)
		case "portable.invocation":
			p.Invocation = splitCSV(v)
		case "portable.argument-mode":
			p.ArgumentMode = strings.TrimSpace(v)
		case "portable.context":
			p.Context = strings.TrimSpace(v)
		case "portable.execution":
			p.Execution = strings.TrimSpace(v)
		case "portable.timeout":
			p.Timeout = strings.TrimSpace(v)
		case "portable.concurrency":
			p.Concurrency = strings.TrimSpace(v)
		case "portable.inputs":
			p.Inputs = splitCSV(v)
		case "portable.outputs":
			p.Outputs = splitCSV(v)
		case "portable.capabilities":
			p.Capabilities = splitCSV(v)
		case "portable.confirmation":
			p.Confirmation = strings.TrimSpace(v)
		case "portable.side-effects":
			p.SideEffects = strings.TrimSpace(v)
		case "portable.idempotency":
			p.Idempotency = strings.TrimSpace(v)
		case "portable.failure-policy":
			p.FailurePolicy = strings.TrimSpace(v)
		case "portable.security":
			p.Security = strings.TrimSpace(v)
		case "portable.network":
			p.Network = strings.TrimSpace(v)
		case "portable.os":
			p.OS = splitCSV(v)
		}
	}
	return p
}

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		t := strings.TrimSpace(p)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

func extractReferencedPaths(body string) []string {
	seen := make(map[string]bool)
	var refs []string
	addRef := func(raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" || strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") || strings.HasPrefix(raw, "#") || strings.HasPrefix(raw, "mailto:") {
			return
		}
		// Strip anchor fragment if present
		if idx := strings.IndexByte(raw, '#'); idx >= 0 {
			raw = raw[:idx]
		}
		clean := filepath.ToSlash(filepath.Clean(raw))
		if clean == "." || clean == "" {
			return
		}
		if !seen[clean] {
			seen[clean] = true
			refs = append(refs, clean)
		}
	}

	for _, match := range markdownLinkRe.FindAllStringSubmatch(body, -1) {
		if len(match) > 1 {
			addRef(match[1])
		}
	}
	for _, match := range backtickPathRe.FindAllStringSubmatch(body, -1) {
		if len(match) > 1 {
			addRef(match[1])
		}
	}
	sort.Strings(refs)
	return refs
}

func scanResourcesAndAdapters(skillDir string, skill *Skill) error {
	err := filepath.WalkDir(skillDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == skillDir {
			return nil
		}
		rel, err := filepath.Rel(skillDir, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if relSlash == "SKILL.md" {
			return nil
		}
		// Check adapters/<name>.yaml
		if strings.HasPrefix(relSlash, "adapters/") && (strings.HasSuffix(relSlash, ".yaml") || strings.HasSuffix(relSlash, ".yml")) {
			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("read adapter config %s: %w", path, err)
			}
			parsed, err := yamlutil.Parse(string(data))
			if err != nil {
				return fmt.Errorf("parse adapter config %s: %w", path, err)
			}
			base := filepath.Base(relSlash)
			stem := strings.TrimSuffix(strings.TrimSuffix(base, ".yaml"), ".yml")
			skill.AdapterConfigs[stem] = parsed
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}
		cat := "other"
		top := strings.SplitN(relSlash, "/", 2)[0]
		switch top {
		case "scripts", "references", "assets":
			cat = top
		}
		skill.Resources = append(skill.Resources, ResourceFile{
			RelPath:    relSlash,
			Category:   cat,
			Executable: info.Mode()&0o111 != 0,
			Size:       info.Size(),
		})
		return nil
	})
	if err != nil {
		return err
	}
	sort.Slice(skill.Resources, func(i, j int) bool {
		return skill.Resources[i].RelPath < skill.Resources[j].RelPath
	})
	return nil
}

// Package cli implements the respec command-line interface.
package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/skidson/respec/internal/adapter"
	"github.com/skidson/respec/internal/adapter/antigravity"
	"github.com/skidson/respec/internal/adapter/claude"
	"github.com/skidson/respec/internal/adapter/codex"
	"github.com/skidson/respec/internal/adapter/kiro"
	"github.com/skidson/respec/internal/spec"
)

// Version is the CLI version string.
const Version = "0.1.0"

// App holds CLI dependencies and IO streams for testability.
type App struct {
	Registry *adapter.Registry
	Stdout   io.Writer
	Stderr   io.Writer
	WorkDir  string
}

// NewApp constructs an App with all default harness adapters registered.
func NewApp(stdout, stderr io.Writer) *App {
	wd, _ := os.Getwd()
	return &App{
		Registry: adapter.NewRegistry(
			claude.New(),
			codex.New(),
			antigravity.New(),
			kiro.New(),
		),
		Stdout:  stdout,
		Stderr:  stderr,
		WorkDir: wd,
	}
}

// Run executes the CLI with the provided arguments (excluding argv[0]).
// Returns an exit code.
func (a *App) Run(args []string) int {
	if len(args) == 0 {
		a.printUsage()
		return 0
	}

	cmd := args[0]
	rest := args[1:]

	switch cmd {
	case "-h", "--help", "help":
		a.printUsage()
		return 0
	case "-v", "--version", "version":
		fmt.Fprintf(a.Stdout, "respec %s (portable metadata v%s)\n", Version, spec.CurrentPortableVersion)
		return 0
	case "validate":
		return a.cmdValidate(rest)
	case "build":
		return a.cmdBuild(rest)
	case "install":
		return a.cmdInstall(rest)
	case "uninstall":
		return a.cmdUninstall(rest)
	case "list":
		return a.cmdList(rest)
	case "inspect":
		return a.cmdInspect(rest)
	case "compatibility", "compat":
		return a.cmdCompatibility(rest)
	default:
		fmt.Fprintf(a.Stderr, "error: unknown command %q\n\n", cmd)
		a.printUsage()
		return 2
	}
}

func (a *App) printUsage() {
	fmt.Fprint(a.Stdout, `respec - Cross-Agent Skills Portability Framework

Usage:
  respec <command> [flags] [arguments]

Commands:
  validate [path...]                     Validate canonical skills and portable metadata
  build [--target <t>] [--out <dir>]     Build harness-specific skill packages
  install <target|all> [flags] [path...] Install skills into harness directories
  uninstall <target|all> [flags] <name>  Remove respec-managed installed skills
  list [dir]                             List discovered canonical skills
  inspect <skill-name|path>              Inspect skill metadata and resources
  compatibility <skill-name|path>        Show cross-harness compatibility report
  version                                Print CLI and metadata specification version

Targets:
  claude, codex, antigravity, kiro, all

Run "respec <command> --help" for command-specific flags.
`)
}

func (a *App) cmdValidate(args []string) int {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	target := fs.String("target", "", "Optional target harness for harness-specific checks (claude, codex, antigravity, kiro)")
	asJSON := fs.Bool("json", false, "Output validation results as JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	skills, err := a.resolveSkills(fs.Args())
	if err != nil {
		fmt.Fprintf(a.Stderr, "error: %v\n", err)
		return 1
	}

	var targetAdapter adapter.HarnessAdapter
	if *target != "" {
		targetAdapter, err = a.Registry.Get(*target)
		if err != nil {
			fmt.Fprintf(a.Stderr, "error: %v\n", err)
			return 2
		}
	}

	results := make([]spec.ValidationResult, 0, len(skills))
	allValid := true
	for _, sk := range skills {
		var res spec.ValidationResult
		if targetAdapter != nil {
			res = targetAdapter.Validate(sk)
		} else {
			res = spec.Validate(sk)
		}
		if !res.Valid() {
			allValid = false
		}
		results = append(results, res)
	}

	if *asJSON {
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(results)
	} else {
		for _, res := range results {
			status := "OK"
			if !res.Valid() {
				status = "FAIL"
			} else if res.WarningCount() > 0 {
				status = "WARN"
			}
			fmt.Fprintf(a.Stdout, "[%s] %s (%d errors, %d warnings)\n", status, res.SkillName, res.ErrorCount(), res.WarningCount())
			for _, iss := range res.Issues {
				field := ""
				if iss.Field != "" {
					field = " (" + iss.Field + ")"
				}
				fmt.Fprintf(a.Stdout, "  - [%s] %s%s: %s\n", strings.ToUpper(string(iss.Severity)), iss.Code, field, iss.Message)
			}
		}
	}

	if !allValid {
		return 1
	}
	return 0
}

func (a *App) cmdBuild(args []string) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	target := fs.String("target", "all", "Target harness: claude, codex, antigravity, kiro, or all")
	outDir := fs.String("out", filepath.Join(a.WorkDir, "dist"), "Output directory for built packages")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	adapters, err := a.resolveAdapters(*target)
	if err != nil {
		fmt.Fprintf(a.Stderr, "error: %v\n", err)
		return 2
	}
	skills, err := a.resolveSkills(fs.Args())
	if err != nil {
		fmt.Fprintf(a.Stderr, "error: %v\n", err)
		return 1
	}

	for _, sk := range skills {
		vr := spec.Validate(sk)
		if !vr.Valid() {
			fmt.Fprintf(a.Stderr, "error: skill %q failed validation (%d errors); run 'respec validate' for details\n", sk.Frontmatter.Name, vr.ErrorCount())
			return 1
		}
		for _, ad := range adapters {
			res, err := ad.Build(sk)
			if err != nil {
				fmt.Fprintf(a.Stderr, "error: build %s for %s: %v\n", sk.Frontmatter.Name, ad.Name(), err)
				return 1
			}
			dest := filepath.Join(*outDir, ad.Name(), sk.Frontmatter.Name)
			written, err := adapter.WriteBuildToDir(res, dest)
			if err != nil {
				fmt.Fprintf(a.Stderr, "error: write %s: %v\n", dest, err)
				return 1
			}
			fmt.Fprintf(a.Stdout, "Built %s -> %s (%d files)\n", sk.Frontmatter.Name, dest, len(written))
			for _, w := range res.Warnings {
				fmt.Fprintf(a.Stdout, "  warning: %s\n", w)
			}
		}
	}
	return 0
}

func (a *App) cmdInstall(args []string) int {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		fmt.Fprintf(a.Stderr, "error: install requires a target harness (claude, codex, antigravity, kiro, or all)\n")
		return 2
	}
	targetName := args[0]
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	scope := fs.String("scope", "project", "Install scope: project, user, or custom")
	customDir := fs.String("dir", "", "Destination directory (project root for project scope, or skills dir for custom scope)")
	symlink := fs.Bool("symlink", false, "Symlink directly to canonical skill directory when no files are modified")
	force := fs.Bool("force", false, "Overwrite existing unmanaged skill directories")
	dryRun := fs.Bool("dry-run", false, "Show what would be installed without writing files")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}

	adapters, err := a.resolveAdapters(targetName)
	if err != nil {
		fmt.Fprintf(a.Stderr, "error: %v\n", err)
		return 2
	}
	skills, err := a.resolveSkills(fs.Args())
	if err != nil {
		fmt.Fprintf(a.Stderr, "error: %v\n", err)
		return 1
	}

	baseDir := *customDir
	if *scope == "project" && baseDir == "" {
		baseDir = a.WorkDir
	}

	installTarget := adapter.InstallTarget{
		Scope:   adapter.InstallScope(*scope),
		BaseDir: baseDir,
		Symlink: *symlink,
		Force:   *force,
		DryRun:  *dryRun,
	}

	for _, sk := range skills {
		vr := spec.Validate(sk)
		if !vr.Valid() {
			fmt.Fprintf(a.Stderr, "error: skill %q failed validation (%d errors)\n", sk.Frontmatter.Name, vr.ErrorCount())
			return 1
		}
		for _, ad := range adapters {
			res, err := ad.Install(sk, installTarget)
			if err != nil {
				fmt.Fprintf(a.Stderr, "error: install %s for %s: %v\n", sk.Frontmatter.Name, ad.Name(), err)
				return 1
			}
			mode := fmt.Sprintf("%d files", len(res.FilesWritten))
			if res.Symlinked {
				mode = "symlink"
			}
			prefix := "Installed"
			if *dryRun {
				prefix = "[dry-run] Would install"
			}
			fmt.Fprintf(a.Stdout, "%s %s (%s) -> %s [%s]\n", prefix, res.SkillName, res.Harness, res.DestDir, mode)
			for _, w := range res.Warnings {
				fmt.Fprintf(a.Stdout, "  warning: %s\n", w)
			}
		}
	}
	return 0
}

func (a *App) cmdUninstall(args []string) int {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		fmt.Fprintf(a.Stderr, "error: uninstall requires a target harness (claude, codex, antigravity, kiro, or all)\n")
		return 2
	}
	targetName := args[0]
	fs := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	scope := fs.String("scope", "project", "Install scope: project, user, or custom")
	customDir := fs.String("dir", "", "Destination directory")
	force := fs.Bool("force", false, "Remove even if not managed by respec")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	skillNames := fs.Args()
	if len(skillNames) == 0 {
		fmt.Fprintf(a.Stderr, "error: uninstall requires at least one skill name\n")
		return 2
	}

	adapters, err := a.resolveAdapters(targetName)
	if err != nil {
		fmt.Fprintf(a.Stderr, "error: %v\n", err)
		return 2
	}

	baseDir := *customDir
	if *scope == "project" && baseDir == "" {
		baseDir = a.WorkDir
	}
	target := adapter.InstallTarget{
		Scope:   adapter.InstallScope(*scope),
		BaseDir: baseDir,
		Force:   *force,
	}

	for _, name := range skillNames {
		for _, ad := range adapters {
			if err := ad.Uninstall(name, target); err != nil {
				fmt.Fprintf(a.Stderr, "error: uninstall %s from %s: %v\n", name, ad.Name(), err)
				return 1
			}
			fmt.Fprintf(a.Stdout, "Uninstalled %s (%s)\n", name, ad.Name())
		}
	}
	return 0
}

func (a *App) cmdList(args []string) int {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}

	root := filepath.Join(a.WorkDir, "skills")
	if fs.NArg() > 0 {
		root = fs.Arg(0)
	}
	skills, err := spec.DiscoverSkills(root)
	if err != nil {
		fmt.Fprintf(a.Stderr, "error: discover skills in %s: %v\n", root, err)
		return 1
	}
	if len(skills) == 0 {
		fmt.Fprintf(a.Stdout, "No skills found in %s\n", root)
		return 0
	}
	for _, sk := range skills {
		pTag := "standard"
		if sk.Portable.Present {
			pTag = "portable-v" + sk.Portable.Version
		}
		fmt.Fprintf(a.Stdout, "%-24s  %-12s  %s\n", sk.Frontmatter.Name, pTag, sk.Frontmatter.Description)
	}
	return 0
}

func (a *App) cmdInspect(args []string) int {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintf(a.Stderr, "error: inspect requires a single skill name or path\n")
		return 2
	}
	sk, err := a.resolveSingleSkill(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(a.Stderr, "error: %v\n", err)
		return 1
	}

	fmt.Fprintf(a.Stdout, "Name:          %s\n", sk.Frontmatter.Name)
	fmt.Fprintf(a.Stdout, "Directory:     %s\n", sk.Dir)
	fmt.Fprintf(a.Stdout, "Description:   %s\n", sk.Frontmatter.Description)
	if sk.Frontmatter.License != "" {
		fmt.Fprintf(a.Stdout, "License:       %s\n", sk.Frontmatter.License)
	}
	if sk.Frontmatter.Compatibility != "" {
		fmt.Fprintf(a.Stdout, "Compatibility: %s\n", sk.Frontmatter.Compatibility)
	}
	if sk.Portable.Present {
		fmt.Fprintln(a.Stdout, "\nPortable Metadata:")
		keys := make([]string, 0, len(sk.Portable.Raw))
		for k := range sk.Portable.Raw {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(a.Stdout, "  %-28s %s\n", k+":", sk.Portable.Raw[k])
		}
	}
	if len(sk.Resources) > 0 {
		fmt.Fprintln(a.Stdout, "\nSupporting Resources:")
		for _, r := range sk.Resources {
			execTag := ""
			if r.Executable {
				execTag = " [executable]"
			}
			fmt.Fprintf(a.Stdout, "  - %s (%s, %d bytes)%s\n", r.RelPath, r.Category, r.Size, execTag)
		}
	}
	if len(sk.AdapterConfigs) > 0 {
		fmt.Fprintln(a.Stdout, "\nAdapter Overrides:")
		names := make([]string, 0, len(sk.AdapterConfigs))
		for k := range sk.AdapterConfigs {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, n := range names {
			fmt.Fprintf(a.Stdout, "  - adapters/%s.yaml\n", n)
		}
	}
	return 0
}

func (a *App) cmdCompatibility(args []string) int {
	fs := flag.NewFlagSet("compatibility", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	target := fs.String("target", "all", "Target harness: claude, codex, antigravity, kiro, or all")
	asJSON := fs.Bool("json", false, "Output compatibility report as JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintf(a.Stderr, "error: compatibility requires a single skill name or path\n")
		return 2
	}

	sk, err := a.resolveSingleSkill(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(a.Stderr, "error: %v\n", err)
		return 1
	}
	adapters, err := a.resolveAdapters(*target)
	if err != nil {
		fmt.Fprintf(a.Stderr, "error: %v\n", err)
		return 2
	}

	reports := make([]adapter.CompatibilityReport, 0, len(adapters))
	for _, ad := range adapters {
		reports = append(reports, ad.Compatibility(sk))
	}

	if *asJSON {
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(reports)
		return 0
	}

	fmt.Fprintf(a.Stdout, "Compatibility Report: %s\n", sk.Frontmatter.Name)
	for _, rep := range reports {
		fmt.Fprintf(a.Stdout, "\n=== %s ===\n", rep.Harness)
		for _, f := range rep.Features {
			val := ""
			if f.Value != "" {
				val = "=" + f.Value
			}
			native := ""
			if f.NativeKey != "" {
				native = " -> " + f.NativeKey
			}
			fmt.Fprintf(a.Stdout, "  [%-11s] %s%s%s\n", strings.ToUpper(string(f.Status)), f.Feature, val, native)
			fmt.Fprintf(a.Stdout, "                %s\n", f.Detail)
		}
		if len(rep.MissingCapabilities) > 0 {
			fmt.Fprintf(a.Stdout, "  Missing capabilities: %s\n", strings.Join(rep.MissingCapabilities, ", "))
		}
		if len(rep.ManualSteps) > 0 {
			fmt.Fprintln(a.Stdout, "  Manual configuration:")
			for _, ms := range rep.ManualSteps {
				fmt.Fprintf(a.Stdout, "    * %s\n", ms)
			}
		}
		for _, n := range rep.Notes {
			fmt.Fprintf(a.Stdout, "  Note: %s\n", n)
		}
	}
	return 0
}

func (a *App) resolveAdapters(target string) ([]adapter.HarnessAdapter, error) {
	if strings.EqualFold(strings.TrimSpace(target), "all") {
		return a.Registry.All(), nil
	}
	ad, err := a.Registry.Get(target)
	if err != nil {
		return nil, err
	}
	return []adapter.HarnessAdapter{ad}, nil
}

func (a *App) resolveSkills(paths []string) ([]*spec.Skill, error) {
	if len(paths) == 0 {
		defaultDir := filepath.Join(a.WorkDir, "skills")
		skills, err := spec.DiscoverSkills(defaultDir)
		if err != nil {
			return nil, fmt.Errorf("discover skills in %s: %w", defaultDir, err)
		}
		if len(skills) == 0 {
			return nil, fmt.Errorf("no skills found in %s", defaultDir)
		}
		return skills, nil
	}

	var out []*spec.Skill
	for _, p := range paths {
		sk, err := a.resolveSingleSkill(p)
		if err == nil {
			out = append(out, sk)
			continue
		}
		// Fallback: treat path as a directory containing multiple skills
		discovered, derr := spec.DiscoverSkills(p)
		if derr == nil && len(discovered) > 0 {
			out = append(out, discovered...)
			continue
		}
		return nil, err
	}
	return out, nil
}

func (a *App) resolveSingleSkill(nameOrPath string) (*spec.Skill, error) {
	// 1. Direct path to skill directory
	candidate := nameOrPath
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(a.WorkDir, candidate)
	}
	if _, err := os.Stat(filepath.Join(candidate, "SKILL.md")); err == nil {
		return spec.ParseDir(candidate)
	}
	// 2. Skill name under <WorkDir>/skills/<name>
	byName := filepath.Join(a.WorkDir, "skills", nameOrPath)
	if _, err := os.Stat(filepath.Join(byName, "SKILL.md")); err == nil {
		return spec.ParseDir(byName)
	}
	return nil, fmt.Errorf("skill %q not found (checked %s and %s)", nameOrPath, candidate, byName)
}

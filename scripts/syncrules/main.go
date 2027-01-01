// Command syncrules copies the template's rule layer into another project.
//
// This program exists because a project started from the
// template must be able to re-sync every rule with one command, without
// hand-copying files or pulling demo domain code from the template.
//
// Source: https://github.com/Hidayathamir/golang-clean-architecture
// Usage (from the target project root):
//
//	git clone --depth 1 https://github.com/Hidayathamir/golang-clean-architecture /tmp/tpl
//	cd /tmp/tpl && go run ./scripts/syncrules -src ../my-project
//	# after first sync, `make sync-rules` in the target does the same.
//
// Flags:
//
//	-src <path|url>  template source (default: the github URL below)
//	-ref <branch>   branch/tag to sync from (default: main)
//	-dry-run        print what would change, write nothing
//	-force          overwrite existing opencode.jsonc even if it differs
//
// What syncs (rules only, never domain code):
//   - scripts/checkrules/**, scripts/checkcommitmsg/**, scripts/addfuncname/**,
//     scripts/checkhooks/**
//   - .githooks/**, .golangci.yml
//   - Makefile: the variables and targets listed in makeVariables and
//     makeTargets (appended if missing)
//   - opencode.jsonc: deny-edit permissions merged in; MCP servers untouched
//     unless -force
//   - AGENTS.md: rule sections refreshed between markers; file created if absent
//
// After copying it activates hooks (core.hooksPath=.githooks) and runs
// `make check-rules`.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const (
	defaultSrc = "https://github.com/Hidayathamir/golang-clean-architecture"
	defaultRef = "main"
)

// ruleFiles are copied verbatim. Directories are walked recursively.
var ruleFiles = []string{
	"scripts/checkrules",
	"scripts/checkcommitmsg",
	"scripts/addfuncname",
	"scripts/checkhooks",
	"scripts/syncrules",
	".githooks",
	".golangci.yml",
}

// targetOwnedFiles are relative paths under a copied directory that the target
// project keeps: they name domain code, not layer rules. The reason they are
// skipped instead of merged is because the target's list is authoritative and
// a merge would resurrect template demo entries on every sync.
var targetOwnedFiles = map[string]bool{
	"scripts/checkrules/txscoped.go": true,
}

func main() {
	src := flag.String("src", defaultSrc, "template source: local path or git URL")
	ref := flag.String("ref", defaultRef, "branch or tag to sync from")
	dryRun := flag.Bool("dry-run", false, "print what would change; write nothing")
	force := flag.Bool("force", false, "overwrite existing opencode.jsonc")
	flag.Parse()

	if err := run(*src, *ref, *dryRun, *force); err != nil {
		fmt.Fprintf(os.Stderr, "❌ sync-rules: %v\n", err)
		os.Exit(1)
	}
}

// srcDir resolves a local path or clones a remote into a temp dir
// is because the same command must work offline from a clone and online from
// GitHub.
func srcDir(src, ref string) (string, func(), error) {
	if _, err := os.Stat(src); err == nil {
		abs, err := filepath.Abs(src)
		if err != nil {
			return "", nil, err
		}
		if !isTemplate(abs) {
			return "", nil, fmt.Errorf("%s is not a template checkout (no scripts/checkrules)", src)
		}
		return abs, func() {}, nil
	}

	tmp, err := os.MkdirTemp("", "syncrules-*")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(tmp) }
	cmd := exec.Command("git", "clone", "--quiet", "--depth", "1", "--branch", ref, src, tmp)
	if out, err := cmd.CombinedOutput(); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("clone %s@%s: %w\n%s", src, ref, err, out)
	}
	if !isTemplate(tmp) {
		cleanup()
		return "", nil, fmt.Errorf("%s is not a template checkout (no scripts/checkrules)", src)
	}
	return tmp, cleanup, nil
}

func isTemplate(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "scripts", "checkrules", "main.go"))
	return err == nil
}

func run(src, ref string, dryRun, force bool) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	if isTemplate(cwd) && samePath(cwd, src) {
		return fmt.Errorf("already in the template; run sync-rules from the target project")
	}

	templateDir, cleanup, err := srcDir(src, ref)
	if err != nil {
		return err
	}
	defer cleanup()

	plan, err := buildPlan(templateDir, cwd, force)
	if err != nil {
		return err
	}
	for _, line := range plan.report() {
		fmt.Println(line)
	}
	if len(plan.writes) == 0 {
		fmt.Println("✅ rules already up to date")
		return nil
	}
	if dryRun {
		fmt.Printf("dry-run: %d file(s) would change; nothing written\n", len(plan.writes))
		return nil
	}

	for _, w := range plan.writes {
		if err := os.MkdirAll(filepath.Dir(w.dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(w.dst, []byte(w.content), w.mode); err != nil {
			return err
		}
		fmt.Printf("write %s\n", w.dst)
	}

	if err := activateHooks(cwd); err != nil {
		fmt.Fprintf(os.Stderr, "⚠️  hooks: %v (run `make setup`)\n", err)
	}
	fmt.Println("🔍 verifying with make check-rules...")
	if out, err := runIn(cwd, "make", "check-rules"); err != nil {
		return fmt.Errorf("check-rules failed after sync:\n%s\n%v", out, err)
	} else {
		fmt.Println(strings.TrimSpace(out))
	}
	fmt.Println("✅ rules synced")
	return nil
}

func samePath(a, b string) bool {
	aa, err1 := filepath.Abs(a)
	bb, err2 := filepath.Abs(b)
	return err1 == nil && err2 == nil && aa == bb
}

// plan separates discovery from writing because a dry-run must
// show every change before anything is touched.
type write struct {
	dst     string
	content string
	mode    os.FileMode
}

type plan struct {
	writes []write
	notes  []string
}

func (p *plan) report() []string {
	lines := []string{"sync-rules plan:"}
	for _, w := range p.writes {
		lines = append(lines, "  ~ "+w.dst)
	}
	for _, n := range p.notes {
		lines = append(lines, "  ! "+n)
	}
	if len(p.writes) == 0 {
		lines = append(lines, "  (no changes)")
	}
	return lines
}

func buildPlan(templateDir, targetDir string, force bool) (*plan, error) {
	p := &plan{}

	for _, rel := range ruleFiles {
		src := filepath.Join(templateDir, rel)
		info, err := os.Stat(src)
		if err != nil {
			return nil, fmt.Errorf("template missing %s: %w", rel, err)
		}
		if !info.IsDir() {
			if err := p.addFile(src, filepath.Join(targetDir, rel), 0o644); err != nil {
				return nil, err
			}
			continue
		}
		err = filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			sub, _ := filepath.Rel(src, path)
			if targetOwnedFiles[filepath.ToSlash(filepath.Join(rel, sub))] {
				return nil
			}
			dst := filepath.Join(targetDir, rel, sub)
			mode := os.FileMode(0o644)
			if rel == ".githooks" {
				mode = 0o755
			}
			return p.addFile(path, dst, mode)
		})
		if err != nil {
			return nil, err
		}
	}

	// Merge Makefile targets instead of overwriting: the target project's
	// Makefile carries its own recipes that must survive a sync.
	mk, err := os.ReadFile(filepath.Join(templateDir, "Makefile"))
	if err != nil {
		return nil, err
	}
	targetMk := filepath.Join(targetDir, "Makefile")
	current, _ := os.ReadFile(targetMk)
	merged, missing := mergeMakefileTargets(string(current), string(mk))
	if missing != nil {
		p.notes = append(p.notes, "Makefile targets not found in template: "+strings.Join(missing, ", "))
	}
	if string(current) != merged {
		p.writes = append(p.writes, write{dst: targetMk, content: merged, mode: 0o644})
	}

	// opencode.jsonc holds credentials-adjacent MCP config; merge permissions
	// only, never clobber servers without -force.
	oc, err := os.ReadFile(filepath.Join(templateDir, "opencode.jsonc"))
	if err != nil {
		return nil, err
	}
	targetOc := filepath.Join(targetDir, "opencode.jsonc")
	curOc, ocErr := os.ReadFile(targetOc)
	if ocErr != nil {
		p.writes = append(p.writes, write{dst: targetOc, content: string(oc), mode: 0o644})
	} else if force {
		if string(curOc) != string(oc) {
			p.writes = append(p.writes, write{dst: targetOc, content: string(oc), mode: 0o644})
		}
	} else {
		mergedOc, note := mergeOpencode(string(curOc), string(oc))
		if note != "" {
			p.notes = append(p.notes, note)
		}
		if mergedOc != string(curOc) {
			p.writes = append(p.writes, write{dst: targetOc, content: mergedOc, mode: 0o644})
		}
	}

	// AGENTS.md rule sections refresh between markers; prose outside stays.
	ag, err := os.ReadFile(filepath.Join(templateDir, "AGENTS.md"))
	if err != nil {
		return nil, err
	}
	targetAg := filepath.Join(targetDir, "AGENTS.md")
	curAg, agErr := os.ReadFile(targetAg)
	if agErr != nil {
		p.writes = append(p.writes, write{dst: targetAg, content: string(ag), mode: 0o644})
	} else {
		mergedAg, note := mergeAgents(string(curAg), string(ag))
		if note != "" {
			p.notes = append(p.notes, note)
		}
		if mergedAg != string(curAg) {
			p.writes = append(p.writes, write{dst: targetAg, content: mergedAg, mode: 0o644})
		}
	}

	sort.Slice(p.writes, func(i, j int) bool { return p.writes[i].dst < p.writes[j].dst })
	return p, nil
}

func (p *plan) addFile(src, dst string, mode os.FileMode) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if cur, err := os.ReadFile(dst); err == nil && string(cur) == string(b) {
		return nil
	}
	p.writes = append(p.writes, write{dst: dst, content: string(b), mode: mode})
	return nil
}

// Makefile merging extracts whole target blocks because a sync
// must add missing rules without rewriting recipes the target already owns.
var makeTargets = []string{
	"check-rules",
	"check-commit-msg",
	"add-func-name",
	"generate",
	"swag",
	"check-codegen",
	"install-generators",
	"check-generators",
	"verify",
	"sync-rules",
}

// makeVariables lists the variables that the synced targets and hooks need.
var makeVariables = []string{"HOOKS_PATH", "SWAG_VERSION", "MOQ_VERSION"}

func mergeMakefileTargets(target, template string) (string, []string) {
	var missing []string
	var blocks []string
	for _, name := range makeVariables {
		line := variableLine(template, name)
		if line == "" {
			missing = append(missing, name)
			continue
		}
		if variableLine(target, name) == "" {
			blocks = append(blocks, line+"\n")
		}
	}
	for _, name := range makeTargets {
		block := extractTarget(template, name)
		if block == "" {
			missing = append(missing, name)
			continue
		}
		if !hasTarget(target, name) {
			blocks = append(blocks, block)
		}
	}
	if len(blocks) == 0 {
		return target, missing
	}
	out := strings.TrimRight(target, "\n") + "\n\n# --- synced rules (make sync-rules) ---\n" + strings.Join(blocks, "\n")
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return out, missing
}

func variableLine(makefile, name string) string {
	for _, line := range strings.Split(makefile, "\n") {
		if strings.HasPrefix(line, name+" :=") {
			return line
		}
	}
	return ""
}

func hasTarget(makefile, name string) bool {
	for _, line := range strings.Split(makefile, "\n") {
		if strings.HasPrefix(line, name+":") {
			return true
		}
	}
	return false
}

// extractTarget returns one target block: the `name:` line plus following
// tab-indented recipe lines and comment lines directly above are excluded.
func extractTarget(makefile, name string) string {
	lines := strings.Split(makefile, "\n")
	start := -1
	for i, l := range lines {
		if strings.HasPrefix(l, name+":") {
			start = i
			break
		}
	}
	if start < 0 {
		return ""
	}
	end := start + 1
	for end < len(lines) {
		l := lines[end]
		if strings.HasPrefix(l, "\t") || l == "" {
			end++
			continue
		}
		break
	}
	block := strings.TrimRight(strings.Join(lines[start:end], "\n"), "\n")
	return block + "\n"
}

// opencode merging copies only deny permissions because the
// target's MCP servers and credentials must never be overwritten by a sync.
func mergeOpencode(target, template string) (string, string) {
	need := []string{"internal/mock/*", "api/*", "logs/*"}
	var notes []string
	out := target
	injected := false
	for _, n := range need {
		entry := fmt.Sprintf(`{ "action": "edit", "resource": %q, "effect": "deny" }`, n)
		if !strings.Contains(out, entry) {
			// Append just before the closing ] of the permissions array.
			idx := strings.Index(out, "]")
			if idx < 0 {
				return target, "opencode.jsonc: no permissions array found; add deny rules manually"
			}
			// Comma handling: ensure the previous entry ends with a comma.
			head := strings.TrimRight(out[:idx], " \t\r\n")
			if !strings.HasSuffix(head, "[") && !strings.HasSuffix(head, ",") {
				head += ","
			}
			out = head + "\n    " + entry + "\n  " + out[idx:]
			injected = true
			notes = append(notes, "opencode.jsonc: added deny "+n)
		}
	}
	_ = injected
	if len(notes) == 0 {
		return target, ""
	}
	return out, strings.Join(notes, "; ")
}

// AGENTS.md merging works on markers because the target keeps
// its own project prose; only the marked rule block is replaced.
const (
	agentsStart = "<!-- SYNC-RULES:START -->"
	agentsEnd   = "<!-- SYNC-RULES:END -->"
)

func rulesBlock(agents string) (string, bool) {
	s := strings.Index(agents, agentsStart)
	e := strings.Index(agents, agentsEnd)
	if s < 0 || e < 0 || e < s {
		return "", false
	}
	return agents[s : e+len(agentsEnd)], true
}

func mergeAgents(target, template string) (string, string) {
	block, ok := rulesBlock(template)
	if !ok {
		// No markers in the template: fall back to verbatim (target is new).
		return template, ""
	}
	before, rest, found := strings.Cut(target, agentsStart)
	_, after, closed := strings.Cut(rest, agentsEnd)
	if !found || !closed {
		return dropMarkers(target) + "\n\n" + block + "\n",
			"AGENTS.md: no complete rule block; appended one at end, remove old rules by hand"
	}
	// The reason later blocks are removed is because an old copy of a rule can contradict the new one.
	for {
		head, tail, more := strings.Cut(after, agentsStart)
		_, tail, ended := strings.Cut(tail, agentsEnd)
		if !more || !ended {
			break
		}
		after = strings.TrimRight(head, "\n") + "\n" + strings.TrimLeft(tail, "\n")
	}
	// The reason single markers are removed is because the next sync would pair them with the wrong block.
	return strings.ReplaceAll(before, agentsEnd+"\n", "") + block + strings.TrimRight(dropMarkers(after), "\n") + "\n", ""
}

func dropMarkers(text string) string {
	for _, marker := range []string{agentsStart, agentsEnd} {
		text = strings.ReplaceAll(text, marker+"\n", "")
		text = strings.ReplaceAll(text, marker, "")
	}
	return strings.TrimRight(text, "\n")
}

func activateHooks(dir string) error {
	cmd := exec.Command("git", "-C", dir, "config", "core.hooksPath", ".githooks")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, out)
	}
	return nil
}

func runIn(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

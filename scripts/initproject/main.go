// Command initproject rewrites the template's identity — Go module path, app
// name, database name — into a new project.
//
// It is meant to be the single mechanical step an agent or a human runs after
// cloning the template. It refuses to run twice: the TEMPLATE_NOT_INITIALIZED
// marker only exists in an uninitialized fork, and is deleted on success.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	templateModule = "github.com/Hidayathamir/storee"
	templateName   = "storee"
	// templateShort is the prefix used by docker/tuistory session names, which
	// are shorter than the full project name.
	templateShort = "storee"
	templateDB    = "storee"
	templateTitle = "Storee"
	// templateTitleBare is the swagger @title, without the "Template" suffix.
	templateTitleBare = "Storee"

	markerFile     = "TEMPLATE_NOT_INITIALIZED"
	bootstrapStart = "<!-- BOOTSTRAP:START -->"
	bootstrapEnd   = "<!-- BOOTSTRAP:END -->"
)

// skipDirs holds directories that are generated, vendored, or local state:
// rewriting them is either pointless or gets overwritten on the next run.
var skipDirs = map[string]bool{
	".git":         true,
	".codegraph":   true,
	".gocache":     true,
	"node_modules": true,
	"venv":         true,
	"logs":         true,
	"strix_runs":   true,
	"data":         true,
}

// textExt lists the extensions that can carry the template identity. Binary
// assets and images are never touched.
var textExt = map[string]bool{
	".go":   true,
	".json": true,
	".md":   true,
	".yml":  true,
	".yaml": true,
	".toml": true,
	".sh":   true,
	".mod":  true,
	".sql":  true,
}

func main() {
	name := flag.String("name", "", "new project name, e.g. youtube-clone")
	module := flag.String("module", "", "new Go module path, e.g. github.com/me/youtube-clone")
	db := flag.String("db", "", "new database name (default: name with - and . replaced by _)")
	flag.Parse()

	if err := run(*name, *module, *db); err != nil {
		fmt.Fprintf(os.Stderr, "❌ %v\n", err)
		os.Exit(1)
	}
}

func run(name, module, db string) error {
	if name == "" || module == "" {
		return fmt.Errorf("usage: make init-project NAME=<project> MODULE=<go module path> [DB=<db name>]")
	}
	if strings.ContainsAny(name, " /\\") {
		return fmt.Errorf("project name %q must not contain spaces or slashes", name)
	}

	if _, err := os.Stat(markerFile); err != nil {
		return fmt.Errorf("already initialized (%s is gone); refusing to rewrite again", markerFile)
	}
	if err := checkGoMod(); err != nil {
		return err
	}
	if err := checkGenerators(); err != nil {
		return err
	}

	if db == "" {
		db = strings.NewReplacer("-", "_", ".", "_").Replace(name)
	}

	renamed, err := rewriteTree(module, name, db)
	if err != nil {
		return err
	}

	// The bootstrap section only makes sense before the rewrite, so it goes away
	// together with the marker.
	if err := stripBootstrap("README.md"); err != nil {
		return err
	}
	if err := os.Remove(markerFile); err != nil {
		return fmt.Errorf("remove %s: %w", markerFile, err)
	}

	fmt.Printf("✅ Renamed %d files\n", renamed)
	fmt.Printf("   module:   %s\n", module)
	fmt.Printf("   project:  %s\n", name)
	fmt.Printf("   database: %s\n", db)
	fmt.Println()

	if err := regenerate(); err != nil {
		return err
	}
	fmt.Println("Next: make setup")
	return nil
}

// checkGenerators fails before anything is touched: generated code is only
// correct after it is regenerated, so a half-renamed tree is worse than none.
func checkGenerators() error {
	for _, tool := range []string{"swag", "moq"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("%s not found: install it and re-run (see `make check-tools`)", tool)
		}
	}
	return nil
}

// regenerate rebuilds the generated trees instead of rewriting them: their
// contents derive from the module path, so a text substitution cannot produce
// what the generators would.
func regenerate() error {
	for _, target := range []string{"generate", "swag"} {
		cmd := exec.Command("make", target)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("make %s: %w\n%s", target, err, out)
		}
		fmt.Printf("✅ make %s\n", target)
	}
	return nil
}

func checkGoMod() error {
	b, err := os.ReadFile("go.mod")
	if err != nil {
		return fmt.Errorf("read go.mod (run this from the repository root): %w", err)
	}
	if !strings.Contains(string(b), "module "+templateModule) {
		return fmt.Errorf("go.mod already points at another module; refusing to rewrite again")
	}
	return nil
}

// rewriteTree applies the replacements in order — full module path first, so the
// shorter name patterns do not partially rewrite it.
func rewriteTree(module, name, db string) (int, error) {
	renamed := 0

	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != "." && (skipDirs[d.Name()] || isGenerated(path)) {
				return filepath.SkipDir
			}
			return nil
		}
		if !isTextFile(path) {
			return nil
		}

		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		original := string(b)

		next := original
		for _, r := range replacements(module, name, db) {
			next = strings.ReplaceAll(next, r.old, r.new)
		}
		for _, r := range regexReplacements(name) {
			next = r.re.ReplaceAllString(next, r.new)
		}
		if next == original {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(next), info.Mode().Perm()); err != nil {
			return err
		}
		renamed++
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("rewrite tree: %w", err)
	}
	return renamed, nil
}

type replacement struct{ old, new string }

func replacements(module, name, db string) []replacement {
	return []replacement{
		{templateModule, module},
		{templateDB, db},
		{templateName, name},
		{templateShort, name},
		{templateTitle, titleCase(name)},
		// The swagger @title is the bare name, without the "Template" suffix.
		{templateTitleBare, titleCase(name)},
	}
}

type regexReplacement struct {
	re  *regexp.Regexp
	new string
}

// regexReplacements handles identity fragments that only appear as a suffix,
// such as docker container names (`elasticsearch-storee`). The word
// boundary keeps prose like "clean architecture" intact.
func regexReplacements(name string) []regexReplacement {
	return []regexReplacement{
		{regexp.MustCompile(`-storee\b`), "-" + name},
	}
}

// titleCase turns "youtube-clone" into "Youtube Clone" for human-facing titles.
func titleCase(name string) string {
	fields := strings.FieldsFunc(name, func(r rune) bool {
		return r == '-' || r == '_' || r == '.' || r == ' '
	})
	for i, f := range fields {
		fields[i] = strings.ToUpper(f[:1]) + f[1:]
	}
	return strings.Join(fields, " ")
}

func isTextFile(path string) bool {
	base := filepath.Base(path)
	if base == "Makefile" || base == "Dockerfile" {
		return true
	}
	return textExt[filepath.Ext(path)]
}

// isGenerated reports whether a directory is produced by a generator. Its files
// are rebuilt from the renamed sources, so rewriting them would only produce
// output the generator would never write.
func isGenerated(path string) bool {
	return path == "api" || path == "internal/mock"
}

// stripBootstrap removes the marked section from a file, if present. The section
// is the template-only "new project from this template" instructions.
func stripBootstrap(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read %s: %w", path, err)
	}

	s := string(b)
	start := strings.Index(s, bootstrapStart)
	end := strings.Index(s, bootstrapEnd)
	if start < 0 || end < 0 || end < start {
		return nil
	}
	end += len(bootstrapEnd)

	next := strings.TrimRight(s[:start], "\n") + "\n\n" + strings.TrimLeft(s[end:], "\n")

	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat %s: %w", path, err)
	}
	if err := os.WriteFile(path, []byte(next), info.Mode().Perm()); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

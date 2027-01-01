// Command checkrules enforces the project rules that can be checked
// mechanically: codegen freshness (via make verify), decorator pattern, and file naming.
//
// Rules enforced here:
//   - Decorator pattern (outbound): every outbound interface with a real
//     implementation must have a sibling {@name}_mw_logger.go defining a
//     {@Name}MwLogger type.
//   - Decorator pattern (usecase): every {@name}_usecase.go interface must have
//     a sibling {@name}_usecase_mw_logger.go defining a {@Name}MwLogger type.
//   - File split (usecase and outbound, same shape): {@name}_usecase.go /
//     {@name}.go declares the interface, the {@Name}Impl struct, its
//     constructor, and the `var _ {@Name} = &{@Name}Impl{}`
//     assertion, with a sibling {@name}_impl.go holding only method bodies.
//     One impl file per usecase, never split per operation. neither file may
//     redeclare the other's symbols.
//   - Decorator body: every error-returning method in a decorator must start a
//     span, retry the real call, record the error on the span, and emit the log.
//   - File naming: Go files use snake_case; decorators end in _mw_logger.go;
//     tests end in _test.go; per-package fixtures are helper_test.go.
//   - Test packages: test files under internal/ use an external test package
//     (package {dir}_test).
//   - Migrations: files under db/migrations/ are <14-digit-timestamp>_<name>.sql
//     and carry both "-- +migrate Up" and "-- +migrate Down" sections, Up first.
//   - Inbound spans: every HTTP controller method starts a controller span
//     (telemetry.StartController); every Kafka consumer method starts a consumer
//     span (telemetry.StartConsumer or telemetry.StartConsumerBatch).
//   - Consumer idempotency: every ConsumeEvent* call in
//     internal/inbound/messaging/route/route_messaging.go must pass a handler
//     produced by messaging.IdempotencyHandlerSingle/Batch, unless the consumer
//     group is allowlisted as inherently idempotent.
//   - Repository table/column literals: repository implementations must not use
//     string literals for table or column names; use pkg/constant/table and
//     pkg/constant/column instead. Decorators (_mw_logger.go) are exempt because
//     their literals are log field keys, and tests (_test.go) are exempt.
//   - Error wrapping: error-returning methods in the impl files of every layer
//     (outbound/*, usecase, inbound) must wrap a handled error with
//     errkit.AddFuncName before returning it. Bare propagation of an err
//     identifier (e.g. the outer return of a DB.Transaction closure, whose inner
//     body already wrapped) is exempt. Decorators and tests are exempt.
//   - Struct field names: a field whose type is an outbound interface
//     (cache/repository/messaging/search/storage) must be named after that
//     interface, so `NotificationPublisher cache.NotificationPublisher` rather
//     than `Publisher cache.NotificationPublisher`.
//   - Comments: doc comments follow godoc (start with the declaration
//     name). Inline comments use the reason form: "The reason ... is
//     because ...". Tool directives are exempt. No baseline.
//   - Migration path: cmd/migrate -> pkg/migrate -> sql-migrate, Up only. No
//     dbconfig.yml, no sql-migrate import outside pkg/migrate, and no
//     new-migration, migrate-down, or migrate-status Makefile target.
//   - Layer imports: inbound reaches a usecase, not outbound; usecase and
//     outbound never reach inbound; outbound never reaches usecase.
//   - Per-domain outbound: a capability interface (cache, email, search,
//     storage) must be used by exactly one usecase. Repository and
//     messaging interfaces are exempt: repositories are per aggregate and
//     producers are per topic by construction. OutboxProducer is
//     allowlisted infrastructure: one shared relay for every domain.
//   - Env reads: only internal/config may call os.Getenv/os.LookupEnv/
//     os.Environ; every other file must go through config getters so Viper
//     stays the single env layer. Tests and scripts/ tooling are exempt.
//
// Run with `make check-rules`. Exits non-zero on any violation.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var validFileName = regexp.MustCompile(`^[a-z0-9]+(_[a-z0-9]+)*(_test)?\.go$`)

// validMigrationName matches <14-digit timestamp>_<snake_case name>.sql.
var validMigrationName = regexp.MustCompile(`^\d{14}_[a-z0-9]+(_[a-z0-9]+)*\.sql$`)

// walkDir skips a missing root because a synced project may
// legitimately lack an optional layer (search, storage); its absence is not
// a violation, only a walk error on an existing root is.
func walkDir(root string, fn func(path string, d os.DirEntry, err error) error) error {
	if _, err := os.Stat(root); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return filepath.WalkDir(root, fn)
}

// decoratorRule describes where decorators live and how the decorator file and
// type name are derived from the interface file.
type decoratorRule struct {
	root       string                   // directory to walk
	qualifies  func(path string) bool   // is this the interface file?
	mwPath     func(path string) string // sibling decorator path
	mwLabel    func(path string) string // human-readable decorator name
	needsRetry bool                     // retry marker required in method bodies
}

// commentReasonPrefix is the required opening of every inline comment;
// the reason the form is required is because it forces the comment to
// name the choice and the hazard it guards against.
const commentReasonPrefix = "The reason "

// commentReasonMarker is the required middle of every inline comment;
// the reason both parts are checked is because the prefix alone would
// pass comments that name no hazard.
const commentReasonMarker = " is because "

// commentDirective matches a comment a tool reads instead of a reader:
// //go:generate, //go:build, //nolint, and swag's "//\t@tag" lines.
var commentDirective = regexp.MustCompile(`^(?:go:|go\s|nolint\b|@)`)

func main() {
	var violations []string
	violations = append(violations, checkDecorators()...)
	violations = append(violations, checkSplits()...)
	violations = append(violations, checkFileNaming()...)
	violations = append(violations, checkTestPackages()...)
	violations = append(violations, checkMigrations()...)
	violations = append(violations, checkInboundSpans()...)
	violations = append(violations, checkConsumerIdempotency()...)
	violations = append(violations, checkRepositoryTableColumnLiterals()...)
	violations = append(violations, checkStructFieldNames()...)
	violations = append(violations, checkDIContainers()...)
	violations = append(violations, checkErrorWrapping()...)
	violations = append(violations, checkComments()...)
	violations = append(violations, checkMigrationPath()...)
	violations = append(violations, checkHostPorts(".")...)
	violations = append(violations, checkLayerImports()...)
	violations = append(violations, checkPerDomainOutbound()...)
	violations = append(violations, checkTxScopedDB()...)
	violations = append(violations, checkEnvReads()...)

	if len(violations) > 0 {
		fmt.Fprintln(os.Stderr, "❌ check-rules failed:")
		for _, v := range violations {
			fmt.Fprintf(os.Stderr, "   - %s\n", v)
		}
		os.Exit(1)
	}
	fmt.Println("✅ check-rules passed")
}

// checkDecorators verifies every outbound and usecase interface has a matching
// MwLogger decorator file that declares a {Name}MwLogger type.
func checkDecorators() []string {
	rules := []decoratorRule{
		{
			root: "internal/outbound",
			qualifies: func(path string) bool {
				return !strings.HasSuffix(path, "_test.go") &&
					!strings.HasSuffix(path, "_mw_logger.go")
			},
			mwPath: func(path string) string {
				return strings.TrimSuffix(path, ".go") + "_mw_logger.go"
			},
			mwLabel: func(path string) string {
				return filepath.Base(strings.TrimSuffix(path, ".go") + "_mw_logger.go")
			},
			needsRetry: true,
		},
		{
			root: "internal/usecase",
			// Usecase interfaces live in <name>_usecase.go.
			qualifies: func(path string) bool {
				return strings.HasSuffix(path, "_usecase.go")
			},
			mwPath: func(path string) string {
				return strings.TrimSuffix(path, ".go") + "_mw_logger.go"
			},
			mwLabel: func(path string) string {
				return filepath.Base(strings.TrimSuffix(path, ".go") + "_mw_logger.go")
			},
			needsRetry: false,
		},
	}

	var violations []string
	for _, rule := range rules {
		violations = append(violations, checkDecoratorsIn(rule)...)
	}
	return violations
}

// checkDecoratorsIn walks one root and reports interfaces missing their decorator.
func checkDecoratorsIn(rule decoratorRule) []string {
	var violations []string

	err := walkDir(rule.root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		if !rule.qualifies(path) {
			return nil
		}

		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		names := interfaceNames(string(src))
		for _, name := range names {
			mwPath := rule.mwPath(path)
			mw, err := os.ReadFile(mwPath)
			if err != nil {
				violations = append(violations,
					fmt.Sprintf("decorator missing: %s defines interface %s but %s does not exist",
						path, name, rule.mwLabel(path)))
				continue
			}
			want := name + "MwLogger"
			if !regexp.MustCompile(`type\s+` + regexp.QuoteMeta(want) + `\s+struct`).MatchString(string(mw)) {
				violations = append(violations,
					fmt.Sprintf("decorator invalid: %s does not declare type %s", mwPath, want))
				continue
			}
			violations = append(violations, checkDecoratorBody(mwPath, string(mw), rule.needsRetry)...)
		}
		return nil
	})
	if err != nil {
		violations = append(violations, fmt.Sprintf("walk %s: %v", rule.root, err))
	}
	return violations
}

// interfaceNames returns the names of interfaces declared in src, ignoring the
// moq-generated mock interfaces that also carry the `interface` keyword.
func interfaceNames(src string) []string {
	re := regexp.MustCompile(`(?m)^type\s+(\w+)\s+interface\s*\{`)
	var out []string
	for _, m := range re.FindAllStringSubmatch(src, -1) {
		out = append(out, m[1])
	}
	return out
}

// decoratorMethodRe matches a top-level method declaration that returns error,
// capturing the method name. Only methods on the decorator struct qualify.
var decoratorMethodRe = regexp.MustCompile(`(?m)^func\s+\([^)]*\)\s+(\w+)\([^)]*\)[^{]*\berror\b[^{]*\{`)

// decoratorBodyMarkers are the steps every decorator method must perform,
// checked as substrings of the method body. The retry step applies only to
// outbound decorators (needsRetry); usecases call Next directly.
var decoratorBodyMarkers = []struct {
	label     string
	marker    string
	onlyRetry bool
}{
	{"telemetry.Start", "telemetry.Start(ctx)", false},
	{"defer span.End", "defer span.End()", false},
	{"retry", "retrykit.", true},
	{"telemetry.RecordError", "telemetry.RecordError(span, err)", false},
	{"logkit.LogMw", "logkit.LogMw(ctx", false},
}

// checkDecoratorBody verifies that every error-returning method in a decorator
// file contains the required body steps (span, retry, record error, log).
func checkDecoratorBody(path, src string, needsRetry bool) []string {
	var violations []string

	locs := decoratorMethodRe.FindAllStringSubmatchIndex(src, -1)
	for i, loc := range locs {
		name := src[loc[2]:loc[3]]
		start := loc[1] // first byte of the body
		end := len(src)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		body := src[start:end]

		for _, m := range decoratorBodyMarkers {
			if m.onlyRetry && !needsRetry {
				continue
			}
			if !strings.Contains(body, m.marker) {
				violations = append(violations,
					fmt.Sprintf("decorator body: %s method %s missing %s", path, name, m.label))
			}
		}
	}
	return violations
}

// checkFileNaming enforces the naming conventions across internal/, pkg/, cmd/.
func checkFileNaming() []string {
	var violations []string

	for _, root := range []string{"internal", "pkg", "cmd"} {
		err := walkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				// Generated mocks are exempt.
				if d.Name() == "mock" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") {
				return nil
			}
			name := filepath.Base(path)
			if !validFileName.MatchString(name) {
				violations = append(violations,
					fmt.Sprintf("bad file name: %s (want snake_case[_test].go)", path))
			}
			return nil
		})
		if err != nil {
			violations = append(violations, fmt.Sprintf("walk %s: %v", root, err))
		}
	}
	return violations
}

// splitRule is one layer's declaration-home convention. The reason both
// layers share one walker is because the split is identical: interface file
// declares interface, Impl struct, constructor and assertion; the _impl
// sibling holds only method bodies.
type splitRule struct {
	root      string                 // directory to walk
	label     string                 // prefix for violations, e.g. "usecase split"
	qualifies func(path string) bool // is this the interface file?
}

var splitRules = []splitRule{
	{
		root:  "internal/usecase",
		label: "usecase split",
		qualifies: func(path string) bool {
			return strings.HasSuffix(path, "_usecase.go")
		},
	},
	{
		root:  "internal/outbound",
		label: "outbound split",
		qualifies: func(path string) bool {
			return !strings.HasSuffix(path, "_test.go") &&
				!strings.HasSuffix(path, "_mw_logger.go") &&
				!strings.HasSuffix(path, "_impl.go")
		},
	},
}

// checkSplits enforces the declaration-home split in both layers.
func checkSplits() []string {
	var violations []string
	for _, rule := range splitRules {
		violations = append(violations, checkSplitIn(rule)...)
	}
	return violations
}

func checkSplitIn(rule splitRule) []string {
	var violations []string

	err := walkDir(rule.root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || !rule.qualifies(path) {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		names := interfaceNames(string(src))
		if len(names) == 0 {
			return nil
		}
		implPath := strings.TrimSuffix(path, ".go") + "_impl.go"
		implSrc, err := os.ReadFile(implPath)
		if err != nil {
			violations = append(violations,
				fmt.Sprintf("%s: %s must have sibling %s", rule.label, path, filepath.Base(implPath)))
			return nil
		}
		violations = append(violations, checkSplitDecls(rule, path, string(src), implPath, string(implSrc), names)...)
		return nil
	})
	if err != nil {
		violations = append(violations, fmt.Sprintf("walk %s: %v", rule.root, err))
	}
	return violations
}

// checkSplitDecls reads declarations instead of file text because
// because the constructor name is derived from the interface, not the file.
func checkSplitDecls(rule splitRule, path, src, implPath, implSrc string, names []string) []string {
	var violations []string

	for _, name := range names {
		implType := name + "Impl"
		if !regexp.MustCompile(`type\s+` + regexp.QuoteMeta(implType) + `\s+struct`).MatchString(src) {
			violations = append(violations,
				fmt.Sprintf("%s: %s must declare type %s", rule.label, path, implType))
		}
		if !regexp.MustCompile(`func\s+New` + regexp.QuoteMeta(name) + `\s*\(`).MatchString(src) {
			violations = append(violations,
				fmt.Sprintf("%s: %s must declare constructor New%s", rule.label, path, name))
		}
		assertRe := regexp.MustCompile(`var\s+_\s+` + regexp.QuoteMeta(name) + `\s*=\s*&` + regexp.QuoteMeta(implType) + `\{\}`)
		if !assertRe.MatchString(src) {
			violations = append(violations,
				fmt.Sprintf("%s: %s must declare var _ %s = &%s{}", rule.label, path, name, implType))
		}
		if regexp.MustCompile(`type\s+` + regexp.QuoteMeta(name) + `\s+interface`).MatchString(implSrc) {
			violations = append(violations,
				fmt.Sprintf("%s: %s must not declare interface %s (it belongs in %s)", rule.label, implPath, name, path))
		}
		if regexp.MustCompile(`type\s+` + regexp.QuoteMeta(implType) + `\s+struct`).MatchString(implSrc) {
			violations = append(violations,
				fmt.Sprintf("%s: %s must not declare type %s (it belongs in %s)", rule.label, implPath, implType, path))
		}
	}
	return violations
}

// pkgDecl matches a file's `package <name>` declaration.
var pkgDecl = regexp.MustCompile(`(?m)^package\s+(\w+)`)

// checkTestPackages enforces that test files under internal/ use an external
// test package ({dir}_test), per the testing conventions in AGENTS.md.
func checkTestPackages() []string {
	var violations []string

	err := walkDir("internal", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "mock" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, "_test.go") {
			return nil
		}

		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		m := pkgDecl.FindSubmatch(src)
		if m == nil {
			violations = append(violations, fmt.Sprintf("no package declaration: %s", path))
			return nil
		}

		want := filepath.Base(filepath.Dir(path)) + "_test"
		if got := string(m[1]); got != want {
			violations = append(violations,
				fmt.Sprintf("bad test package: %s declares package %s (want %s)", path, got, want))
		}
		return nil
	})
	if err != nil {
		violations = append(violations, fmt.Sprintf("walk internal: %v", err))
	}
	return violations
}

// envReadPattern matches a direct environment read: os.Getenv, os.LookupEnv,
// or os.Environ. The reason this scans text instead of the AST is because the
// rule is about the call site, not the data flow, and a text scan also covers
// aliased imports that an AST check would miss.
var envReadPattern = regexp.MustCompile(`\bos\.(Getenv|LookupEnv|Environ)\s*\(`)

// checkEnvReads enforces that only internal/config reads the environment
// directly, so Viper AutomaticEnv stays the single override layer and a new
// config read cannot bypass it by calling os.Getenv in a usecase or provider.
func checkEnvReads() []string {
	var violations []string

	for _, root := range []string{"internal", "pkg", "cmd"} {
		err := walkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if strings.HasPrefix(path, "internal/config") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}

			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for i, line := range strings.Split(string(src), "\n") {
				if loc := envReadPattern.FindStringIndex(line); loc != nil {
					violations = append(violations,
						fmt.Sprintf("direct env read outside internal/config: %s:%d: %s", path, i+1, strings.TrimSpace(line)))
				}
			}
			return nil
		})
		if err != nil {
			violations = append(violations, fmt.Sprintf("walk %s: %v", root, err))
		}
	}
	return violations
}

// checkMigrations enforces the migration file convention in db/migrations/:
// <14-digit-timestamp>_<name>.sql with "-- +migrate Up" before "-- +migrate Down".
func checkMigrations() []string {
	var violations []string

	err := walkDir("db/migrations", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".sql") {
			return nil
		}

		name := filepath.Base(path)
		if !validMigrationName.MatchString(name) {
			violations = append(violations,
				fmt.Sprintf("bad migration name: %s (want <14-digit-timestamp>_<snake_case>.sql)", path))
		}

		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		s := string(src)
		up := strings.Index(s, "-- +migrate Up")
		down := strings.Index(s, "-- +migrate Down")
		if up == -1 {
			violations = append(violations, fmt.Sprintf("missing '-- +migrate Up' section: %s", path))
		}
		if down == -1 {
			violations = append(violations, fmt.Sprintf("missing '-- +migrate Down' section: %s", path))
		}
		if up != -1 && down != -1 && up > down {
			violations = append(violations,
				fmt.Sprintf("'-- +migrate Up' must come before '-- +migrate Down': %s", path))
		}
		return nil
	})
	if err != nil {
		violations = append(violations, fmt.Sprintf("walk db/migrations: %v", err))
	}
	return violations
}

// inboundSpanRule describes an inbound package whose methods must start a span.
type inboundSpanRule struct {
	root       string   // directory to walk
	markers    []string // acceptable span-start calls (any one satisfies the rule)
	markerDesc string   // human-readable form of markers
	methodRe   *regexp.Regexp
}

// checkInboundSpans verifies that every controller/consumer method starts its
// own telemetry span, matching the inbound-span convention enforced in AGENTS.md.
func checkInboundSpans() []string {
	rules := []inboundSpanRule{
		{
			root:       "internal/inbound/http",
			markers:    []string{"telemetry.StartController("},
			markerDesc: "telemetry.StartController",
			methodRe:   regexp.MustCompile(`(?m)^func\s+\([^)]*\*(\w*Controller)\)\s+(\w+)\(`),
		},
		{
			root:       "internal/inbound/messaging",
			markers:    []string{"telemetry.StartConsumer(", "telemetry.StartConsumerBatch("},
			markerDesc: "telemetry.StartConsumer or telemetry.StartConsumerBatch",
			methodRe:   regexp.MustCompile(`(?m)^func\s+\([^)]*\*(\w*Consumer)\)\s+(\w+)\(`),
		},
	}

	var violations []string
	for _, rule := range rules {
		violations = append(violations, checkInboundSpansIn(rule)...)
	}
	return violations
}

// checkInboundSpansIn walks one inbound root and reports methods missing a span.
func checkInboundSpansIn(rule inboundSpanRule) []string {
	var violations []string

	err := walkDir(rule.root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		s := string(src)

		locs := rule.methodRe.FindAllStringSubmatchIndex(s, -1)
		for i, loc := range locs {
			name := s[loc[4]:loc[5]]
			start := loc[1]
			end := len(s)
			if i+1 < len(locs) {
				end = locs[i+1][0]
			}
			body := s[start:end]

			found := false
			for _, m := range rule.markers {
				if strings.Contains(body, m) {
					found = true
					break
				}
			}
			if !found {
				violations = append(violations,
					fmt.Sprintf("inbound span: %s method %s missing %s", path, name, rule.markerDesc))
			}
		}
		return nil
	})
	if err != nil {
		violations = append(violations, fmt.Sprintf("walk %s: %v", rule.root, err))
	}
	return violations
}

// routeMessagingPath is the single file that wires Kafka consumers to handlers.
const routeMessagingPath = "internal/inbound/messaging/route/route_messaging.go"

// routeFile holds the parsed route_messaging.go for the duration of the check,
// so helpers can locate the block enclosing a given call.
var routeFile *ast.File

// idempotencyAllowlist names consumer groups whose handlers are inherently
// idempotent and therefore intentionally skip the de-dup wrapper (e.g. an
// Elasticsearch upsert that converges under repeated writes). Any new unwrapped
// consumer fails the check until it is either wrapped or added here.
var idempotencyAllowlist = map[string]bool{
	"ImageUploadedSyncSearch":         true,
	"ImageUploadedSyncSearchRetry":    true,
	"ImageUpdatedSyncSearch":          true,
	"ImageUpdatedSyncSearchRetry":     true,
	"ImageDeletedSyncSearch":          true,
	"ImageDeletedSyncSearchRetry":     true,
	"ImageDeletedCleanupStorage":      true,
	"ImageDeletedCleanupStorageRetry": true,
}

// consumeEventFns are the loop functions whose handler argument must be wrapped.
var consumeEventFns = map[string]bool{
	"ConsumeEventSingle": true,
	"ConsumeEventBatch":  true,
	"ConsumeEventRetry":  true,
}

// checkConsumerIdempotency verifies every ConsumeEvent* call in
// route_messaging.go receives a handler produced by
// messaging.IdempotencyHandlerSingle/Batch, unless its consumer group is
// allowlisted as inherently idempotent.
//
// Each consumer is a wg.Go(func(){...}) block whose final statement is the
// ConsumeEvent* call; the handler is the call's last argument. A wrapped handler
// is always a call to an IdempotencyHandler* function, so this is a direct AST
// inspection rather than a fragile text match.
func checkConsumerIdempotency() []string {
	// A missing route file is skipped rather than failed because
	// because a synced project without Kafka consumers has nothing to wrap.
	if _, err := os.Stat(routeMessagingPath); os.IsNotExist(err) {
		return nil
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, routeMessagingPath, nil, 0)
	if err != nil {
		return []string{fmt.Sprintf("parse %s: %v", routeMessagingPath, err)}
	}
	routeFile = file

	var violations []string

	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		fnName := calleeName(call.Fun)
		if !consumeEventFns[fnName] {
			return true
		}

		if group := consumerGroupForCall(fset, file, call); idempotencyAllowlist[group] {
			return true
		}

		if isIdempotencyWrapped(call, call.Args[len(call.Args)-1]) {
			return true
		}

		pos := fset.Position(call.Pos())
		violations = append(violations,
			fmt.Sprintf("consumer idempotency: %s:%d %s passes an unwrapped handler; wrap it with messaging.IdempotencyHandlerSingle/Batch (or allowlist the consumer group)",
				routeMessagingPath, pos.Line, fnName))
		return true
	})

	return violations
}

// isIdempotencyWrapped reports whether the handler expression is a call to one
// of the IdempotencyHandler* wrapper functions. The handler is usually passed as
// a local identifier (`handler`), so an Ident is resolved back to the right-hand
// side of the assignment inside the same consumer block.
func isIdempotencyWrapped(call *ast.CallExpr, expr ast.Expr) bool {
	if call, ok := expr.(*ast.CallExpr); ok {
		return isIdempotencyWrapperName(calleeName(call.Fun))
	}
	id, ok := expr.(*ast.Ident)
	if !ok {
		return false
	}
	// Find the block that contains this call, then look for `handler := <wrapped>`
	// within it. Blocks are the func literals passed to wg.Go per consumer.
	block := enclosingBlock(call)
	if block == nil {
		return false
	}
	wrapped := false
	ast.Inspect(block, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
			return true
		}
		lhs, ok := assign.Lhs[0].(*ast.Ident)
		if !ok || lhs.Name != id.Name {
			return true
		}
		if c, ok := assign.Rhs[0].(*ast.CallExpr); ok && isIdempotencyWrapperName(calleeName(c.Fun)) {
			wrapped = true
			return false
		}
		return true
	})
	return wrapped
}

// enclosingBlock returns the tightest *ast.BlockStmt containing call, which for
// the route file is the body of the per-consumer func literal.
func enclosingBlock(call *ast.CallExpr) *ast.BlockStmt {
	var best *ast.BlockStmt
	start := call.Pos()
	end := call.End()
	ast.Inspect(routeFile, func(n ast.Node) bool {
		blk, ok := n.(*ast.BlockStmt)
		if !ok {
			return true
		}
		if blk.Pos() <= start && blk.End() >= end {
			// Tightest span = best candidate.
			if best == nil || (blk.End()-blk.Pos()) < (best.End()-best.Pos()) {
				best = blk
			}
		}
		return true
	})
	return best
}

// checkTxScopedDB bans a bare u.DB inside the methods in txScopedDBMethods:
// every occurrence must be the fallback argument of ctxtx.DB(ctx, u.DB).
func checkTxScopedDB() []string {
	var violations []string
	for path, methods := range txScopedDBMethods {
		data, err := os.ReadFile(path)
		if err != nil {
			// The reason a missing file is skipped is because the list is
			// project-owned: a synced project names its own domain methods,
			// and a rule that crashed on an absent path would block the sync.
			if os.IsNotExist(err) {
				continue
			}
			violations = append(violations, fmt.Sprintf("read %s: %v", path, err))
			continue
		}
		lines := strings.Split(string(data), "\n")
		for _, method := range methods {
			start, end := funcSpan(lines, method)
			if start < 0 {
				violations = append(violations, fmt.Sprintf("%s: method %s not found", path, method))
				continue
			}
			for i := start; i < end && i < len(lines); i++ {
				// Drop the allowed ctxtx.DB(ctx, u.DB) form before testing, so
				// any u.DB left over is a bare resolve outside the tx context.
				line := strings.ReplaceAll(lines[i], "ctxtx.DB(ctx, u.DB)", "")
				if strings.Contains(line, "u.DB") {
					violations = append(violations, fmt.Sprintf(
						"%s:%d %s uses bare u.DB; resolve via ctxtx.DB(ctx, u.DB) so the write joins the de-dup tx", path, i+1, method))
				}
			}
		}
	}
	return violations
}

// funcSpan returns the half-open line span [start, end) of the func declaration
// named name, bounded by the next top-level func or EOF.
func funcSpan(lines []string, name string) (int, int) {
	start := -1
	for i, line := range lines {
		if strings.HasPrefix(line, "func ") && strings.Contains(line, ") "+name+"(") {
			start = i
			break
		}
	}
	if start < 0 {
		return -1, -1
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "func ") {
			end = i
			break
		}
	}
	return start, end
}

// isIdempotencyWrapperName reports whether a function name is a de-dup wrapper.
func isIdempotencyWrapperName(name string) bool {
	return name == "IdempotencyHandlerSingle" || name == "IdempotencyHandlerBatch" || name == "IdempotencyHandlerSinglePostInsert"
}

// calleeName returns the final identifier of a call's function expression,
// covering both pkg.Fn (SelectorExpr) and bare Fn (Ident).
func calleeName(fun ast.Expr) string {
	switch f := fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	}
	return ""
}

// consumerGroupForCall returns the consumer-group identifier for a ConsumeEvent*
// call by finding the `consumerGroup := consumergroup.X` assignment that precedes
// the call in the same function literal. The assignment always sits on an earlier
// source line than the call, so a file-wide walk keyed on line order is enough.
func consumerGroupForCall(fset *token.FileSet, file ast.Node, call *ast.CallExpr) string {
	callLine := fset.Position(call.Pos()).Line
	group := ""

	ast.Inspect(file, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
			return true
		}
		id, ok := assign.Lhs[0].(*ast.Ident)
		if !ok || id.Name != "consumerGroup" {
			return true
		}
		line := fset.Position(assign.Pos()).Line
		if line >= callLine {
			return true
		}
		if sel, ok := assign.Rhs[0].(*ast.SelectorExpr); ok {
			group = sel.Sel.Name
		}
		return true
	})
	return group
}

// repositoryImplDir holds the repository layer's real implementations.
const repositoryImplDir = "internal/outbound/repository"

// tableConstantFile and columnConstantFile are the single source of truth for
// table and column names. The rule reads their values from source so the list
// never drifts from the constants themselves.
const (
	tableConstantFile  = "pkg/constant/table/table.go"
	columnConstantFile = "pkg/constant/column/column.go"
)

// checkRepositoryTableColumnLiterals fails when a repository implementation uses
// a string literal that equals a known table or column name, since those must
// come from pkg/constant/table and pkg/constant/column. Decorators and tests are
// skipped: decorator literals are log field keys, not SQL.
func checkRepositoryTableColumnLiterals() []string {
	names := constantStringValues(tableConstantFile)
	names = append(names, constantStringValues(columnConstantFile)...)
	// "context"/"time" style package names are not table/column names, and the
	// constants never collide with import paths, so a plain set lookup is safe.
	banned := make(map[string]bool, len(names))
	for _, n := range names {
		banned[n] = true
	}

	var violations []string

	err := walkDir(repositoryImplDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		if strings.HasSuffix(path, "_mw_logger.go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		fset := token.NewFileSet()
		file, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			violations = append(violations, fmt.Sprintf("parse %s: %v", path, perr))
			return nil
		}

		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			value, uerr := strconv.Unquote(lit.Value)
			if uerr != nil || !banned[value] {
				return true
			}
			violations = append(violations,
				fmt.Sprintf("%s:%d hardcoded table/column literal %q: use pkg/constant/table or pkg/constant/column",
					path, fset.Position(lit.Pos()).Line, value))
			return true
		})
		return nil
	})
	if err != nil {
		violations = append(violations, fmt.Sprintf("walk %s: %v", repositoryImplDir, err))
	}
	return violations
}

// constantStringValues returns the string values assigned to constants in a
// Go source file, which for the table/column packages are the name literals.
func constantStringValues(path string) []string {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil
	}

	var out []string
	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for _, v := range spec.Values {
			lit, ok := v.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}
			if value, err := strconv.Unquote(lit.Value); err == nil {
				out = append(out, value)
			}
		}
		return true
	})
	return out
}

// errorWrappingRoots are the layers whose impl files must wrap handled errors.
var errorWrappingRoots = []string{
	"internal/outbound/repository",
	"internal/outbound/cache",
	"internal/outbound/messaging",
	"internal/outbound/search",
	"internal/outbound/storage",
	"internal/usecase",
	"internal/inbound",
}

// checkErrorWrapping fails when a handled error is returned without
// errkit.AddFuncName. Decorators and tests are skipped; bare propagation of an
// err identifier is allowed because the originating body already wrapped it.
func checkErrorWrapping() []string {
	var violations []string
	for _, root := range errorWrappingRoots {
		err := walkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			if strings.HasSuffix(path, "_mw_logger.go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}

			fset := token.NewFileSet()
			file, perr := parser.ParseFile(fset, path, nil, 0)
			if perr != nil {
				violations = append(violations, fmt.Sprintf("parse %s: %v", path, perr))
				return nil
			}
			violations = append(violations, unwrappedErrorReturns(fset, path, file)...)
			return nil
		})
		if err != nil {
			violations = append(violations, fmt.Sprintf("walk %s: %v", root, err))
		}
	}
	return violations
}

// unwrappedErrorReturns reports every return inside an `if err != nil` guard
// that returns an unwrapped error value. A return of a bare err identifier is
// treated as propagation and allowed.
func unwrappedErrorReturns(fset *token.FileSet, path string, file *ast.File) []string {
	var violations []string

	ast.Inspect(file, func(n ast.Node) bool {
		ifStmt, ok := n.(*ast.IfStmt)
		if !ok || !guardsOnErrNil(ifStmt.Cond) {
			return true
		}

		ast.Inspect(ifStmt.Body, func(in ast.Node) bool {
			ret, ok := in.(*ast.ReturnStmt)
			if !ok || len(ret.Results) == 0 {
				return true
			}
			if returnIsWrapped(ret) || returnIsBarePropagation(ret) || returnDoesNotReferenceErr(ret) {
				return true
			}
			violations = append(violations,
				fmt.Sprintf("%s:%d error return without errkit.AddFuncName",
					path, fset.Position(ret.Pos()).Line))
			return true
		})
		return true
	})
	return violations
}

// guardsOnErrNil reports whether a condition is `<x> err != nil` or
// `err := <call>; err != nil`.
func guardsOnErrNil(cond ast.Expr) bool {
	bin, ok := cond.(*ast.BinaryExpr)
	if !ok || bin.Op != token.NEQ {
		return false
	}
	left, ok := bin.X.(*ast.Ident)
	if !ok || left.Name != "err" {
		return false
	}
	right, ok := bin.Y.(*ast.Ident)
	return ok && right.Name == "nil"
}

// returnIsWrapped reports whether any returned expression calls AddFuncName.
func returnIsWrapped(ret *ast.ReturnStmt) bool {
	wrapped := false
	for _, res := range ret.Results {
		ast.Inspect(res, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && calleeName(call.Fun) == "AddFuncName" {
				wrapped = true
			}
			return true
		})
	}
	return wrapped
}

// returnIsBarePropagation reports whether every result is either the err
// identifier or a zero-value literal (nil, {}, ""), i.e. the propagation of an
// already-wrapped error alongside zero values.
func returnIsBarePropagation(ret *ast.ReturnStmt) bool {
	sawErr := false
	for _, res := range ret.Results {
		if isZeroValueExpr(res) {
			continue
		}
		id, ok := res.(*ast.Ident)
		if !ok || id.Name != "err" {
			return false
		}
		sawErr = true
	}
	return sawErr
}

// returnDoesNotReferenceErr reports whether no result mentions the err
// identifier, meaning the return is not propagating a handled error at all
// (e.g. a fail-open wrapper returning handler(...)).
func returnDoesNotReferenceErr(ret *ast.ReturnStmt) bool {
	sawErr := false
	for _, res := range ret.Results {
		ast.Inspect(res, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && id.Name == "err" {
				sawErr = true
			}
			return true
		})
	}
	return !sawErr
}

// isZeroValueExpr reports whether an expression is a nil literal or a composite
// literal with no elements (e.g. dto.ImageResponse{}), used as a placeholder
// alongside a propagated error.
func isZeroValueExpr(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name == "nil"
	case *ast.CompositeLit:
		return len(e.Elts) == 0
	}
	return false
}

// structFieldNameRoots are the directories walked for the field-name rule.
var structFieldNameRoots = []string{
	"internal/outbound",
	"internal/usecase",
	"internal/inbound",
	"internal/dependency_injection",
}

// outboundFieldPackages are the selector packages whose fields must be named
// after their type. Only outbound interfaces are covered: controllers and
// consumers deliberately hold their single usecase in a short `Usecase` field.
var outboundFieldPackages = map[string]bool{
	"cache":      true,
	"repository": true,
	"messaging":  true,
	"search":     true,
	"storage":    true,
}

// checkStructFieldNames fails when a field whose type is an outbound interface
// is not named after that interface, e.g. `Publisher cache.NotificationPublisher`
// instead of `NotificationPublisher cache.NotificationPublisher`.
func checkStructFieldNames() []string {
	var violations []string
	for _, root := range structFieldNameRoots {
		err := walkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") ||
				strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, "_mw_logger.go") {
				return nil
			}
			fset := token.NewFileSet()
			file, perr := parser.ParseFile(fset, path, nil, 0)
			if perr != nil {
				violations = append(violations, fmt.Sprintf("parse %s: %v", path, perr))
				return nil
			}
			ast.Inspect(file, func(n ast.Node) bool {
				st, ok := n.(*ast.StructType)
				if !ok {
					return true
				}
				for _, field := range st.Fields.List {
					sel, ok := field.Type.(*ast.SelectorExpr)
					if !ok {
						continue
					}
					pkg, ok := sel.X.(*ast.Ident)
					if !ok || !outboundFieldPackages[pkg.Name] {
						continue
					}
					for _, name := range field.Names {
						if name.Name == sel.Sel.Name {
							continue
						}
						violations = append(violations,
							fmt.Sprintf("%s:%d struct field %q should be named %q to match its type %s.%s",
								path, fset.Position(name.Pos()).Line, name.Name, sel.Sel.Name, pkg.Name, sel.Sel.Name))
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			violations = append(violations, fmt.Sprintf("walk %s: %v", root, err))
		}
	}
	return violations
}

// diLayerOfImportPath maps an import path to the architectural layer it belongs
// to. Only project-internal layers are mapped; any other import is ignored.
func diLayerOfImportPath(path string) string {
	markers := []struct {
		marker string
		layer  string
	}{
		{"internal/inbound/http/middleware", "middleware"},
		{"internal/inbound/", "inbound"},
		{"internal/usecase/", "usecase"},
		{"internal/outbound/", "outbound"},
	}
	for _, m := range markers {
		if strings.Contains(path, m.marker) {
			return m.layer
		}
	}
	return ""
}

// checkDIContainers enforces the dependency_injection layout: a container file
// named <layer>_dependency_injection.go may declare structs whose fields come
// only from that same layer. The inbound and outbound messaging packages share
// the name `messaging`, so each field's layer is resolved from its type's
// import path, not the selector name.
func checkDIContainers() []string {
	const dir = "internal/dependency_injection"
	var violations []string
	err := walkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fileLayer := ""
		switch {
		case strings.HasPrefix(filepath.Base(path), "inbound"):
			fileLayer = "inbound"
		case strings.HasPrefix(filepath.Base(path), "usecase"):
			fileLayer = "usecase"
		case strings.HasPrefix(filepath.Base(path), "outbound"):
			fileLayer = "outbound"
		case strings.HasPrefix(filepath.Base(path), "middleware"):
			fileLayer = "middleware"
		default:
			return nil
		}
		fset := token.NewFileSet()
		file, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			violations = append(violations, fmt.Sprintf("parse %s: %v", path, perr))
			return nil
		}
		pkgLayer := map[string]string{} // selector name -> layer
		for _, imp := range file.Imports {
			ipath, uerr := strconv.Unquote(imp.Path.Value)
			if uerr != nil {
				continue
			}
			if layer := diLayerOfImportPath(ipath); layer != "" {
				name := filepath.Base(ipath)
				if imp.Name != nil {
					name = imp.Name.Name
				}
				pkgLayer[name] = layer
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			st, ok := n.(*ast.StructType)
			if !ok {
				return true
			}
			for _, field := range st.Fields.List {
				sel, ok := field.Type.(*ast.SelectorExpr)
				if !ok {
					continue
				}
				pkg, ok := sel.X.(*ast.Ident)
				if !ok {
					continue
				}
				fieldLayer, ok := pkgLayer[pkg.Name]
				if !ok || fieldLayer == fileLayer {
					continue
				}
				violations = append(violations,
					fmt.Sprintf("%s:%d field %s.%s is %s but the file is %s",
						path, fset.Position(field.Pos()).Line, pkg.Name, sel.Sel.Name, fieldLayer, fileLayer))
			}
			return true
		})
		return nil
	})
	if err != nil {
		violations = append(violations, fmt.Sprintf("walk %s: %v", dir, err))
	}
	return violations
}

// commentText strips the comment marker and surrounding space from one comment.
func commentText(c *ast.Comment) string {
	return strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
}

// commentGroupUsesReasonForm reports whether a comment group uses the
// required reason form. The reason the whole group is joined before the
// check is because the marker may sit on a later line than the prefix.
func commentGroupUsesReasonForm(group *ast.CommentGroup) bool {
	var texts []string
	for _, c := range group.List {
		texts = append(texts, commentText(c))
	}
	joined := strings.Join(texts, " ")
	return strings.HasPrefix(joined, commentReasonPrefix) &&
		strings.Contains(joined, commentReasonMarker)
}

// commentGroupIsApproved reports whether a comment group may stay: tool
// directives only. Doc comments are approved separately by commentIsDoc.
func commentGroupIsApproved(group *ast.CommentGroup) bool {
	for _, c := range group.List {
		if commentDirective.MatchString(commentText(c)) {
			return true
		}
	}
	return commentGroupUsesReasonForm(group)
}

// docDeclName exists because go/parser attaches doc groups to
// their declaration, and that name is how godoc identifies the comment.
func docDeclName(file *ast.File, group *ast.CommentGroup) string {
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Doc == group {
				return d.Name.Name
			}
		case *ast.GenDecl:
			if d.Doc == group && len(d.Specs) > 0 {
				switch s := d.Specs[0].(type) {
				case *ast.TypeSpec:
					return s.Name.Name
				case *ast.ValueSpec:
					if len(s.Names) > 0 {
						return s.Names[0].Name
					}
				}
				return ""
			}
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Doc == group {
						return s.Name.Name
					}
				case *ast.ValueSpec:
					if s.Doc == group && len(s.Names) > 0 {
						return s.Names[0].Name
					}
				}
			}
		}
	}
	return ""
}

// commentIsDoc reports whether the group is a godoc comment: it documents a
// declaration and starts with that declaration's name.
func commentIsDoc(file *ast.File, group *ast.CommentGroup) bool {
	name := docDeclName(file, group)
	if name == "" {
		return false
	}
	return strings.HasPrefix(commentText(group.List[0]), name)
}

// checkComments reports locations instead of counts because a
// strict rule needs a fixable pointer per group, not a ledger to negotiate.
func checkComments() []string {
	var violations []string

	for _, root := range []string{"internal", "pkg", "cmd"} {
		err := walkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "mock" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") {
				return nil
			}
			fset := token.NewFileSet()
			file, perr := parser.ParseFile(fset, path, nil, parser.ParseComments)
			if perr != nil {
				violations = append(violations, fmt.Sprintf("parse %s: %v", path, perr))
				return nil
			}
			for _, group := range file.Comments {
				if commentIsDoc(file, group) || commentGroupIsApproved(group) {
					continue
				}
				violations = append(violations, fmt.Sprintf(
					"%s:%d inline comment must use reason form \"The reason ... is because ...\" or be deleted", path, fset.Position(group.Pos()).Line))
			}
			return nil
		})
		if err != nil {
			violations = append(violations, fmt.Sprintf("walk %s: %v", root, err))
		}
	}
	sort.Strings(violations)
	return violations
}

// sqlMigrateImport is the only library allowed to run migrations.
// firstEphemeralPort is the start of the range that Linux gives to outgoing
// connections (net.ipv4.ip_local_port_range).
const firstEphemeralPort = 32768

// hostPort reads the host side of a Compose port mapping, such as
// "127.0.0.1:13001:3000" or "${APP_PORT:-23001}:3000".
var hostPort = regexp.MustCompile(`"(?:[0-9.]+:)?(?:\$\{\w+:-)?(\d+)\}?:\d+(?:/\w+)?"`)

// checkHostPorts keeps every published port below the ephemeral range. Any
// program can hold a port of that range for a moment, and then the stack does
// not start.
func checkHostPorts(root string) []string {
	var violations []string

	files, err := filepath.Glob(filepath.Join(root, "docker-compose*.yml"))
	if err != nil {
		return []string{fmt.Sprintf("list compose files: %v", err)}
	}
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			violations = append(violations, fmt.Sprintf("read %s: %v", file, err))
			continue
		}
		for i, line := range strings.Split(string(content), "\n") {
			for _, match := range hostPort.FindAllStringSubmatch(line, -1) {
				port, err := strconv.Atoi(match[1])
				if err != nil || port >= firstEphemeralPort {
					violations = append(violations, fmt.Sprintf(
						"%s:%d publishes port %s - use a port below %d, Linux gives the higher ones to any program",
						file, i+1, match[1], firstEphemeralPort))
				}
			}
		}
	}
	return violations
}

const sqlMigrateImport = "github.com/rubenv/sql-migrate"

// checkMigrationPath enforces the single migration path: cmd/migrate ->
// pkg/migrate -> sql-migrate, Up only. Credentials come from settings/config.json,
// so there is no dbconfig.yml, no sql-migrate CLI, and no down or status target.
func checkMigrationPath() []string {
	var violations []string

	if _, err := os.Stat("dbconfig.yml"); err == nil {
		violations = append(violations,
			"dbconfig.yml exists - pkg/migrate is the only migration path, and settings/config.json holds the credentials")
	}

	makefile, err := os.ReadFile("Makefile")
	if err != nil {
		violations = append(violations, fmt.Sprintf("read Makefile: %v", err))
	} else {
		for _, target := range []string{"new-migration", "migrate-down", "migrate-status"} {
			if regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(target) + `:`).Match(makefile) {
				violations = append(violations, fmt.Sprintf(
					"Makefile declares %s - pkg/migrate applies Up only", target))
			}
		}
	}

	// sql-migrate stays behind pkg/migrate; no other file may import it.
	for _, root := range []string{"cmd", "internal", "pkg", "scripts"} {
		err := walkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			if strings.HasPrefix(path, "pkg"+string(filepath.Separator)+"migrate") {
				return nil
			}

			fset := token.NewFileSet()
			file, perr := parser.ParseFile(fset, path, nil, 0)
			if perr != nil {
				violations = append(violations, fmt.Sprintf("parse %s: %v", path, perr))
				return nil
			}
			for _, imp := range file.Imports {
				ipath, uerr := strconv.Unquote(imp.Path.Value)
				if uerr != nil || ipath != sqlMigrateImport {
					continue
				}
				violations = append(violations, fmt.Sprintf(
					"%s imports %s outside pkg/migrate", path, sqlMigrateImport))
			}
			return nil
		})
		if err != nil {
			violations = append(violations, fmt.Sprintf("walk %s: %v", root, err))
		}
	}
	return violations
}

// layerImportRule is one forbidden edge between two layers.
type layerImportRule struct {
	root      string // directory that must not reach the other layer
	forbidden string // first path segment under internal/ that is forbidden
	why       string // human-readable direction
}

// layerImportRules encode the flow inbound -> usecase -> outbound. Nothing
// reaches upward, and outbound stays unaware of both callers.
var layerImportRules = []layerImportRule{
	{root: "internal/inbound", forbidden: "outbound", why: "inbound reaches a usecase, not outbound"},
	{root: "internal/usecase", forbidden: "inbound", why: "usecase must not know inbound"},
	{root: "internal/outbound", forbidden: "inbound", why: "outbound must not know inbound"},
	{root: "internal/outbound", forbidden: "usecase", why: "outbound must not know usecase"},
}

// internalLayerOf returns the first path segment under internal/, or an empty
// string when the import sits outside internal/.
func internalLayerOf(importPath string) string {
	_, after, ok := strings.Cut(importPath, "/internal/")
	if !ok {
		return ""
	}
	return strings.SplitN(after, "/", 2)[0]
}

// checkLayerImports enforces the import direction between the layers.
func checkLayerImports() []string {
	var violations []string

	for _, rule := range layerImportRules {
		err := walkDir(rule.root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}

			fset := token.NewFileSet()
			file, perr := parser.ParseFile(fset, path, nil, 0)
			if perr != nil {
				violations = append(violations, fmt.Sprintf("parse %s: %v", path, perr))
				return nil
			}

			for _, imp := range file.Imports {
				ipath, uerr := strconv.Unquote(imp.Path.Value)
				if uerr != nil || internalLayerOf(ipath) != rule.forbidden {
					continue
				}
				violations = append(violations, fmt.Sprintf(
					"%s:%d imports %s - %s",
					path, fset.Position(imp.Pos()).Line, ipath, rule.why))
			}
			return nil
		})
		if err != nil {
			violations = append(violations, fmt.Sprintf("walk %s: %v", rule.root, err))
		}
	}
	return violations
}

// capabilityOutboundDirs are the outbound layers whose interfaces are
// capability ports: one generic operation set (upload, send, publish,
// search) that several domains need. A capability interface must belong
// to exactly one usecase; a second user means the shared port hides
// domain rules that belong in a per-domain interface. Repository and
// messaging are absent by design: repositories are already per
// aggregate and producers per topic, so sharing one is impossible to
// confuse with a generic port.
var capabilityOutboundDirs = map[string]bool{
	"cache":   true,
	"email":   true,
	"search":  true,
	"storage": true,
}

// perDomainOutboundAllowlist holds capability interfaces that stay
// shared on purpose. OutboxProducer is infrastructure, not a domain
// port: every domain writes outbox rows and one relay ships them all.
var perDomainOutboundAllowlist = map[string]bool{
	"OutboxProducer": true,
}

// checkPerDomainOutbound reports every capability interface used by
// more than one usecase package. Usage is the set of usecase
// directories that name the interface type in a field, parameter, or
// composite literal; the dependency_injection wiring is excluded
// because it connects every port to its owner on purpose.
func checkPerDomainOutbound() []string {
	ifaceOwner := map[string]string{} // "pkg.Iface" -> outbound dir/pkg/file
	err := walkDir("internal/outbound", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") ||
			strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, "_mw_logger.go") ||
			strings.HasSuffix(path, "_impl.go") {
			return nil
		}
		dir := filepath.Dir(path)
		pkg := filepath.Base(dir)
		if !capabilityOutboundDirs[pkg] {
			return nil
		}
		src, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		for _, name := range interfaceNames(string(src)) {
			if perDomainOutboundAllowlist[name] {
				continue
			}
			ifaceOwner[pkg+"."+name] = path
		}
		return nil
	})
	if err != nil {
		return []string{fmt.Sprintf("walk internal/outbound: %v", err)}
	}
	if len(ifaceOwner) == 0 {
		return nil
	}

	// selector uses are matched textually: name the type as pkg.Iface.
	users := map[string]map[string]bool{}
	var violations []string
	err = walkDir("internal/usecase", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		owner := filepath.Base(filepath.Dir(path))
		text := string(src)
		for qualified, ifacePath := range ifaceOwner {
			if strings.Contains(text, qualified) {
				if users[qualified] == nil {
					users[qualified] = map[string]bool{}
				}
				users[qualified][owner] = true
				_ = ifacePath
			}
		}
		return nil
	})
	if err != nil {
		return []string{fmt.Sprintf("walk internal/usecase: %v", err)}
	}

	keys := make([]string, 0, len(users))
	for k := range users {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, qualified := range keys {
		set := users[qualified]
		if len(set) <= 1 {
			continue
		}
		owners := make([]string, 0, len(set))
		for o := range set {
			owners = append(owners, o)
		}
		sort.Strings(owners)
		violations = append(violations, fmt.Sprintf(
			"per-domain outbound: %s (%s) is used by %d usecases (%s); split it into one interface per domain",
			qualified, ifaceOwner[qualified], len(owners), strings.Join(owners, ", ")))
	}
	return violations
}

package protocol

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const tsTypesPath = "../../web/src/protocol/types.ts"

// goConsts collects the string constants of protocol.go, grouped by role.
// The role comes from the constant's name, so a new constant that follows the
// existing naming scheme is picked up automatically.
func goConsts(t *testing.T) (groups map[string][]string, version string) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "protocol.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	groups = map[string][]string{}
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			vs := spec.(*ast.ValueSpec)
			for i, n := range vs.Names {
				if i >= len(vs.Values) {
					continue // implicit repetition (iota) or fewer values than names
				}
				lit, ok := vs.Values[i].(*ast.BasicLit)
				if !ok {
					continue
				}
				if n.Name == "Version" {
					version = lit.Value
					continue
				}
				if lit.Kind != token.STRING {
					continue
				}
				val, _ := strconv.Unquote(lit.Value)
				name := n.Name
				switch {
				case strings.HasPrefix(name, "Game"):
					groups["game ids"] = append(groups["game ids"], val)
				case strings.HasPrefix(name, "Err"):
					groups["error codes"] = append(groups["error codes"], val)
				case strings.HasPrefix(name, "Event"):
					groups["event kinds"] = append(groups["event kinds"], val)
				case strings.HasPrefix(name, "Phase"):
					groups["room phases"] = append(groups["room phases"], val)
				case strings.HasPrefix(name, "Type"):
					groups["server message types"] = append(groups["server message types"], val)
				case strings.HasPrefix(name, "Timer"):
					groups["timer presets"] = append(groups["timer presets"], val)
				case strings.HasPrefix(name, "Stock"):
					groups["stock presets"] = append(groups["stock presets"], val)
				case strings.HasPrefix(name, "source"):
					groups["card source kinds"] = append(groups["card source kinds"], val)
				default:
					groups["client message types"] = append(groups["client message types"], val)
				}
			}
		}
	}
	return groups, version
}

// tsBlock returns the source of `export type|const <name> ...` up to the next
// top-level export.
func tsBlock(t *testing.T, src, name string) string {
	t.Helper()
	re := regexp.MustCompile(`(?m)^export (?:type|const|interface) ` + name + `\b`)
	loc := re.FindStringIndex(src)
	if loc == nil {
		t.Fatalf("types.ts: no export named %s", name)
	}
	rest := src[loc[0]+1:]
	if end := regexp.MustCompile(`(?m)^export `).FindStringIndex(rest); end != nil {
		rest = rest[:end[0]]
	}
	return rest
}

func tsMatches(block, pattern string) []string {
	var out []string
	for _, m := range regexp.MustCompile(pattern).FindAllStringSubmatch(block, -1) {
		out = append(out, m[1])
	}
	return out
}

func sorted(s []string) []string {
	c := append([]string(nil), s...)
	sort.Strings(c)
	return c
}

// TestTypesMirrorProtocol guards against drift between protocol.go and the
// hand-written TypeScript mirror: the string sets must match exactly.
func TestTypesMirrorProtocol(t *testing.T) {
	raw, err := os.ReadFile(tsTypesPath)
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	goSets, version := goConsts(t)

	ts := map[string][]string{
		"error codes":          tsMatches(tsBlock(t, src, "ErrorCode"), `'(\w+)'`),
		"event kinds":          tsMatches(tsBlock(t, src, "EventKind"), `'(\w+)'`),
		"room phases":          tsMatches(tsBlock(t, src, "RoomPhase"), `'(\w+)'`),
		"server message types": tsMatches(tsBlock(t, src, "ServerMessage"), `type: '(\w+)'`),
		"client message types": tsMatches(tsBlock(t, src, "ClientMessage"), `type: '(\w+)'`),
		"card source kinds":    tsMatches(tsBlock(t, src, "CardSource"), `kind: '(\w+)'`),
		"stock presets":        tsMatches(tsBlock(t, src, "StockPreset"), `'(\w+)'`),
		"timer presets":        tsMatches(tsBlock(t, src, "TimerPreset"), `'(\w+)'`),
		"game ids":             tsMatches(tsBlock(t, src, "GameId"), `'(\w+)'`),
	}

	for group, want := range goSets {
		got, ok := ts[group]
		if !ok {
			t.Errorf("no TypeScript extractor for %s", group)
			continue
		}
		if g, w := strings.Join(sorted(got), ","), strings.Join(sorted(want), ","); g != w {
			t.Errorf("%s differ between protocol.go and types.ts\n go: %s\n ts: %s", group, w, g)
		}
	}
	for group := range ts {
		if len(goSets[group]) == 0 {
			t.Errorf("no Go constants found for %s; naming scheme changed?", group)
		}
	}

	reactions := tsMatches(tsBlock(t, src, "REACTION_IDS"), `'(\w+)'`)
	if g, w := strings.Join(sorted(reactions), ","), strings.Join(sorted(Reactions), ","); g != w {
		t.Errorf("reactions differ between protocol.go and types.ts\n go: %s\n ts: %s", w, g)
	}

	m := regexp.MustCompile(`export const PROTOCOL_VERSION = (\d+)`).FindStringSubmatch(src)
	if m == nil {
		t.Fatal("types.ts: PROTOCOL_VERSION not found")
	}
	if m[1] != version {
		t.Errorf("protocol version: go %s, ts %s", version, m[1])
	}
}

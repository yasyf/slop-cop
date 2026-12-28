package skills

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// entryCeilings caps each SKILL.md in bytes so regrowth fails; lower a ceiling when its entry shrinks.
var entryCeilings = map[string]int{
	"slop-cop":       3247,
	"slop-cop-prose": 8800,
}

func TestSkillSizes(t *testing.T) {
	paths, err := filepath.Glob("*/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != len(entryCeilings) {
		t.Errorf("got %d skills (%v), want %d", len(paths), paths, len(entryCeilings))
	}
	descRe := regexp.MustCompile(`(?m)^description: (.*)$`)
	for _, path := range paths {
		b, err := os.ReadFile(path) //nolint:gosec // path comes from a fixed Glob
		if err != nil {
			t.Fatal(err)
		}
		if ceiling := entryCeilings[filepath.Dir(path)]; len(b) > ceiling {
			t.Errorf("%s is %d bytes, over its %d-byte ceiling", path, len(b), ceiling)
		}
		if m := descRe.FindSubmatch(b); m == nil || len(m[1]) > 300 {
			t.Errorf("%s description is missing or over 300 bytes", path)
		}
	}
}

func TestPluginPackaging(t *testing.T) {
	commands, err := filepath.Glob("../commands/*.md")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"../commands/slop-cop-check.md", "../commands/slop-cop-plainify.md"}; !slices.Equal(commands, want) {
		t.Errorf("commands = %v, want %v", commands, want)
	}

	var claude struct {
		Hooks struct {
			SessionStart []struct {
				Hooks []json.RawMessage `json:"hooks"`
			} `json:"SessionStart"`
		} `json:"hooks"`
	}
	b, err := os.ReadFile("../.claude-plugin/plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &claude); err != nil {
		t.Fatal(err)
	}
	if len(claude.Hooks.SessionStart) != 1 || len(claude.Hooks.SessionStart[0].Hooks) != 1 {
		t.Errorf("want 1 SessionStart hook, got %+v", claude.Hooks.SessionStart)
	}

	var cursor struct {
		Hooks string `json:"hooks"`
	}
	b, err = os.ReadFile("../.cursor-plugin/plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &cursor); err != nil {
		t.Fatal(err)
	}
	if cursor.Hooks != "./.cursor-plugin/hooks.json" {
		t.Errorf("cursor manifest hooks = %q, want ./.cursor-plugin/hooks.json", cursor.Hooks)
	}
	var cursorHooks struct {
		Hooks struct {
			SessionStart []json.RawMessage `json:"sessionStart"`
		} `json:"hooks"`
	}
	b, err = os.ReadFile("../.cursor-plugin/hooks.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &cursorHooks); err != nil {
		t.Fatal(err)
	}
	if len(cursorHooks.Hooks.SessionStart) != 1 {
		t.Errorf("want 1 Cursor sessionStart hook, got %d", len(cursorHooks.Hooks.SessionStart))
	}

	for _, dep := range []string{"../bin/slop-cop", "../bin/slop-cop.binrun"} {
		if _, err := os.Stat(dep); err != nil {
			t.Errorf("missing plugin dependency %s: %v", dep, err)
		}
	}
}

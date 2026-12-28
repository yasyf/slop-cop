package skills

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// entryCeilings caps each SKILL.md in bytes so regrowth fails; lower a ceiling when its entry shrinks.
var entryCeilings = map[string]int{"slop-cop-prose": 8800}

func TestSkillSizes(t *testing.T) {
	paths, _ := filepath.Glob("*/SKILL.md")
	for _, path := range paths {
		b, err := os.ReadFile(path) //nolint:gosec // path comes from a fixed Glob
		if err != nil {
			t.Fatal(err)
		}
		if ceiling := entryCeilings[filepath.Dir(path)]; len(b) > ceiling {
			t.Errorf("%s is %d bytes, over its %d-byte ceiling", path, len(b), ceiling)
		}
		if m := regexp.MustCompile(`(?m)^description: (.*)$`).FindSubmatch(b); m == nil || len(m[1]) > 300 {
			t.Errorf("%s description is missing or over 300 bytes", path)
		}
	}
}

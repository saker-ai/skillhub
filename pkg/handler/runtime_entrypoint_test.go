package handler

import (
	"encoding/json"
	"testing"

	"github.com/saker-ai/skillhub/pkg/model"
)

func TestRuntimeManifestPreservesExactOriginalEntrypoint(t *testing.T) {
	for _, tc := range []struct {
		name  string
		paths []string
		want  string
	}{
		{"legacy", []string{"SKILL.md", "references/skill.md"}, "SKILL.md"},
		{"lowercase", []string{"skill.md", "references/guide.md"}, "skill.md"},
		{"both preserve existing uppercase authority", []string{"SKILL.md", "skill.md"}, "SKILL.md"},
		{"nested only", []string{"references/skill.md"}, ""},
		{"arbitrary case", []string{"Skill.md"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := make([]model.VersionFile, 0, len(tc.paths))
			for _, p := range tc.paths {
				files = append(files, model.VersionFile{Path: p, Size: 1, SHA256: "2d711642b726b04401627ca9fbac32f5c8530fb1903cc4db02258717921a4881"})
			}
			raw, err := json.Marshal(files)
			if err != nil {
				t.Fatal(err)
			}
			m, err := buildRuntimeManifest(&model.SkillVersion{Files: raw})
			if tc.want == "" {
				if err == nil {
					t.Fatal("unexpected manifest")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if m.Entrypoint != tc.want || len(m.Files) != len(files) {
				t.Fatalf("original inventory changed: %+v", m)
			}
			for _, path := range tc.paths {
				if _, ok := m.file(path); !ok {
					t.Fatalf("missing exact path %q", path)
				}
			}
			if tc.want == "skill.md" {
				if _, ok := m.file("SKILL.md"); ok {
					t.Fatal("uppercase alias added")
				}
				other := *m
				other.Entrypoint = "SKILL.md"
				if computeRuntimeManifestDigest(&other) == m.ManifestDigest {
					t.Fatal("digest does not bind entrypoint")
				}
			}
		})
	}
}

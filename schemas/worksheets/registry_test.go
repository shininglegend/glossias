package registry

import (
	"embed"
	"encoding/json"
	"io/fs"
	"strings"
	"testing"
)

//go:embed fixtures/*.json
var fixtureFS embed.FS

func fixtureNames() ([]string, error) {
	entries, err := fs.ReadDir(fixtureFS, "fixtures")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") {
			names = append(names, strings.TrimSuffix(entry.Name(), ".json"))
		}
	}
	return names, nil
}

func TestRegistryLoadsElevenTypes(t *testing.T) {
	got := Types()
	if len(got) != 11 {
		t.Fatalf("types = %d, want 11", len(got))
	}
	for _, typ := range got {
		if typ.SchemaVersion != 1 {
			t.Errorf("%s schema version = %d", typ.Name, typ.SchemaVersion)
		}
		if len(typ.Grading) == 0 {
			t.Errorf("%s has no grading modes", typ.Name)
		}
		if _, ok := Lookup(typ.Name); !ok {
			t.Errorf("Lookup(%s) missed", typ.Name)
		}
	}
	if _, ok := Lookup("essay"); ok {
		t.Error("unknown type essay was accepted")
	}
}

func TestFixturesMatchSchemas(t *testing.T) {
	names, err := fixtureNames()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, name := range names {
		raw, err := fixtureFS.ReadFile("fixtures/" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		if name == "richtext" {
			var fx struct {
				Document json.RawMessage `json:"document"`
			}
			if err := json.Unmarshal(raw, &fx); err != nil {
				t.Fatal(err)
			}
			if err := ValidateRichText(fx.Document); err != nil {
				t.Errorf("richtext: %v", err)
			}
			continue
		}
		var fx struct {
			Type      string          `json:"type"`
			Grading   string          `json:"grading"`
			Config    json.RawMessage `json:"config"`
			AnswerKey json.RawMessage `json:"answer_key"`
		}
		if err := json.Unmarshal(raw, &fx); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if fx.Type != name {
			t.Errorf("fixture %s has type %s", name, fx.Type)
		}
		if !AllowsGrading(fx.Type, fx.Grading) {
			t.Errorf("%s grading %s is not allowed", name, fx.Grading)
		}
		if err := ValidateConfig(fx.Type, fx.Config); err != nil {
			t.Errorf("%s config: %v", name, err)
		}
		if err := ValidateAnswerKey(fx.Type, fx.AnswerKey); err != nil {
			t.Errorf("%s answer key: %v", name, err)
		}
		seen[name] = true
	}
	for _, typ := range Types() {
		if !seen[typ.Name] {
			t.Errorf("no fixture for %s", typ.Name)
		}
	}
}

func TestAnswerKeyAbsentIsValid(t *testing.T) {
	if err := ValidateAnswerKey("response", nil); err != nil {
		t.Fatal(err)
	}
	if err := ValidateAnswerKey("response", json.RawMessage("null")); err != nil {
		t.Fatal(err)
	}
	if err := ValidateConfig("response", json.RawMessage(`{}`)); err == nil {
		t.Fatal("empty response config was accepted")
	}
	if err := ValidateAnswerKey("instruction", json.RawMessage(`{"accepted":["x"]}`)); err == nil {
		t.Fatal("instruction accepted an answer key")
	}
}

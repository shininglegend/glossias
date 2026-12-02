// Package registry is the worksheet item-type registry: JSON Schemas for the
// eleven item types and for rich text, shared by the backend and the frontend.
package registry

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const baseURL = "https://glossias.local/schemas/worksheets/"

//go:embed registry.json
var registryJSON []byte

//go:embed *.schema.json
var schemaFS embed.FS

//go:embed fixtures/*.json
var fixtureFS embed.FS

// Type is one item type: the schemas it validates and the grading modes it allows.
type Type struct {
	Name            string   `json:"name"`
	SchemaVersion   int      `json:"schema_version"`
	Grading         []string `json:"grading"`
	ConfigSchema    string   `json:"config_schema"`
	AnswerKeySchema string   `json:"answer_key_schema"`
}

type file struct {
	Types []Type `json:"types"`
}

var (
	loadOnce sync.Once
	loadErr  error
	types    []Type
	byName   map[string]Type
	compiled map[string]*jsonschema.Schema
)

func load() {
	loadOnce.Do(func() {
		var doc file
		if err := json.Unmarshal(registryJSON, &doc); err != nil {
			loadErr = err
			return
		}
		c := jsonschema.NewCompiler()
		c.DefaultDraft(jsonschema.Draft2020)
		entries, err := schemaFS.ReadDir(".")
		if err != nil {
			loadErr = err
			return
		}
		for _, entry := range entries {
			name := entry.Name()
			if !strings.HasSuffix(name, ".schema.json") {
				continue
			}
			raw, err := schemaFS.ReadFile(name)
			if err != nil {
				loadErr = err
				return
			}
			parsed, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
			if err != nil {
				loadErr = fmt.Errorf("%s: %w", name, err)
				return
			}
			if err := c.AddResource(baseURL+name, parsed); err != nil {
				loadErr = fmt.Errorf("%s: %w", name, err)
				return
			}
		}
		compiled = map[string]*jsonschema.Schema{}
		for _, name := range []string{"richtext.schema.json"} {
			if err := compile(c, name); err != nil {
				loadErr = err
				return
			}
		}
		byName = map[string]Type{}
		for _, t := range doc.Types {
			if err := compile(c, t.ConfigSchema); err != nil {
				loadErr = err
				return
			}
			if err := compile(c, t.AnswerKeySchema); err != nil {
				loadErr = err
				return
			}
			byName[t.Name] = t
			types = append(types, t)
		}
	})
}

func compile(c *jsonschema.Compiler, name string) error {
	sch, err := c.Compile(baseURL + name)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	compiled[name] = sch
	return nil
}

// Types returns the eleven item types in registry order.
func Types() []Type {
	load()
	out := make([]Type, len(types))
	copy(out, types)
	return out
}

// Lookup returns the registry entry for an item type.
func Lookup(itemType string) (Type, bool) {
	load()
	t, ok := byName[itemType]
	return t, ok
}

// SchemaVersion returns the current schema version for an item type.
func SchemaVersion(itemType string) (int, bool) {
	t, ok := Lookup(itemType)
	if !ok {
		return 0, false
	}
	return t.SchemaVersion, true
}

// AllowsGrading reports whether the item type accepts this grading mode.
func AllowsGrading(itemType, grading string) bool {
	t, ok := Lookup(itemType)
	if !ok {
		return false
	}
	for _, g := range t.Grading {
		if g == grading {
			return true
		}
	}
	return false
}

// ValidateConfig checks config against the item type's schema.
func ValidateConfig(itemType string, config json.RawMessage) error {
	t, ok := Lookup(itemType)
	if !ok {
		return fmt.Errorf("unknown item type %q", itemType)
	}
	return validate(t.ConfigSchema, config)
}

// ValidateAnswerKey checks a key when one is present. A missing key is valid:
// imported items can be saved with needs_key before the professor types one.
func ValidateAnswerKey(itemType string, key json.RawMessage) error {
	if _, ok := Lookup(itemType); !ok {
		return fmt.Errorf("unknown item type %q", itemType)
	}
	if isNull(key) {
		return nil
	}
	t := byName[itemType]
	return validate(t.AnswerKeySchema, key)
}

// ValidateRichText checks a rich-text document.
func ValidateRichText(doc json.RawMessage) error {
	load()
	if loadErr != nil {
		return loadErr
	}
	return validate("richtext.schema.json", doc)
}

func validate(schemaName string, raw json.RawMessage) error {
	load()
	if loadErr != nil {
		return loadErr
	}
	sch := compiled[schemaName]
	if sch == nil {
		return fmt.Errorf("schema %s is not loaded", schemaName)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return fmt.Errorf("%s: %w", schemaName, err)
	}
	if err := sch.Validate(v); err != nil {
		return fmt.Errorf("%s: %w", schemaName, err)
	}
	return nil
}

func isNull(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}

// FixtureNames lists the JSON fixtures shipped with the registry.
func FixtureNames() ([]string, error) {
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

// ReadFixture returns one fixture file.
func ReadFixture(name string) ([]byte, error) {
	return fixtureFS.ReadFile("fixtures/" + name + ".json")
}

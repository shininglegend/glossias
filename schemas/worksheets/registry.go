// Package registry is the worksheet item-type registry: JSON Schemas for the
// eleven item types and for rich text, shared by the backend and the frontend.
package registry

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const baseURL = "https://glossias.local/schemas/worksheets/"

//go:embed registry.json
var registryJSON []byte

//go:embed *.schema.json
var schemaFS embed.FS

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
		for _, name := range []string{
			"richtext.schema.json",
			"chart.definition.schema.json",
			"chart.answer_key.schema.json",
		} {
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
	return slices.Clone(types)
}

// LoadError returns the error from loading the schemas, if there was one.
func LoadError() error {
	load()
	return loadErr
}

// MustLoad panics when the schemas failed to load. Call it at startup.
func MustLoad() {
	if err := LoadError(); err != nil {
		panic(err)
	}
}

// Lookup returns the registry entry for an item type.
func Lookup(itemType string) (Type, bool) {
	load()
	if loadErr != nil {
		return Type{}, false
	}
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
	return slices.Contains(t.Grading, grading)
}

// ValidateConfig checks config against the item type's schema.
func ValidateConfig(itemType string, config json.RawMessage) error {
	load()
	if loadErr != nil {
		return loadErr
	}
	t, ok := byName[itemType]
	if !ok {
		return fmt.Errorf("unknown item type %q", itemType)
	}
	return validate(t.ConfigSchema, config)
}

// ValidateAnswerKey checks a key when one is present. A missing key is valid:
// imported items can be saved with needs_key before the professor types one.
func ValidateAnswerKey(itemType string, key json.RawMessage) error {
	load()
	if loadErr != nil {
		return loadErr
	}
	if _, ok := byName[itemType]; !ok {
		return fmt.Errorf("unknown item type %q", itemType)
	}
	if isNull(key) {
		return nil
	}
	t := byName[itemType]
	return validate(t.AnswerKeySchema, key)
}

// ValidateSchema checks a document against a schema compiled with the registry.
// Chart definitions are not item types; graders never see them until ExpandChart
// has flattened the rows an item covers.
func ValidateSchema(name string, raw json.RawMessage) error {
	load()
	if loadErr != nil {
		return loadErr
	}
	return validate(name, raw)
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

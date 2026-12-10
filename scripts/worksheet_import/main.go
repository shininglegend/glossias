// Command worksheet_import turns Hebrew workbook .docx files into draft
// worksheets and posts them to the admin import endpoint.
//
//	go run ./scripts/worksheet_import -course 1 -docx workbook.docx -out drafts
//	go run ./scripts/worksheet_import -course 1 -docx workbook.docx -endpoint http://localhost:8080
//
// Red text is the typed key. Weeks 1–6 are flagged needs_key and stored
// without keys. Greek workbooks are refused.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"glossias/src/pkg/worksheets"
)

func main() {
	course := flag.Int("course", 0, "course id that owns the drafts")
	docxPath := flag.String("docx", "", "worksheet .docx file or a directory of them")
	keyPath := flag.String("key", "", "optional key .docx whose red text supplies answers")
	pagesDir := flag.String("pages", "", "optional directory of rendered page images named CODE.png")
	outDir := flag.String("out", "", "write draft JSON and cropped pictures here")
	endpoint := flag.String("endpoint", "", "admin base URL, for example http://localhost:8080")
	dry := flag.Bool("dry-run", false, "write drafts but do not post them")
	devAuth := flag.String("dev-auth", "12345678", "value of the dev_auth header; empty omits it")
	replace := flag.Bool("replace", false, "replace drafts edited since their last import (discards those edits)")
	flag.Parse()
	if err := runImport(*course, *docxPath, *keyPath, *pagesDir, *outDir, *endpoint, *dry, *devAuth, *replace); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runImport(course int, docxPath, keyPath, pagesDir, outDir, endpoint string, dry bool, devAuth string, replace bool) error {
	if docxPath == "" {
		return fmt.Errorf("docx path is required")
	}
	if course < 1 && endpoint != "" && !dry {
		return fmt.Errorf("course id is required to post drafts")
	}
	paths, err := docxPaths(docxPath)
	if err != nil {
		return err
	}
	var explicitKey []byte
	if keyPath != "" {
		explicitKey, err = os.ReadFile(keyPath)
		if err != nil {
			return err
		}
	}
	pages, err := loadPages(pagesDir)
	if err != nil {
		return err
	}
	blanks, keys, err := splitWorkbooks(paths, explicitKey)
	if err != nil {
		return err
	}
	var drafts []worksheets.ImportRequest
	files := map[string][]byte{}
	for _, blank := range blanks {
		out, err := ReadWorkbook(blank.raw, ReadOptions{Name: blank.name, Keys: keys, Pages: pages})
		if err != nil {
			return fmt.Errorf("%s: %w", blank.name, err)
		}
		for k, v := range out.Files {
			files[k] = v
		}
		drafts = append(drafts, out.Drafts...)
	}
	if outDir != "" {
		if err := writeDrafts(outDir, drafts, files); err != nil {
			return err
		}
	}
	if endpoint == "" || dry {
		if outDir == "" {
			if err := writeDraftsStdout(drafts); err != nil {
				return err
			}
		}
		return nil
	}
	// One refused sheet (say, one with student answers) does not stop the
	// others; every refusal is reported at the end.
	var failed []error
	for _, draft := range drafts {
		if err := postDraft(endpoint, course, devAuth, replace, draft); err != nil {
			fmt.Fprintln(os.Stderr, err)
			failed = append(failed, err)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("%d of %d drafts were not imported", len(failed), len(drafts))
	}
	return nil
}

func docxPaths(root string) ([]string, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return []string{root}, nil
	}
	var out []string
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name := d.Name()
		if strings.HasPrefix(name, "~$") || !strings.EqualFold(filepath.Ext(name), ".docx") {
			return nil
		}
		out = append(out, path)
		return nil
	})
	return out, err
}

type workbookFile struct {
	name string
	raw  []byte
}

// splitWorkbooks separates blank worksheets from key documents. A file whose
// name contains "key" supplies red answers when another worksheet is present.
// A directory of only key documents is imported as the worksheets themselves.
func splitWorkbooks(paths []string, explicit []byte) ([]workbookFile, [][]byte, error) {
	var blanks []workbookFile
	var keys [][]byte
	if explicit != nil {
		keys = append(keys, explicit)
	}
	var keyFiles []workbookFile
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, nil, err
		}
		file := workbookFile{name: filepath.Base(path), raw: raw}
		if explicit == nil && isKeyName(path) {
			keyFiles = append(keyFiles, file)
			continue
		}
		blanks = append(blanks, file)
	}
	if len(blanks) == 0 {
		return keyFiles, nil, nil
	}
	for _, file := range keyFiles {
		keys = append(keys, file.raw)
	}
	return blanks, keys, nil
}

func isKeyName(path string) bool {
	return strings.Contains(strings.ToLower(filepath.Base(path)), "key")
}

func loadPages(dir string) (map[string][]byte, error) {
	if dir == "" {
		return nil, nil
	}
	out := map[string][]byte{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".png" && ext != ".jpg" && ext != ".jpeg" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		out[entry.Name()] = raw
	}
	return out, nil
}

func writeDrafts(dir string, drafts []worksheets.ImportRequest, files map[string][]byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for path, raw := range files {
		dest := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, raw, 0o644); err != nil {
			return err
		}
	}
	for i, draft := range drafts {
		name := fmt.Sprintf("draft-%d.json", i+1)
		if draft.Worksheet != nil {
			name = draft.Worksheet.Code + ".json"
		} else if len(draft.Charts) > 0 {
			name = "charts.json"
		}
		raw, err := encodeDraft(draft)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeDraftsStdout(drafts []worksheets.ImportRequest) error {
	for _, draft := range drafts {
		raw, err := encodeDraft(draft)
		if err != nil {
			return err
		}
		if _, err := os.Stdout.Write(append(raw, '\n')); err != nil {
			return err
		}
	}
	return nil
}

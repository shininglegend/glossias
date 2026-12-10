package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"path"
	"strconv"
	"strings"
)

func init() {
	image.RegisterFormat("jpeg", "\xff\xd8", jpeg.Decode, jpeg.DecodeConfig)
	image.RegisterFormat("gif", "GIF8", gif.Decode, gif.DecodeConfig)
}

// run is one stretch of text. Red runs are typed answer keys.
type run struct {
	text              string
	red, bold, italic bool
}

type docxImage struct {
	name, descr                string
	data                       []byte
	cropL, cropT, cropR, cropB int
	hasCrop                    bool
	width, height              int
}

type paragraph struct {
	style  string
	runs   []run
	images []docxImage
}

type cell struct {
	text string
	red  string
}

type docTable struct {
	rows [][]cell
}

type block struct {
	para  *paragraph
	table *docTable
}

func readDocx(data []byte) ([]block, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("docx: %w", err)
	}
	files := map[string][]byte{}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		files[path.Clean(strings.ToLower(f.Name))] = body
	}
	doc, ok := files["word/document.xml"]
	if !ok {
		return nil, fmt.Errorf("docx: missing word/document.xml")
	}
	return parseDocument(doc, parseRels(files["word/_rels/document.xml.rels"]), files)
}

func parseRels(data []byte) map[string]string {
	out := map[string]string{}
	if len(data) == 0 {
		return out
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if err != nil {
			return out
		}
		start, ok := tok.(xml.StartElement)
		if !ok || start.Name.Local != "Relationship" {
			continue
		}
		id, target := xmlAttr(start, "Id"), xmlAttr(start, "Target")
		if id != "" && target != "" {
			out[id] = target
		}
	}
}

type docParser struct {
	rels  map[string]string
	files map[string][]byte

	blocks []block
	para   *paragraph
	run    *run
	inRPr  bool
	inText bool

	tblDepth int
	table    *docTable
	row      []cell
	inCell   bool
	cellRuns []run

	pending docxImage
	hasPend bool
}

func parseDocument(data []byte, rels map[string]string, files map[string][]byte) ([]block, error) {
	p := &docParser{rels: rels, files: files}
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			p.start(t)
		case xml.EndElement:
			p.end(t)
		case xml.CharData:
			if p.inText && p.run != nil {
				p.run.text += string(t)
			}
		}
	}
	return p.blocks, nil
}

func (p *docParser) start(t xml.StartElement) {
	switch t.Name.Local {
	case "p":
		if p.para == nil {
			p.para = &paragraph{}
		}
	case "pStyle":
		if p.para != nil {
			p.para.style = xmlAttr(t, "val")
		}
	case "r":
		p.run = &run{}
	case "rPr":
		p.inRPr = true
	case "b", "bCs":
		if p.inRPr && p.run != nil {
			p.run.bold = true
		}
	case "i", "iCs":
		if p.inRPr && p.run != nil {
			p.run.italic = true
		}
	case "color":
		if p.run != nil && isRed(xmlAttr(t, "val")) {
			p.run.red = true
		}
	case "highlight":
		if p.run != nil && strings.EqualFold(xmlAttr(t, "val"), "red") {
			p.run.red = true
		}
	case "t":
		p.inText = true
	case "tab":
		// Kept as a tab: two columns on one line (a dialogue's question and
		// answer) are separated by tabs.
		if p.run != nil {
			p.run.text += "\t"
		}
	case "br":
		if p.run != nil {
			p.run.text += "\n"
		}
	case "docPr":
		p.pending.name = xmlAttr(t, "name")
		p.pending.descr = xmlAttr(t, "descr")
		p.hasPend = true
	case "srcRect":
		p.pending.cropL = atoi(xmlAttr(t, "l"))
		p.pending.cropT = atoi(xmlAttr(t, "t"))
		p.pending.cropR = atoi(xmlAttr(t, "r"))
		p.pending.cropB = atoi(xmlAttr(t, "b"))
		p.pending.hasCrop = p.pending.cropL|p.pending.cropT|p.pending.cropR|p.pending.cropB != 0
		p.hasPend = true
	case "blip":
		p.attachImage(xmlAttr(t, "embed"))
	case "tbl":
		if p.tblDepth == 0 {
			p.table = &docTable{}
		}
		p.tblDepth++
	case "tr":
		if p.tblDepth == 1 {
			p.row = nil
		}
	case "tc":
		if p.tblDepth == 1 {
			p.inCell = true
			p.cellRuns = nil
		}
	}
}

func (p *docParser) end(t xml.EndElement) {
	switch t.Name.Local {
	case "t":
		p.inText = false
	case "rPr":
		p.inRPr = false
	case "r":
		// Whitespace-only runs are kept: Word often puts the space between
		// two words in a run of its own.
		if p.run != nil && p.run.text != "" {
			if p.inCell {
				p.cellRuns = append(p.cellRuns, *p.run)
			} else if p.para != nil {
				p.para.runs = append(p.para.runs, *p.run)
			}
		}
		p.run = nil
	case "p":
		if p.para != nil && p.tblDepth == 0 {
			p.blocks = append(p.blocks, block{para: p.para})
		}
		p.para = nil
		p.pending = docxImage{}
		p.hasPend = false
	case "tc":
		if p.tblDepth == 1 && p.inCell {
			p.row = append(p.row, cellFromRuns(p.cellRuns))
			p.cellRuns = nil
			p.inCell = false
		}
	case "tr":
		if p.tblDepth == 1 && p.table != nil {
			p.table.rows = append(p.table.rows, p.row)
			p.row = nil
		}
	case "tbl":
		p.tblDepth--
		if p.tblDepth == 0 && p.table != nil {
			p.blocks = append(p.blocks, block{table: p.table})
			p.table = nil
		}
	}
}

func (p *docParser) attachImage(embed string) {
	if p.para == nil {
		return
	}
	img := p.pending
	p.pending = docxImage{}
	p.hasPend = false
	target := p.rels[embed]
	if target != "" {
		name := path.Clean(strings.ToLower(strings.TrimPrefix(target, "/")))
		if !strings.HasPrefix(name, "word/") {
			name = path.Join("word", name)
		}
		if raw, ok := p.files[name]; ok {
			cropped, w, h := cropImage(raw, img)
			img.data = cropped
			img.width, img.height = w, h
		}
	}
	if len(img.data) > 0 || img.descr != "" || img.name != "" {
		p.para.images = append(p.para.images, img)
	}
}

func cellFromRuns(runs []run) cell {
	var black, red strings.Builder
	for _, r := range runs {
		if r.red {
			if red.Len() > 0 {
				red.WriteByte(' ')
			}
			red.WriteString(strings.TrimSpace(r.text))
			continue
		}
		black.WriteString(r.text)
	}
	text := strings.ReplaceAll(black.String(), "\t", " ")
	return cell{text: strings.TrimSpace(text), red: strings.TrimSpace(red.String())}
}

func isRed(val string) bool {
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "ff0000", "c00000", "red":
		return true
	default:
		return false
	}
}

func xmlAttr(t xml.StartElement, name string) string {
	for _, a := range t.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	if n < 0 {
		return 0
	}
	return n
}

// cropImage applies a Word srcRect. l,t,r,b are insets in 1/1000 of a percent
// (100000 = 100%). Unrecognized bytes are returned unchanged.
func cropImage(raw []byte, img docxImage) ([]byte, int, int) {
	decoded, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return raw, 0, 0
	}
	b := decoded.Bounds()
	x0, y0 := b.Min.X, b.Min.Y
	x1, y1 := b.Max.X, b.Max.Y
	if img.hasCrop {
		x0 = b.Min.X + b.Dx()*img.cropL/100000
		y0 = b.Min.Y + b.Dy()*img.cropT/100000
		x1 = b.Max.X - b.Dx()*img.cropR/100000
		y1 = b.Max.Y - b.Dy()*img.cropB/100000
		if x1 <= x0 || y1 <= y0 {
			x0, y0, x1, y1 = b.Min.X, b.Min.Y, b.Max.X, b.Max.Y
		}
	}
	dst := image.NewNRGBA(image.Rect(0, 0, x1-x0, y1-y0))
	draw.Draw(dst, dst.Bounds(), decoded, image.Pt(x0, y0), draw.Src)
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return raw, b.Dx(), b.Dy()
	}
	return buf.Bytes(), dst.Bounds().Dx(), dst.Bounds().Dy()
}

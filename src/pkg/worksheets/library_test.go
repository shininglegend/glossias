package worksheets

import (
	"strings"
	"testing"
	"time"
)

func TestSplitTextNumbersWords(t *testing.T) {
	lines, err := SplitText("בְּרֵאשִׁית בָּרָא\r\n\nאֱלֹהִים אֵת־הַשָּׁמַיִם", NumberingDigit)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("lines = %d, want 2", len(lines))
	}
	if lines[0].Label != "1" || lines[1].Label != "2" {
		t.Fatalf("labels = %q %q", lines[0].Label, lines[1].Label)
	}
	if got := strings.Join(lines[0].Tokens, "|"); got != "בְּרֵאשִׁית|בָּרָא" {
		t.Fatalf("tokens = %s", got)
	}
	if got := strings.Join(lines[1].Tokens, "|"); got != "אֱלֹהִים|אֵת|הַשָּׁמַיִם" {
		t.Fatalf("maqaf tokens = %s", got)
	}
}

func TestSplitTextHebrewLetters(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 16; i++ {
		b.WriteString("שָׁלוֹם\n")
	}
	lines, err := SplitText(b.String(), NumberingHebrew)
	if err != nil {
		t.Fatal(err)
	}
	if lines[0].Label != "א" || lines[9].Label != "י" || lines[14].Label != "טו" || lines[15].Label != "טז" {
		t.Fatalf("labels = %q %q %q %q", lines[0].Label, lines[9].Label, lines[14].Label, lines[15].Label)
	}
}

func TestHebrewNumeral(t *testing.T) {
	cases := map[int]string{1: "א", 10: "י", 15: "טו", 16: "טז", 18: "יח", 22: "כב", 115: "קטו", 400: "ת"}
	for n, want := range cases {
		if got := HebrewNumeral(n); got != want {
			t.Errorf("HebrewNumeral(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestStripDisplayMarks(t *testing.T) {
	const pointed = "בְּרֵאשִׁ֖ית"
	vowelsOff := StripDisplayMarks(pointed, false, true)
	if strings.ContainsRune(vowelsOff, '\u05B0') || strings.ContainsRune(vowelsOff, '\u05B5') {
		t.Fatalf("vowels remain in %q", vowelsOff)
	}
	if !strings.ContainsRune(vowelsOff, '\u0596') || !strings.ContainsRune(vowelsOff, '\u05BC') {
		t.Fatalf("cantillation or dagesh was removed from %q", vowelsOff)
	}
	bare := StripDisplayMarks(pointed, false, false)
	if strings.ContainsRune(bare, '\u0596') || strings.ContainsRune(bare, '\u05B4') {
		t.Fatalf("marks remain in %q", bare)
	}
	if !strings.ContainsRune(bare, '\u05BC') {
		t.Fatalf("dagesh was removed from %q", bare)
	}
	if StripDisplayMarks(pointed, true, true) != pointed {
		t.Fatal("showing both marks changed the text")
	}
}

func TestMatchMediaFiles(t *testing.T) {
	lib := []Media{
		{ID: 4, Name: "07a Verb Answers", Kind: "audio", Missing: true},
		{ID: 5, Name: "Puppet Story 01a", Kind: "youtube", URL: "https://youtu.be/x"},
		{ID: 6, Name: "Chapter 07.1: 91–95", Kind: "reading", Missing: true},
	}
	lib[1].Missing = mediaMissing(lib[1])
	got := MatchMediaFiles(lib, []string{
		"07a Verb Answers.mp3",
		"07a_verb_answers.wav",
		"Puppet Story 01a.mp4",
		"Chapter 07.1: 91–95.pdf",
		"notes.pdf",
	})
	want := []string{"matched", "matched", "filled", "matched", "unmatched"}
	if len(got) != len(want) {
		t.Fatalf("matches = %d", len(got))
	}
	for i, status := range want {
		if got[i].Status != status {
			t.Errorf("%s status = %s, want %s", got[i].FileName, got[i].Status, status)
		}
	}
	if got[0].MediaID != 4 || got[1].MediaID != 4 {
		t.Fatalf("verb answers ids = %d %d", got[0].MediaID, got[1].MediaID)
	}
	if got[3].MediaID != 6 {
		t.Fatalf("chapter id = %d", got[3].MediaID)
	}
}

func TestNewMediaObjectStaysInRowPrefix(t *testing.T) {
	when := time.Unix(1_700_000_000, 0)
	bucket, object, err := NewMediaObject(3, 9, `../07a Verb Answers.mp3`, when)
	if err != nil {
		t.Fatal(err)
	}
	if bucket != BucketAudioFiles {
		t.Fatalf("bucket = %s", bucket)
	}
	if !ValidMediaObject(3, 9, bucket, object) {
		t.Fatalf("path rejected: %s", object)
	}
	if ValidMediaObject(3, 9, bucket, "worksheets/4/media/9/x.mp3") {
		t.Fatal("accepted another course's object")
	}
	imageBucket, imagePath, err := NewMediaObject(3, 9, "david.png", when)
	if err != nil {
		t.Fatal(err)
	}
	if imageBucket != BucketImages || !ValidMediaObject(3, 9, imageBucket, imagePath) {
		t.Fatalf("image = %s %s", imageBucket, imagePath)
	}
}

func TestKindForURL(t *testing.T) {
	if KindForURL("https://youtu.be/abc") != "youtube" {
		t.Fatal("youtube")
	}
	if KindForURL("https://populi.example/v/1") != "populi" {
		t.Fatal("populi")
	}
	if KindForURL("https://example.com/page") != "link" {
		t.Fatal("link")
	}
}

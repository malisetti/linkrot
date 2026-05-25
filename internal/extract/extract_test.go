package extract_test

import (
	"path/filepath"
	"sort"
	"testing"

	"github.com/malisetti/linkrot/internal/extract"
)

func sortLinks(links []extract.Link) {
	sort.Slice(links, func(i, j int) bool {
		if links[i].File != links[j].File {
			return links[i].File < links[j].File
		}
		if links[i].Line != links[j].Line {
			return links[i].Line < links[j].Line
		}
		if links[i].Kind != links[j].Kind {
			return links[i].Kind < links[j].Kind
		}
		if links[i].Text != links[j].Text {
			return links[i].Text < links[j].Text
		}
		return links[i].URL < links[j].URL
	})
}

func TestWalkDir_sample(t *testing.T) {
	root := filepath.Join("testdata")
	got, err := extract.WalkDir(root)
	if err != nil {
		t.Fatalf("WalkDir: %v", err)
	}
	var sample []extract.Link
	for _, l := range got {
		if filepath.Base(l.File) == "sample.md" {
			sample = append(sample, l)
		}
	}
	sortLinks(sample)

	want := []extract.Link{
		{File: "sample.md", Line: 3, URL: "https://example.com/inline", Text: "inline link", Kind: "inline"},
		{File: "sample.md", Line: 5, URL: "https://example.com/image.png", Text: "an image", Kind: "image"},
		{File: "sample.md", Line: 7, URL: "myref", Text: "reference style", Kind: "reference"},
		{File: "sample.md", Line: 9, URL: "https://example.com/reference", Text: "myref", Kind: "reference"},
		{File: "sample.md", Line: 11, URL: "implicit", Text: "implicit", Kind: "reference"},
		{File: "sample.md", Line: 13, URL: "https://example.com/implicit", Text: "", Kind: "reference"},
	}
	sortLinks(want)

	if len(sample) != len(want) {
		t.Fatalf("len = %d, want %d\ngot: %+v", len(sample), len(want), sample)
	}
	for i := range want {
		if sample[i] != want[i] {
			t.Fatalf("link[%d] = %+v, want %+v", i, sample[i], want[i])
		}
	}
}

func TestWalkDir_nested(t *testing.T) {
	root := filepath.Join("testdata")
	got, err := extract.WalkDir(root)
	if err != nil {
		t.Fatalf("WalkDir: %v", err)
	}

	var nested []extract.Link
	for _, l := range got {
		if filepath.Base(l.File) == "notes.md" {
			nested = append(nested, l)
		}
	}
	sortLinks(nested)

	want := []extract.Link{
		{File: filepath.Join("nested", "notes.md"), Line: 1, URL: "https://example.com/nested", Text: "doc", Kind: "inline"},
		{File: filepath.Join("nested", "notes.md"), Line: 3, URL: "img.png", Text: "icon", Kind: "image"},
		{File: filepath.Join("nested", "notes.md"), Line: 5, URL: "id", Text: "label", Kind: "reference"},
		{File: filepath.Join("nested", "notes.md"), Line: 7, URL: "/local/path", Text: "id", Kind: "reference"},
	}
	sortLinks(want)

	if len(nested) != len(want) {
		t.Fatalf("nested len = %d, want %d\ngot: %+v", len(nested), len(want), nested)
	}
	for i := range want {
		if nested[i] != want[i] {
			t.Fatalf("nested[%d] = %+v, want %+v", i, nested[i], want[i])
		}
	}
}

func TestWalkDir_skips_hidden(t *testing.T) {
	root := filepath.Join("testdata")
	got, err := extract.WalkDir(root)
	if err != nil {
		t.Fatalf("WalkDir: %v", err)
	}
	for _, l := range got {
		if l.File == ".hidden.md" || l.URL == "https://example.com/hidden" {
			t.Fatalf("unexpected hidden link: %+v", l)
		}
	}
}

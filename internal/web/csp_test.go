package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

var (
	scriptTagRE = regexp.MustCompile(`(?i)<script\b[^>]*>`)
	srcAttrRE   = regexp.MustCompile(`(?i)\ssrc\s*=`)
	onAttrRE    = regexp.MustCompile(`(?i)\bon[a-z]+\s*=`)
)

// markupViolations returns every inline-style or inline-script pattern found in doc.
func markupViolations(doc string) []string {
	var v []string
	lower := strings.ToLower(doc)
	for _, banned := range []string{"<style", "style=", "javascript:"} {
		if strings.Contains(lower, banned) {
			v = append(v, banned)
		}
	}
	for _, tag := range scriptTagRE.FindAllString(doc, -1) {
		if !srcAttrRE.MatchString(tag) {
			v = append(v, "inline <script>")
		}
	}
	if m := onAttrRE.FindString(doc); m != "" {
		v = append(v, "event handler "+m)
	}
	return v
}

func TestMarkupGuardCatchesViolations(t *testing.T) {
	bad := []string{
		`<style>p{}</style>`,
		`<p style="color:red">x</p>`,
		`<SCRIPT>alert(1)</SCRIPT>`,
		`<svg onload="x()"></svg>`,
		`<a href="javascript:void(0)">x</a>`,
	}
	for _, doc := range bad {
		if len(markupViolations(doc)) == 0 {
			t.Errorf("guard missed %q", doc)
		}
	}
	good := []string{
		`<script src="/static/app.js"></script>`,
		`<p>plain text</p>`,
	}
	for _, doc := range good {
		if v := markupViolations(doc); len(v) != 0 {
			t.Errorf("guard flagged %q: %v", doc, v)
		}
	}
}

func TestPageIsCSPClean(t *testing.T) {
	h := newTestHandler(t, Config{})
	body := do(h, newReq("GET", "/celebraciones/navidad", nil)).Body.String()
	if v := markupViolations(body); len(v) != 0 {
		t.Fatalf("page violates CSP markup rules: %v", v)
	}
}

func TestSVGAssetsAreCSPClean(t *testing.T) {
	assets := testAssets(t)
	count := 0
	err := fs.WalkDir(assets, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(strings.ToLower(name), ".svg") {
			return nil
		}
		count++
		b, err := fs.ReadFile(assets, name)
		if err != nil {
			return err
		}
		if v := markupViolations(string(b)); len(v) != 0 {
			t.Errorf("%s violates CSP markup rules: %v", name, v)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("no svg files found under the asset FS")
	}
}

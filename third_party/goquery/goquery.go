package goquery

import (
	"html"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

type Document struct {
	html string
}

type Selection struct {
	html string
}

func NewDocumentFromReader(r io.Reader) (*Document, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return &Document{html: string(b)}, nil
}

func (d *Document) Find(sel string) *Selection {
	return find(d.html, sel)
}

func (d *Document) Text() string {
	return text(d.html)
}

func (s *Selection) Attr(name string) (string, bool) {
	if s == nil || s.html == "" {
		return "", false
	}
	v := attr(s.html, name)
	if v == "" {
		return "", false
	}
	return v, true
}

func find(src, sel string) *Selection {
	sel = strings.TrimSpace(sel)
	if strings.HasPrefix(sel, "meta[") {
		return &Selection{html: metaSel(src, sel)}
	}
	return &Selection{html: ""}
}

func metaSel(src, sel string) string {
	prop := between(sel, `property="`, `"`)
	if prop == "" {
		prop = between(sel, `name="`, `"`)
	}
	if prop == "" {
		prop = between(sel, "property='", "'")
	}
	if prop == "" {
		prop = between(sel, "name='", "'")
	}
	if prop == "" {
		return ""
	}
	pat1 := `(?is)<meta\b[^>]*(?:property|name)\s*=\s*"` + regexp.QuoteMeta(prop) + `"[^>]*>`
	if m := regexp.MustCompile(pat1).FindString(src); m != "" {
		return m
	}
	pat2 := `(?is)<meta\b[^>]*(?:property|name)\s*=\s*'` + regexp.QuoteMeta(prop) + `'[^>]*>`
	if m := regexp.MustCompile(pat2).FindString(src); m != "" {
		return m
	}
	return ""
}

func attr(tag, name string) string {
	pat1 := `(?is)` + regexp.QuoteMeta(name) + `\s*=\s*"([^"]*)"`
	if m := regexp.MustCompile(pat1).FindStringSubmatch(tag); len(m) == 2 {
		return html.UnescapeString(m[1])
	}
	pat2 := `(?is)` + regexp.QuoteMeta(name) + `\s*=\s*'([^']*)'`
	if m := regexp.MustCompile(pat2).FindStringSubmatch(tag); len(m) == 2 {
		return html.UnescapeString(m[1])
	}
	return ""
}

func between(s, a, b string) string {
	i := strings.Index(s, a)
	if i < 0 {
		return ""
	}
	i += len(a)
	j := strings.Index(s[i:], b)
	if j < 0 {
		return ""
	}
	return s[i : i+j]
}

func text(src string) string {
	src = strings.ReplaceAll(src, "\r", "\n")
	src = strings.ReplaceAll(src, "<br>", "\n")
	src = strings.ReplaceAll(src, "<br/>", "\n")
	src = strings.ReplaceAll(src, "<br />", "\n")
	re := regexp.MustCompile(`(?is)</(p|div|li|tr|h1|h2|h3|h4|h5|h6|section|article|main|header|footer|table|tbody|thead|tfoot)>`)
	src = re.ReplaceAllString(src, "\n")
	re2 := regexp.MustCompile(`(?is)<[^>]+>`)
	src = re2.ReplaceAllString(src, " ")
	src = html.UnescapeString(src)
	src = strings.ReplaceAll(src, "\u00a0", " ")
	lines := strings.Split(src, "\n")
	for i, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			lines[i] = ""
			continue
		}
		lines[i] = strings.Join(strings.Fields(ln), " ")
	}
	out := strings.Join(lines, "\n")
	out = strings.TrimSpace(out)
	if utf8.RuneCountInString(out) == 0 {
		return ""
	}
	return out
}

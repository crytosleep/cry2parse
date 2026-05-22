package links

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type Link struct {
	Slug string
	Name string
	URL  string
}

var reURL = regexp.MustCompile(`https?://\S+`)
var reSlug = regexp.MustCompile(`(?i)^https?://t\.me/nft/([a-z0-9_]+?)(?:-(\d+))?/?$`)

func Load(p string) (map[string]Link, error) {
	f, err := os.Open(filepath.Clean(p))
	if err != nil {
		return nil, err
	}
	defer f.Close()

	m := map[string]Link{}
	s := bufio.NewScanner(f)
	buf := make([]byte, 0, 1024*1024)
	s.Buffer(buf, 1024*1024*4)

	for s.Scan() {
		raw := strings.TrimSpace(s.Text())
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		u := reURL.FindString(raw)
		if u == "" {
			continue
		}
		slug := Slug(u)
		if slug == "" {
			continue
		}
		name := strings.TrimSpace(strings.TrimPrefix(raw, u))
		name = strings.TrimSpace(strings.TrimLeft(name, "-–— "))
		if name == "" {
			name = Title(slug)
		}
		m[slug] = Link{Slug: slug, Name: name, URL: u}
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	return m, nil
}

func Slug(u string) string {
	m := reSlug.FindStringSubmatch(strings.TrimSpace(u))
	if len(m) < 2 {
		return ""
	}
	return strings.ToLower(m[1])
}

func Title(s string) string {
	if s == "" {
		return ""
	}
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '-' || r == '_' || r == '/'
	})
	for i := range parts {
		if parts[i] == "" {
			continue
		}
		parts[i] = strings.ToUpper(parts[i][:1]) + strings.ToLower(parts[i][1:])
	}
	return strings.Join(parts, " ")
}

func Select(all map[string]Link, model string) []Link {
	if model == "" {
		out := make([]Link, 0, len(all))
		for _, v := range all {
			out = append(out, v)
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].Name == out[j].Name {
				return out[i].Slug < out[j].Slug
			}
			return out[i].Name < out[j].Name
		})
		return out
	}
	if v, ok := all[strings.ToLower(model)]; ok {
		return []Link{v}
	}
	return nil
}

func MustSlug(u string) (string, error) {
	s := Slug(u)
	if s == "" {
		return "", fmt.Errorf("bad url: %s", u)
	}
	return s, nil
}

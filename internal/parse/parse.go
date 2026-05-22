package parse

import (
	"bytes"
	"regexp"
	"strings"
	"time"
	"unicode"

	"cry2parse/internal/types"
	"github.com/PuerkitoBio/goquery"
)

var (
	rxTitle      = regexp.MustCompile(`(?i)^(.*?)\s*#(\d+)$`)
	rxWallet     = regexp.MustCompile(`<span class="tgme_gift_owner_address">([A-Za-z0-9_.@-]+)</span>`)
	rxOwnerHref  = regexp.MustCompile(`href="https://t\.me/([a-zA-Z0-9_]+)"`)
	rxGiftedHref = regexp.MustCompile(`href="https://t\.me/([a-zA-Z0-9_]+)"`)
	rxGiftedDate = regexp.MustCompile(`(?i)Gifted by .*?to .*?on (.+?)(?:</th>|$)`)
	rxModel      = regexp.MustCompile(`(?im)^Model[,\s]+(.+?)\s+([0-9.]+%)`)
	rxBackground = regexp.MustCompile(`(?im)^(?:Backdrop|Background)[,\s]+(.+?)\s+([0-9.]+%)`)
	rxPattern    = regexp.MustCompile(`(?im)^(?:Symbol|Pattern)[,\s]+(.+?)\s+([0-9.]+%)`)
	rxQty        = regexp.MustCompile(`(?i)([\d][\d\s\x{00a0},]*)\s*/\s*([\d][\d\s\x{00a0},]*)\s+issued`)

	junkTitles = []string{
		"telegram: collectible gift",
		"collectible gift",
		"telegram gift",
	}
)

func Parse(raw []byte, pageURL, slug string, idx int, modelName string, full bool) (types.Gift, bool) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(raw))
	if err != nil {
		return types.Gift{}, false
	}

	blob := string(raw)
	flat := normalize(doc.Text())

	if looksLike404(flat) {
		return types.Gift{}, false
	}

	g := types.Gift{
		ID:           idx,
		ModelSlug:    slug,
		Model:        modelName,
		FullURL:      pageURL,
		AnimationURL: "https://nft.fragment.com/gift/" + slug + "-" + sprint(idx) + ".tgs",
		ParsedAt:     time.Now().UTC().Format(time.RFC3339Nano),
	}

	rawTitle := dropHash(ogTitle(doc))
	if !isJunkTitle(rawTitle) {
		g.GiftName = rawTitle
	}

	g.Owner = extractOwner(blob)
	g.Model, g.ModelRarity = extractTrait(flat, rxModel)
	g.Background, g.BackgroundRarity = extractTrait(flat, rxBackground)
	g.Pattern, g.PatternRarity = extractTrait(flat, rxPattern)

	if full {
		g.GiftedFrom, g.GiftedTo, g.GiftedAt = extractGifted(blob)
	}

	if g.GiftName == "" {
		g.GiftName = g.Model
	}
	if g.Model == "" {
		g.Model = modelName
	}

	return g, true
}

func Supply(raw []byte) (issued, total int) {
	s := strings.ReplaceAll(string(raw), "&nbsp;", " ")
	s = normalize(s)
	m := rxQty.FindStringSubmatch(s)
	if len(m) == 3 {
		return parseDigits(m[1]), parseDigits(m[2])
	}
	return 0, 0
}

func extractOwner(blob string) types.Owner {
	if m := rxWallet.FindStringSubmatch(blob); len(m) == 2 {
		return types.Owner{BlockchainAddr: m[1]}
	}

	chunk := ownerChunk(blob)
	if chunk == "" {
		return types.Owner{}
	}

	if strings.Contains(chunk, "Deleted Account") {
		return types.Owner{Nickname: "Deleted Account"}
	}

	username := ""
	if m := rxOwnerHref.FindStringSubmatch(chunk); len(m) == 2 {
		username = m[1]
	}

	spanText := lastSpanText(chunk)

	if spanText == "" && username == "" {
		return types.Owner{Hidden: true}
	}
	if spanText == "" {
		return types.Owner{Username: username}
	}

	nick := cleanText(spanText)

	if nick == "" {
		if username != "" {
			return types.Owner{Username: username}
		}
		return types.Owner{Hidden: true}
	}

	return types.Owner{Username: username, Nickname: nick}
}

func lastSpanText(chunk string) string {
	rx := regexp.MustCompile(`<span([^>]*)>(.*?)</span>`)
	hits := rx.FindAllStringSubmatch(chunk, -1)
	for i := len(hits) - 1; i >= 0; i-- {
		attrs := hits[i][1]
		if strings.Contains(attrs, `class=`) {
			continue
		}
		if !strings.Contains(attrs, `dir=`) {
			continue
		}
		return hits[i][2]
	}
	return ""
}

func ownerChunk(blob string) string {
	needle := `<th>Owner</th>`
	idx := strings.Index(blob, needle)
	if idx == -1 {
		needle = "tgme_gift_owner"
		idx = strings.Index(blob, needle)
		if idx == -1 {
			return ""
		}
	}
	end := min(idx+1000, len(blob))
	chunk := blob[idx:end]
	if closeRow := strings.Index(chunk, "</tr>"); closeRow != -1 {
		return chunk[:closeRow]
	}
	return chunk
}

func cleanText(s string) string {
	s = stripTags(s)
	var out strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) {
			continue
		}
		if isEmojiRune(r) {
			continue
		}
		out.WriteRune(r)
	}
	return strings.TrimSpace(out.String())
}

func stripTags(s string) string {
	var out strings.Builder
	inside := false
	for _, r := range s {
		switch {
		case r == '<':
			inside = true
		case r == '>':
			inside = false
		case !inside:
			out.WriteRune(r)
		}
	}
	return out.String()
}

func isEmojiRune(r rune) bool {
	if r == 0x200D {
		return true
	}
	if r == 0xFE0F {
		return true
	}
	if r >= 0x1F000 && r <= 0x1FFFF {
		return true
	}
	if r >= 0x2600 && r <= 0x27BF {
		return true
	}
	if r >= 0x1F300 && r <= 0x1F9FF {
		return true
	}
	return false
}

func extractGifted(blob string) (from, to, at string) {
	idx := strings.Index(blob, "Gifted by")
	if idx == -1 {
		return
	}
	chunk := blob[idx:min(idx+600, len(blob))]
	hits := rxGiftedHref.FindAllStringSubmatch(chunk, 2)
	if len(hits) > 0 {
		from = hits[0][1]
	}
	if len(hits) > 1 {
		to = hits[1][1]
	}
	if m := rxGiftedDate.FindStringSubmatch(chunk); len(m) > 1 {
		at = strings.TrimSpace(m[1])
	}
	return
}

func extractTrait(flat string, rx *regexp.Regexp) (string, string) {
	m := rx.FindStringSubmatch(flat)
	if len(m) == 3 {
		return strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
	}
	return "", ""
}

func isJunkTitle(s string) bool {
	low := strings.ToLower(strings.TrimSpace(s))
	for _, j := range junkTitles {
		if low == j {
			return true
		}
	}
	return false
}

func ogTitle(doc *goquery.Document) string {
	if v, ok := doc.Find(`meta[property="og:title"]`).Attr("content"); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

func normalize(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.ReplaceAll(s, "\r", "")
	return strings.TrimSpace(s)
}

func looksLike404(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, "page not found") || strings.Contains(s, "404")
}

func dropHash(s string) string {
	if m := rxTitle.FindStringSubmatch(s); len(m) == 3 {
		return strings.TrimSpace(m[1])
	}
	return strings.TrimSpace(s)
}

func parseDigits(s string) int {
	n := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			n = n*10 + int(r-'0')
		}
	}
	return n
}

func sprint(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [32]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

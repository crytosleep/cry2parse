package scan

import (
	"context"
	"strings"

	"cry2parse/internal/fetch"
	"cry2parse/internal/links"
	"cry2parse/internal/parse"
)

func Supply(ctx context.Context, cl *fetch.Cli, l links.Link) (int, error) {
	b, _, err := cl.Get(ctx, nftURL(l.Slug, 1))
	if err != nil {
		return 0, err
	}

	issued, _ := parse.Supply(b)
	if issued > 0 {
		return issued, nil
	}

	return bsearchMax(ctx, cl, l.Slug)
}

func bsearchMax(ctx context.Context, cl *fetch.Cli, slug string) (int, error) {
	lo, hi := 0, 1
	for hi < 1<<30 {
		alive, err := probe(ctx, cl, slug, hi)
		if err != nil {
			return 0, err
		}
		if !alive {
			break
		}
		lo = hi
		hi <<= 1
	}
	for lo+1 < hi {
		mid := lo + (hi-lo)/2
		alive, err := probe(ctx, cl, slug, mid)
		if err != nil {
			return 0, err
		}
		if alive {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo, nil
}

func probe(ctx context.Context, cl *fetch.Cli, slug string, id int) (bool, error) {
	b, s, err := cl.Get(ctx, nftURL(slug, id))
	if err != nil {
		if s == 404 {
			return false, nil
		}
		return false, err
	}
	issued, _ := parse.Supply(b)
	if issued == 0 && looksGone(b) {
		return false, nil
	}
	return true, nil
}

func nftURL(slug string, id int) string {
	return "https://t.me/nft/" + slug + "-" + itoa(id)
}

func looksGone(b []byte) bool {
	s := strings.ToLower(string(b))
	return strings.Contains(s, "page not found") || strings.Contains(s, "not found") || strings.Contains(s, "404")
}

func MatchBackground(b, filter string) bool {
	if filter == "" {
		return true
	}
	b = strings.ToLower(strings.TrimSpace(b))
	filter = strings.ToLower(strings.TrimSpace(filter))
	return b == filter
}

func MatchModel(slug, filter string) bool {
	if filter == "" {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(slug), strings.TrimSpace(filter))
}

func itoa(n int) string {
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

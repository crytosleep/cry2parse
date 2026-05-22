package progressbar

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

type Option func(*ProgressBar)

type ProgressBar struct {
	mu    sync.Mutex
	total int
	cur   int
	w     io.Writer
	desc  string
}

func NewOptions(total int, opts ...Option) *ProgressBar {
	p := &ProgressBar{total: total, w: os.Stderr}
	for _, o := range opts {
		if o != nil {
			o(p)
		}
	}
	if p.w == nil {
		p.w = os.Stderr
	}
	return p
}

func OptionSetWriter(w io.Writer) Option {
	return func(p *ProgressBar) { p.w = w }
}

func OptionSetDescription(s string) Option {
	return func(p *ProgressBar) { p.desc = s }
}

func OptionSetWidth(_ int) Option {
	return func(*ProgressBar) {}
}

func OptionShowCount() Option {
	return func(*ProgressBar) {}
}

func OptionThrottle(_ time.Duration) Option {
	return func(*ProgressBar) {}
}

func OptionClearOnFinish() Option {
	return func(*ProgressBar) {}
}

func (p *ProgressBar) Add(n int) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.cur += n
	if p.w != nil && p.total > 0 {
		_, _ = fmt.Fprintf(p.w, "\r%s %d/%d", p.desc, p.cur, p.total)
	}
	return nil
}

func (p *ProgressBar) Finish() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.w != nil {
		_, _ = fmt.Fprintln(p.w)
	}
}

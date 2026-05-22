package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"cry2parse/internal/fetch"
	"cry2parse/internal/links"
	"cry2parse/internal/parse"
	"cry2parse/internal/scan"
	"cry2parse/internal/store"
	"cry2parse/internal/types"
	"github.com/schollz/progressbar/v3"
)

type Cfg struct {
	Model      string
	Background string
	Full       bool
	Output     string
	Stderr     io.Writer
}

type digests struct {
	total     int64
	withOwner int64
	onchain   int64
	deleted   int64
	hidden    int64
	bgHits    int64
}

func Run(ctx context.Context, cfg Cfg) error {
	if cfg.Stderr == nil {
		cfg.Stderr = os.Stderr
	}

	linksFile, err := resolveLinksFile()
	if err != nil {
		return fmt.Errorf("gift-links.txt не найден: %w", err)
	}

	catalog, err := links.Load(linksFile)
	if err != nil {
		return fmt.Errorf("загрузка ссылок: %w", err)
	}

	targets := links.Select(catalog, cfg.Model)
	if len(targets) == 0 {
		return fmt.Errorf("модель %q не найдена в gift-links.txt", cfg.Model)
	}

	outPath := cfg.Output
	if outPath == "" {
		outPath = buildOutputPath(cfg.Model, cfg.Background)
	}

	if dir := filepath.Dir(outPath); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("создание директории: %w", err)
		}
	}

	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("создание файла: %w", err)
	}
	defer f.Close()

	vault := store.NewVault(f)
	if err := vault.Open(); err != nil {
		return err
	}
	defer vault.Close()

	spider := fetch.New()
	goroutines := clamp(runtime.GOMAXPROCS(0)*8, 8, 128)

	var stats digests

	for _, target := range targets {
		if !scan.MatchModel(target.Slug, cfg.Model) {
			continue
		}

		ceiling, err := scan.Supply(ctx, spider, target)
		if err != nil {
			return fmt.Errorf("саплай-скан: %w", err)
		}
		if ceiling <= 0 {
			continue
		}

		fmt.Fprintf(cfg.Stderr, "найдено %d подарков, сканирую...\n", ceiling)

		bar := progressbar.NewOptions(ceiling,
			progressbar.OptionSetWriter(cfg.Stderr),
			progressbar.OptionSetDescription(target.Name),
			progressbar.OptionSetWidth(28),
			progressbar.OptionShowCount(),
			progressbar.OptionThrottle(65*time.Millisecond),
			progressbar.OptionClearOnFinish(),
		)

		queue   := make(chan int, goroutines*2)
		harvest := make(chan types.Gift, goroutines*2)
		errc    := make(chan error, 1)

		var wg sync.WaitGroup
		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for id := range queue {
					raw, status, fetchErr := spider.Get(ctx, nftURL(target.Slug, id))
					if fetchErr != nil {
						if status == 404 {
							_ = bar.Add(1)
							continue
						}
						select {
						case errc <- fetchErr:
						default:
						}
						_ = bar.Add(1)
						continue
					}
					gift, ok := parse.Parse(raw, nftURL(target.Slug, id), target.Slug, id, target.Name, cfg.Full)
					if ok && scan.MatchBackground(gift.Background, cfg.Background) {
						harvest <- gift
					}
					_ = bar.Add(1)
				}
			}()
		}

		go func() {
			wg.Wait()
			close(harvest)
		}()

		go func() {
			for id := 1; id <= ceiling; id++ {
				select {
				case <-ctx.Done():
					close(queue)
					return
				case queue <- id:
				}
			}
			close(queue)
		}()

		for g := range harvest {
			if err := vault.Drop(g); err != nil {
				return err
			}
			atomic.AddInt64(&stats.total, 1)
			if cfg.Background != "" {
				atomic.AddInt64(&stats.bgHits, 1)
			}
			switch {
			case g.Owner.BlockchainAddr != "":
				atomic.AddInt64(&stats.onchain, 1)
			case g.Owner.Nickname == "Deleted Account":
				atomic.AddInt64(&stats.deleted, 1)
			case g.Owner.Hidden:
				atomic.AddInt64(&stats.hidden, 1)
			case g.Owner.Username != "" || g.Owner.Nickname != "":
				atomic.AddInt64(&stats.withOwner, 1)
			}
		}

		bar.Finish()

		select {
		case e := <-errc:
			if e != nil {
				return e
			}
		default:
		}
	}

	printReport(cfg.Stderr, cfg.Background, outPath, &stats)
	return nil
}

func printReport(w io.Writer, bgFilter, outPath string, s *digests) {
	fmt.Fprintln(w)
	report := fmt.Sprintf("  Всего: %d | Ончейн: %d | Удалённые: %d", s.total, s.onchain, s.deleted)
	if bgFilter != "" {
		report += fmt.Sprintf(" | Фон [%s]: %d", bgFilter, s.bgHits)
	}
	fmt.Fprintln(w, report)
	fmt.Fprintf(w, "  Файл: %s\n", outPath)
}

func resolveLinksFile() (string, error) {
	spots := []string{
		"gift-links.txt",
		filepath.Join(filepath.Dir(os.Args[0]), "gift-links.txt"),
	}
	for _, p := range spots {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("искал тут: %v", spots)
}

func nftURL(slug string, id int) string {
	return "https://t.me/nft/" + slug + "-" + itoa(id)
}

func buildOutputPath(model, bg string) string {
	stamp := time.Now().Format("20060102_150405")
	base := model
	if base == "" {
		base = "all"
	}
	if bg != "" {
		base += "_" + bg
	}
	return base + "_" + stamp + ".json"
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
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

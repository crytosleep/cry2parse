# cry2parse

Telegram gift scraper. Hits `t.me/nft/<slug>-<id>`, extracts traits, owner, and metadata, dumps clean JSON.

## install

```bash
git clone https://github.com/crytosleep/cry2parse
cd cry2parse
go build -o c2p.exe ./cmd/cry2parse
```

Requires Go 1.23+.

## usage

```bash
# Parse a full collection → auto-saves to <model>_<date>.json
c2p.exe start --model iongem

# Filter by background
c2p.exe start --model iongem --background black

# Custom output path
c2p.exe start --model iongem --output ./out/iongem.json

# Include gifted-by metadata
c2p.exe start --model iongem --full
```

Output is always a valid JSON array written to a file. Nothing goes to stdout. Progress bar renders to stderr.

## Output format

```json
[
  {
    "id": 1,
    "model_slug": "iongem",
    "gift_name": "Ion Gem",
    "model": "Ion Gem",
    "model_rarity": "5.12%",
    "pattern": "Crystal",
    "pattern_rarity": "3.44%",
    "background": "Black",
    "background_rarity": "8.91%",
    "full_url": "https://t.me/nft/iongem-1",
    "animation_url": "https://nft.fragment.com/gift/iongem-1.tgs",
    "owner": {
      "username": "pavel",
      "nickname": "Pavel Durov"
    },
    "parsed_at": "2026-05-23T10:00:00Z"
  }
]
```

## Project layout

```
cmd/cry2parse/      → entrypoint + CLI flags
internal/
  app/              → orchestrator (workers, progress, output routing)
  fetch/            → HTTP client with retry + UA rotation
  links/            → gift-links.txt loader + slug helpers
  parse/            → HTML → Gift struct
  scan/             → supply detection + background/model filters
  store/            → JSON array writer
  types/            → Gift + Owner types
third_party/        → vendored deps (cobra, goquery, progressbar)
```

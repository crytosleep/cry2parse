package store

import (
	"encoding/json"
	"io"
	"sync"

	"cry2parse/internal/types"
)

type Vault struct {
	mu    sync.Mutex
	enc   *json.Encoder
	first bool
	w     io.Writer
}

func NewVault(w io.Writer) *Vault {
	v := &Vault{w: w, first: true}
	v.enc = json.NewEncoder(w)
	return v
}

func (v *Vault) Open() error {
	_, err := v.w.Write([]byte("[\n"))
	return err
}

func (v *Vault) Drop(g types.Gift) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if !v.first {
		if _, err := v.w.Write([]byte(",\n")); err != nil {
			return err
		}
	}
	v.first = false

	b, err := json.MarshalIndent(g, "  ", "  ")
	if err != nil {
		return err
	}
	_, err = v.w.Write(append([]byte("  "), b...))
	return err
}

func (v *Vault) Close() error {
	_, err := v.w.Write([]byte("\n]\n"))
	return err
}

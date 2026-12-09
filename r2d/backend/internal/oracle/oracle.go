package oracle

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"sync"

	"github.com/Gilfoyle3301/internal/proto"
	"github.com/Gilfoyle3301/internal/sign"
)

const (
	maxArchiveRecords = 4096
	maxFlagsPerSector = 1024
)

type ScanRecord struct {
	Proposal  proto.Proposal `json:"proposal"`
	Signature sign.Signature `json:"signature"`
}

type FlagEntry struct {
	Token string `json:"token"`
	Flag  string `json:"flag"`
}

type Oracle struct {
	mu      sync.RWMutex
	priv    *sign.PrivateKey
	nonce   sign.NonceSource
	archive []ScanRecord
	flags   map[string][]FlagEntry
	path    string
}

type persistentState struct {
	D     string                 `json:"d"`
	Flags map[string][]FlagEntry `json:"entries"`
}

func New(ns sign.NonceSource) (*Oracle, error) {
	return open(ns, "")
}

func Open(ns sign.NonceSource, path string) (*Oracle, error) {
	return open(ns, path)
}

func open(ns sign.NonceSource, path string) (*Oracle, error) {
	if path != "" {
		data, err := os.ReadFile(path)
		if err == nil {
			var state persistentState
			if err := json.Unmarshal(data, &state); err != nil {
				return nil, fmt.Errorf("decode state: %w", err)
			}
			d, ok := new(big.Int).SetString(state.D, 10)
			if !ok || d.Sign() <= 0 {
				return nil, errors.New("decode state: invalid private key")
			}
			flags := state.Flags
			if flags == nil {
				flags = map[string][]FlagEntry{}
			}
			return &Oracle{priv: sign.PrivFromD(d), nonce: ns, flags: flags, path: path}, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("read state: %w", err)
		}
	}
	priv, err := sign.GenerateKey()
	if err != nil {
		return nil, err
	}
	o := &Oracle{priv: priv, nonce: ns, flags: map[string][]FlagEntry{}, path: path}
	if path != "" {
		o.mu.Lock()
		err = o.persistLocked()
		o.mu.Unlock()
		if err != nil {
			return nil, err
		}
	}
	return o, nil
}

func (o *Oracle) persistLocked() error {
	if o.path == "" {
		return nil
	}
	dir := filepath.Dir(o.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	state := persistentState{D: o.priv.D.String(), Flags: o.flags}
	f, err := os.CreateTemp(dir, ".oracle-state-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if err := json.NewEncoder(f).Encode(state); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, o.path)
}

func (o *Oracle) PublicKey() sign.PublicKey { return o.priv.PublicKey }

func (o *Oracle) SignScan(p proto.Proposal) (ScanRecord, error) {
	sig, err := o.priv.Sign(p.Hash(), p.Terrain, o.nonce)
	if err != nil {
		return ScanRecord{}, err
	}
	rec := ScanRecord{Proposal: p, Signature: sig}
	o.mu.Lock()
	if len(o.archive) == maxArchiveRecords {
		copy(o.archive, o.archive[1:])
		o.archive[len(o.archive)-1] = rec
	} else {
		o.archive = append(o.archive, rec)
	}
	o.mu.Unlock()
	return rec, nil
}

func (o *Oracle) Archive() []ScanRecord {
	o.mu.RLock()
	defer o.mu.RUnlock()
	out := make([]ScanRecord, len(o.archive))
	copy(out, o.archive)
	return out
}

func (o *Oracle) PlaceFlag(sectorID, ownerToken, flag string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	previous := o.flags[sectorID]
	next := append(previous, FlagEntry{Token: ownerToken, Flag: flag})
	if len(next) > maxFlagsPerSector {
		next = next[len(next)-maxFlagsPerSector:]
	}
	o.flags[sectorID] = next
	if err := o.persistLocked(); err != nil {
		o.flags[sectorID] = previous
		return err
	}
	return nil
}

func (o *Oracle) FlagsForToken(sectorID, ownerToken string) []string {
	if ownerToken == "" {
		return []string{}
	}
	o.mu.RLock()
	defer o.mu.RUnlock()
	entries := o.flags[sectorID]
	out := []string{}
	for _, e := range entries {
		if subtle.ConstantTimeCompare([]byte(e.Token), []byte(ownerToken)) == 1 {
			out = append(out, e.Flag)
		}
	}
	return out
}

func (o *Oracle) FlagsAt(sectorID string) []string {
	o.mu.RLock()
	defer o.mu.RUnlock()
	entries := o.flags[sectorID]
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Flag
	}
	return out
}

func (o *Oracle) Steal(p proto.Proposal, sig sign.Signature) (string, error) {
	if p.Action != proto.ActionSteal {
		return "", fmt.Errorf("action must be %q", proto.ActionSteal)
	}
	if !o.priv.PublicKey.Verify(p.Hash(), sig) {
		return "", fmt.Errorf("invalid signature: requires signed authorization")
	}
	sectorID := fmt.Sprintf("hex_q%d_r%d", p.Q, p.R)
	o.mu.RLock()
	entries := o.flags[sectorID]
	o.mu.RUnlock()
	if len(entries) == 0 {
		return "", fmt.Errorf("no flag in %s", sectorID)
	}
	return entries[len(entries)-1].Flag, nil
}

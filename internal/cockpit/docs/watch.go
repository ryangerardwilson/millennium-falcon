package docs

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"time"
)

// defaultWatchEvery is how often an open document is checked for :w saves while
// the editor is running.
const defaultWatchEvery = 250 * time.Millisecond

type liveSaveResult struct {
	lastUploaded []byte
	hasPending   bool
	uploaded     bool
}

type liveSaver struct {
	cancel context.CancelFunc
	done   chan liveSaveResult
}

func (m *model) startLiveSave(key, dir, local string, initial []byte, hasPending bool) *liveSaver {
	interval := m.watchEvery
	if interval <= 0 {
		interval = defaultWatchEvery
	}
	ctx, cancel := context.WithCancel(context.Background())
	ls := &liveSaver{
		cancel: cancel,
		done:   make(chan liveSaveResult, 1),
	}
	st, ob := m.store, m.outbox
	snap := filepath.Join(dir, ".upload-snap")
	go func() {
		ls.done <- runLiveSave(ctx, interval, st, ob, key, local, snap, initial, hasPending)
	}()
	return ls
}

func (ls *liveSaver) stop() liveSaveResult {
	ls.cancel()
	return <-ls.done
}

func runLiveSave(ctx context.Context, interval time.Duration, st docStore, ob outbox, key, local, snap string, initial []byte, hasPending bool) liveSaveResult {
	res := liveSaveResult{
		lastUploaded: append([]byte(nil), initial...),
		hasPending:   hasPending,
	}
	var lastFailed []byte
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return res
		case <-ticker.C:
			cur, err := os.ReadFile(local)
			if err != nil {
				continue
			}
			if bytes.Equal(cur, res.lastUploaded) && !res.hasPending {
				continue
			}
			if lastFailed != nil && bytes.Equal(cur, lastFailed) {
				continue
			}
			if bytes.Equal(cur, res.lastUploaded) && res.hasPending && lastFailed == nil {
				// Pending file opened without edits yet; wait for an explicit write or exit.
				continue
			}
			if err := os.WriteFile(snap, cur, 0o600); err != nil {
				continue
			}
			putCtx, cancel := context.WithTimeout(ctx, opTimeout)
			putErr := st.put(putCtx, snap, key)
			cancel()
			_ = os.Remove(snap)
			if putErr != nil {
				if ctx.Err() != nil {
					return res
				}
				lastFailed = append([]byte(nil), cur...)
				if _, saveErr := ob.save(key, local); saveErr == nil {
					res.hasPending = true
				}
				continue
			}
			lastFailed = nil
			res.lastUploaded = append([]byte(nil), cur...)
			res.uploaded = true
			if res.hasPending {
				_ = ob.remove(key)
				res.hasPending = false
			}
		}
	}
}

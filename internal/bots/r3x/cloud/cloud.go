// Package cloud keeps the musica library in the nebula s3 bucket music.
// The local music directory is the playback cache. A missing local track is
// pulled from the bucket, and a local track is put when the bucket lacks it
// or the sizes differ.
package cloud

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r3x/library"
)

const bucket = "music"

// Sync makes the local music directory and the music bucket match. A failed
// nebula call is returned; the caller may keep playing the local cache.
func Sync(musicDir string) error {
	if musicDir == "" {
		return fmt.Errorf("music directory is empty")
	}
	if err := os.MkdirAll(musicDir, 0o755); err != nil {
		return err
	}
	if err := ensureBucket(); err != nil {
		return err
	}
	remote, err := listRemote()
	if err != nil {
		return err
	}
	local, err := listLocal(musicDir)
	if err != nil {
		return err
	}
	for key, size := range local {
		if remote[key] == size {
			continue
		}
		if err := nebula("s3", "put", filepath.Join(musicDir, filepath.FromSlash(key)), "s3://"+bucket+"/"+key); err != nil {
			return err
		}
	}
	for key := range remote {
		if _, ok := local[key]; ok {
			continue
		}
		dest := filepath.Join(musicDir, filepath.FromSlash(key))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := nebula("s3", "get", "s3://"+bucket+"/"+key, dest); err != nil {
			return err
		}
	}
	return nil
}

// Put stores one local track in the bucket.
func Put(musicDir, path string) error {
	rel, err := filepath.Rel(musicDir, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return fmt.Errorf("%s is outside %s", path, musicDir)
	}
	if err := ensureBucket(); err != nil {
		return err
	}
	return nebula("s3", "put", path, "s3://"+bucket+"/"+filepath.ToSlash(rel))
}

func ensureBucket() error {
	return nebula("s3", "make", "bucket", bucket)
}

func listRemote() (map[string]int64, error) {
	out, err := exec.Command("nebula", "s3", "list", "s3://"+bucket).Output()
	if err != nil {
		return nil, fmt.Errorf("nebula s3 list: %w", err)
	}
	found := map[string]int64{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		fields := strings.SplitN(line, " ", 2)
		if len(fields) != 2 {
			continue
		}
		key := strings.TrimPrefix(fields[1], "s3://"+bucket+"/")
		if library.IsSupportedTrack(key) {
			var size int64
			fmt.Sscanf(fields[0], "%d", &size)
			found[key] = size
		}
	}
	return found, nil
}

func listLocal(musicDir string) (map[string]int64, error) {
	found := map[string]int64{}
	err := filepath.WalkDir(musicDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !library.IsSupportedTrack(path) {
			return err
		}
		rel, err := filepath.Rel(musicDir, path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		found[filepath.ToSlash(rel)] = info.Size()
		return nil
	})
	return found, err
}

func nebula(args ...string) error {
	cmd := exec.Command("nebula", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("nebula %s: %s", strings.Join(args, " "), msg)
	}
	return nil
}

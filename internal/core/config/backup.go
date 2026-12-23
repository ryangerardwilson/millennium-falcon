package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

const (
	// BackupBucket is the Nebula S3 bucket storing durable Millennium Falcon backups.
	BackupBucket = "backups"
	// BackupPrefix is the S3 key prefix for ~/.mf/config/.
	BackupPrefix = "mf-config"
)

// S3Client is the narrow Nebula S3 interface used by Backup and Restore.
type S3Client interface {
	Put(localPath, uri string) error
	Get(uri, localPath string) error
	List(uri string) ([]string, error)
}

// NebulaS3 shells out to the installed nebula CLI.
type NebulaS3 struct {
	Bin string
}

func (n NebulaS3) bin() string {
	if strings.TrimSpace(n.Bin) != "" {
		return n.Bin
	}
	return "nebula"
}

func (n NebulaS3) Put(localPath, uri string) error {
	out, err := exec.Command(n.bin(), "s3", "put", localPath, uri).CombinedOutput()
	if err != nil {
		return fmt.Errorf("nebula s3 put %s: %s", uri, strings.TrimSpace(string(out)))
	}
	return nil
}

func (n NebulaS3) Get(uri, localPath string) error {
	out, err := exec.Command(n.bin(), "s3", "get", uri, localPath).CombinedOutput()
	if err != nil {
		return fmt.Errorf("nebula s3 get %s: %s", uri, strings.TrimSpace(string(out)))
	}
	return nil
}

func (n NebulaS3) List(uri string) ([]string, error) {
	out, err := exec.Command(n.bin(), "s3", "list", uri).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("nebula s3 list %s: %s", uri, strings.TrimSpace(string(out)))
	}
	var keys []string
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		key := fields[len(fields)-1]
		if key != "" {
			keys = append(keys, key)
		}
	}
	return keys, nil
}

// Backup validates ~/.mf/config/, ensures zero secrets exist inside it, and
// uploads every config file to s3://backups/mf-config/<rel>.
func Backup(layout paths.Layout, s3 S3Client) ([]string, error) {
	if err := ValidateAll(layout); err != nil {
		return nil, err
	}
	cfgDir := layout.ConfigDir()
	if _, err := os.Stat(cfgDir); errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("config directory %s does not exist", cfgDir)
	}
	var rels []string
	err := filepath.WalkDir(cfgDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		rel, err := filepath.Rel(cfgDir, path)
		if err != nil {
			return err
		}
		rels = append(rels, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(rels)
	for _, rel := range rels {
		uri := fmt.Sprintf("s3://%s/%s/%s", BackupBucket, BackupPrefix, rel)
		if err := s3.Put(filepath.Join(cfgDir, filepath.FromSlash(rel)), uri); err != nil {
			return nil, err
		}
	}
	return rels, nil
}

// Restore downloads s3://backups/mf-config/* into ~/.mf/config/ and validates
// the restored tree.
func Restore(layout paths.Layout, s3 S3Client) ([]string, error) {
	keys, err := s3.List(fmt.Sprintf("s3://%s", BackupBucket))
	if err != nil {
		return nil, err
	}
	prefix := BackupPrefix + "/"
	var restored []string
	for _, key := range keys {
		if !strings.HasPrefix(key, prefix) {
			continue
		}
		rel := strings.TrimPrefix(key, prefix)
		if rel == "" || strings.Contains(rel, "..") || strings.HasPrefix(rel, "/") {
			continue
		}
		dest := filepath.Join(layout.ConfigDir(), filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return nil, err
		}
		uri := fmt.Sprintf("s3://%s/%s", BackupBucket, key)
		if err := s3.Get(uri, dest); err != nil {
			return nil, err
		}
		restored = append(restored, rel)
	}
	sort.Strings(restored)
	if len(restored) > 0 {
		if err := ValidateAll(layout); err != nil {
			return nil, err
		}
	}
	return restored, nil
}

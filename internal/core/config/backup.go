package config

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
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
	// BackupKey is the atomic tar.gz object storing ~/.mf/config/.
	BackupKey = "mf-config.tar.gz"
)

// S3Client is the narrow Nebula S3 interface used by Backup and Restore.
type S3Client interface {
	Put(localPath, uri string) error
	Get(uri, localPath string) error
	List(uri string) ([]string, error)
}

// LocalS3 stores objects on the local filesystem under Dir, providing a
// non-test local-development substitute for Nebula S3 (LD-2) when
// MF_LOCAL_S3_DIR is set.
type LocalS3 struct {
	Dir string
}

func (l LocalS3) resolve(uri string) (string, error) {
	trimmed := strings.TrimPrefix(strings.TrimSpace(uri), "s3://")
	clean := filepath.Clean(filepath.FromSlash(trimmed))
	if clean == "." || clean == "" || filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
		return "", fmt.Errorf("local s3: unsafe uri %q", uri)
	}
	return filepath.Join(l.Dir, clean), nil
}

func (l LocalS3) Put(localPath, uri string) error {
	dst, err := l.resolve(uri)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(localPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

func (l LocalS3) Get(uri, localPath string) error {
	src, err := l.resolve(uri)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(localPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(localPath, data, 0o600)
}

func (l LocalS3) List(uri string) ([]string, error) {
	base, err := l.resolve(uri)
	if err != nil {
		return nil, err
	}
	var keys []string
	err = filepath.WalkDir(base, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if errors.Is(walkErr, os.ErrNotExist) {
				return nil
			}
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(l.Dir, path)
		if err != nil {
			return err
		}
		keys = append(keys, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(keys)
	return keys, err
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
		if key := fields[len(fields)-1]; key != "" {
			keys = append(keys, key)
		}
	}
	return keys, nil
}

// Backup validates ~/.mf/config/, ensures zero secrets exist inside it, packs
// it into one deterministic tar.gz archive, and uploads s3://backups/mf-config.tar.gz.
func Backup(layout paths.Layout, s3 S3Client) ([]string, error) {
	if err := ValidateAll(layout); err != nil {
		return nil, err
	}
	cfgDir := layout.ConfigDir()
	if _, err := os.Stat(cfgDir); errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("config directory %s does not exist", cfgDir)
	}
	rels, err := listConfigFiles(cfgDir)
	if err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp("", "mf-config-*.tar.gz")
	if err != nil {
		return nil, err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if err := writeTarGz(tmp, cfgDir, rels); err != nil {
		_ = tmp.Close()
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	uri := fmt.Sprintf("s3://%s/%s", BackupBucket, BackupKey)
	if err := s3.Put(tmpPath, uri); err != nil {
		return nil, err
	}
	return rels, nil
}

// Restore downloads s3://backups/mf-config.tar.gz, extracts it into
// ~/.mf/config/, and validates the restored tree.
func Restore(layout paths.Layout, s3 S3Client) ([]string, error) {
	tmp, err := os.CreateTemp("", "mf-config-restore-*.tar.gz")
	if err != nil {
		return nil, err
	}
	tmpPath := tmp.Name()
	_ = tmp.Close()
	defer os.Remove(tmpPath)

	uri := fmt.Sprintf("s3://%s/%s", BackupBucket, BackupKey)
	if err := s3.Get(uri, tmpPath); err != nil {
		return nil, err
	}
	restored, err := extractTarGz(tmpPath, layout.ConfigDir())
	if err != nil {
		return nil, err
	}
	if len(restored) > 0 {
		if err := ValidateAll(layout); err != nil {
			return nil, err
		}
	}
	return restored, nil
}

func listConfigFiles(cfgDir string) ([]string, error) {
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
	sort.Strings(rels)
	return rels, err
}

func writeTarGz(w io.Writer, cfgDir string, rels []string) error {
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	for _, rel := range rels {
		full := filepath.Join(cfgDir, filepath.FromSlash(rel))
		data, err := os.ReadFile(full)
		if err != nil {
			return err
		}
		hdr := &tar.Header{
			Name: rel,
			Mode: 0o644,
			Size: int64(len(data)),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if _, err := tw.Write(data); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

func extractTarGz(archivePath, dstDir string) ([]string, error) {
	f, err := os.Open(archivePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var restored []string
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		clean := filepath.Clean(hdr.Name)
		if clean == "." || strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
			return nil, fmt.Errorf("refusing unsafe archive path %q", hdr.Name)
		}
		dest := filepath.Join(dstDir, filepath.FromSlash(clean))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return nil, err
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			return nil, err
		}
		restored = append(restored, filepath.ToSlash(clean))
	}
	sort.Strings(restored)
	return restored, nil
}

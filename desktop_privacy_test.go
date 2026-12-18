package tesseract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesktopTreeHasNoEnvironment(t *testing.T) {
	root := "desktop"
	banned := []string{"/home/ryan", "Wiom", "wiom", "op://", "Excellence Directory", "American Dream"}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(body)
		for _, word := range banned {
			if strings.Contains(text, word) {
				t.Errorf("%s contains %q", path, word)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	installer, err := os.ReadFile("install.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, word := range banned {
		if strings.Contains(string(installer), word) {
			t.Errorf("install.sh contains %q", word)
		}
	}
}

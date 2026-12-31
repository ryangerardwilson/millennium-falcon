package contract_test

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// TestOpenAPIContractIsValidAndInSync fails if openapi/openapi.yaml violates
// AP-1..AP-12 or if generated client/server contract files have drifted (AP-6).
func TestOpenAPIContractIsValidAndInSync(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(
		"go", "run", "./tools/oapigen",
		"-check",
		"-spec", filepath.Join(root, "openapi", "openapi.yaml"),
		"-client", filepath.Join(root, "internal", "bots", "c3po", "contract", "contract_gen.go"),
		"-server", filepath.Join(root, "bots", "c3po", "site", "internal", "contract", "contract_gen.go"),
	)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("oapigen -check failed: %v\n%s", err, out)
	}
}

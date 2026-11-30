package result_test

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	"github.com/coupling-dev/archfit-app/internal/wire/result"
)

func TestDecodeReleasedEngine010(t *testing.T) {
	const dir = "testdata/v0.10.0/"
	raw := read(t, dir+"pass.json")
	if line := fmt.Sprintf("%x  pass.json\n", sha256.Sum256(raw)); !strings.Contains(string(read(t, dir+"SCHEMA_SOURCE")), line) {
		t.Fatal("released result does not match its source hash")
	}
	r, err := result.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if r.Engine != "0.10.0" || r.Status != result.StatusPass {
		t.Fatalf("unexpected version or verdict: %s %s", r.Engine, r.Status)
	}
}

package gate

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/coupling-dev/archfit-app/internal/gate/ingest"
	"github.com/coupling-dev/archfit-app/internal/wire/manifest"
)

// TestUpload4UsesShippedManifest exercises each listed release through the real
// upload path. A changed digest must not qualify even when the Action matches.
func TestUpload4UsesShippedManifest(t *testing.T) {
	raw, err := os.ReadFile("../wire/manifest/manifest4.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Engines []struct {
			Version string            `json:"engine_version"`
			Images  map[string]string `json:"images"`
			Actions []string          `json:"action_commits"`
		} `json:"engines"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.Engines) == 0 {
		t.Fatal("shipped manifest lists no engines")
	}
	for _, e := range file.Engines {
		for platform, digest := range e.Images {
			for _, action := range e.Actions {
				t.Run(e.Version+"/"+platform+"/"+action, func(t *testing.T) {
					for _, tc := range []struct{ name, image, status, reason string }{
						{"listed digest", digest, "pass", ""},
						{"wrong digest", wrongReleaseDigest(digest), "unknown", reasonUnknownEngine},
					} {
						t.Run(tc.name, func(t *testing.T) {
							w := newWorld4(t)
							w.gate.v4.engineApproved, w.gate.v4.actionApproved = manifest.EngineApproved, manifest.ActionApproved
							pinned := workflow4(action, "")
							w.setFile(w.shop, testBranch, ingest.WorkflowPath, pinned)
							p := w.openPull(w.shop, 7)
							s := w.spec4(p, "pass")
							s.env.EngineVersion, s.env.ImageDigest, s.env.Platform = e.Version, tc.image, platform
							s.result["engine"] = strings.TrimPrefix(e.Version, "v")
							w.setFile(w.shop, s.claims.SHA, ingest.WorkflowPath, pinned)
							w.wantStatus(w.send4(s), tc.status, tc.reason)
						})
					}
				})
			}
		}
	}
}

func wrongReleaseDigest(digest string) string {
	last := "0"
	if strings.HasSuffix(digest, last) {
		last = "1"
	}
	return digest[:len(digest)-1] + last
}

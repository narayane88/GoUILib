package assets

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// StaticManifest lists the immutable content-hashed filenames and SRI hashes produced by WriteStaticDir.
type StaticManifest struct {
	CSS     string `json:"css"`
	JS      string `json:"js"`
	CSSHash string `json:"cssHash"`
	JSHash  string `json:"jsHash"`
	CSSSRI  string `json:"cssSri"`
	JSSRI   string `json:"jsSri"`
}

func shortSHA256(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])[:10]
}

func sriSHA384(content string) string {
	sum := sha512.Sum384([]byte(content))
	return "sha384-" + base64.StdEncoding.EncodeToString(sum[:])
}

// WriteStaticDir writes immutable SHA-256 content-hashed gouilib.<hash>.css,
// gouilib.<hash>.js, and manifest.json (with sha384 SRI hashes) into dir for CDN caching.
func WriteStaticDir(dir string) (*StaticManifest, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	cssHash := shortSHA256(BaseCSS)
	jsHash := shortSHA256(BaseJS)
	m := &StaticManifest{
		CSS:     fmt.Sprintf("gouilib.%s.css", cssHash),
		JS:      fmt.Sprintf("gouilib.%s.js", jsHash),
		CSSHash: cssHash,
		JSHash:  jsHash,
		CSSSRI:  sriSHA384(BaseCSS),
		JSSRI:   sriSHA384(BaseJS),
	}
	if err := os.WriteFile(filepath.Join(dir, m.CSS), []byte(BaseCSS), 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, m.JS), []byte(BaseJS), 0o644); err != nil {
		return nil, err
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), raw, 0o644); err != nil {
		return nil, err
	}
	return m, nil
}

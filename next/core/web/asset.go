package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// A built app file has a content hash in its name.
var hashedAsset = regexp.MustCompile(`(?:^|/)app/[^/]+-[A-Za-z0-9_-]{8}\.(js|css)$`)

// ServeAsset serves embedded bytes. Scripts and sheets with a stable URL
// must be revalidated. The ETag describes the response bytes. On a site's
// own address, app.cacheRule gives /_sh/page.js a short browser and edge
// cache because customer pages load the shared helper on every visit.
func ServeAsset(w http.ResponseWriter, r *http.Request, name, cache string, modified time.Time, body []byte) {
	if hashedAsset.MatchString(name) {
		cache = "public, max-age=31536000, immutable"
	} else if strings.HasSuffix(name, ".css") || strings.HasSuffix(name, ".js") {
		cache = "no-cache"
	}
	if cache != "" {
		w.Header().Set("Cache-Control", cache)
	}
	if cache == "no-cache" {
		sum := sha256.Sum256(body)
		w.Header().Set("ETag", `"`+hex.EncodeToString(sum[:8])+`"`)
	}
	http.ServeContent(w, r, name, modified, bytes.NewReader(body))
}

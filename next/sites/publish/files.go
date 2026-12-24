package publish

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"simplehost/core/limits"
	"simplehost/core/web"
	sites "simplehost/sites/core"
)

type publishedFile struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
}

// liveFiles is the same inventory for listing and for keeping existing files.
func (h *handler) liveFiles(site *sites.Site) ([]publishedFile, error) {
	files := []publishedFile{}
	if site.LiveVersion == 0 {
		return files, nil
	}
	root := h.a.Sites.VersionDir(site.ID, site.LiveVersion)
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		files = append(files, publishedFile{filepath.ToSlash(rel), info.Size()})
		return nil
	})
	return files, err
}

func (h *handler) managedSite(r *http.Request) (*sites.Site, error) {
	site, err := h.a.Sites.Of(r)
	if err != nil {
		return nil, err
	}
	if err := h.a.Sites.Manage(r, site); err != nil {
		return nil, err
	}
	if site.ID == "" {
		return nil, web.NotFound
	}
	return site, nil
}

func (h *handler) listFiles(w http.ResponseWriter, r *http.Request) error {
	site, err := h.managedSite(r)
	if err != nil {
		return err
	}
	files, err := h.liveFiles(site)
	if err != nil {
		return err
	}
	slices.SortFunc(files, func(a, b publishedFile) int { return strings.Compare(a.Path, b.Path) })
	web.JSON(w, http.StatusOK, map[string]any{"version": site.LiveVersion, "files": files})
	return nil
}

func (h *handler) removeFile(w http.ResponseWriter, r *http.Request) error {
	done, err := limits.Enter(r, limits.Publishes)
	if err != nil {
		return err
	}
	defer done()
	site, err := h.managedSite(r)
	if err != nil {
		return err
	}
	path := r.PathValue("path")
	if path == "" {
		return web.NotFound
	}
	n, err := h.put(r, site, site.OwnerID, site.Name, nil, true, path)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]int{"version": n})
	return nil
}

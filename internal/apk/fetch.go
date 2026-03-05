package apk

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Repository represents a local or remote APK repository.
type Repository struct {
	source   string
	isRemote bool
	client   *http.Client
	packages []Package
}

// NewRepository creates a new repository from a source path or URL.
func NewRepository(source string) *Repository {
	isRemote := strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://")
	return &Repository{
		source:   strings.TrimSuffix(source, "/"),
		isRemote: isRemote,
		client:   &http.Client{Timeout: 60 * time.Second},
	}
}

// Source returns the repository source string.
func (r *Repository) Source() string {
	return r.source
}

// IsRemote returns whether the repository is a remote URL.
func (r *Repository) IsRemote() bool {
	return r.isRemote
}

// LoadPackages fetches and parses the APKINDEX, caching the result.
func (r *Repository) LoadPackages() ([]Package, error) {
	if r.packages != nil {
		return r.packages, nil
	}

	rc, err := r.fetchIndex()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	pkgs, err := ParseIndexFromArchive(rc)
	if err != nil {
		return nil, fmt.Errorf("parsing APKINDEX: %w", err)
	}

	r.packages = pkgs
	return pkgs, nil
}

// FetchAPK fetches the APK file for the given package.
func (r *Repository) FetchAPK(pkg Package) (io.ReadCloser, error) {
	apkPath := r.source + "/" + pkg.APKFile
	if r.isRemote {
		resp, err := r.client.Get(apkPath)
		if err != nil {
			return nil, fmt.Errorf("fetching %s: %w", apkPath, err)
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("fetching %s: HTTP %d", apkPath, resp.StatusCode)
		}
		return resp.Body, nil
	}
	return os.Open(apkPath)
}

func (r *Repository) fetchIndex() (io.ReadCloser, error) {
	indexPath := r.source + "/APKINDEX.tar.gz"
	if r.isRemote {
		resp, err := r.client.Get(indexPath)
		if err != nil {
			return nil, fmt.Errorf("fetching %s: %w", indexPath, err)
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("fetching %s: HTTP %d", indexPath, resp.StatusCode)
		}
		return resp.Body, nil
	}
	return os.Open(filepath.Clean(indexPath))
}

package noticeenrichment

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/anchore/syft/syft/pkg"
)

// composerVendorDir returns resolver-relative vendor/<composer-name> for PHP Composer packages.
func composerVendorDir(p pkg.Package) string {
	if p.Name == "" || !looksLikeComposerPackageName(p) {
		return ""
	}
	name := strings.TrimPrefix(filepath.ToSlash(path.Clean(p.Name)), "/")
	if strings.HasPrefix(name, "vendor/") {
		return ""
	}
	if !strings.Contains(name, "/") {
		return ""
	}
	return path.Join("vendor", name)
}

func looksLikeComposerPackageName(p pkg.Package) bool {
	if p.Type == pkg.PhpComposerPkg {
		return true
	}
	return strings.Contains(p.Name, "/")
}

// copyrightLocationsAllowRelativeSearch gates licenses.RelativeToPackage for copyright only.
// Used after enrichmentCheckoutDirs fail; avoids grabbing unrelated LICENSE near composer.lock.
func copyrightLocationsAllowRelativeSearch(p pkg.Package) bool {
	if !looksLikeComposerPackageName(p) {
		return false
	}
	locs := p.Locations.ToUnorderedSlice()
	if len(locs) == 0 {
		return true
	}
	onlyComposerMeta := true
	for _, loc := range locs {
		localPath := strings.TrimPrefix(filepath.ToSlash(path.Clean(loc.LocalPath())), "/")
		base := path.Base(localPath)
		if base == "composer.lock" || base == "composer.json" {
			continue
		}
		onlyComposerMeta = false
		if strings.Contains(localPath, "/vendor/") || strings.HasPrefix(localPath, "vendor/") {
			return true
		}
		if licensePathMentionsPackageName(localPath, p.Name) {
			return true
		}
	}
	return onlyComposerMeta
}

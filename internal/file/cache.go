package file

import (
	"errors"
	"os"
	"slices"
	"strings"
	"path/filepath"
)

// The cache mechanism is practically the same as OverlayFS in Linux. I'd much 
// rather use it because it'll surely save some key strokes, but I don't expect 
// it to be OS-independent (e.g., Windows). Just implement a poorman's version.
func CreateCacheDir() string {
	if cacheDir, err := os.MkdirTemp("", "tmpltcc"); err != nil {
		return ""
	} else {
		return cacheDir
	}
}

func CreateWhiteout(cdir string, apath string) error {
	lpath := ConvPathAssetToLocal(cdir, apath)
	os.Remove(lpath)
	os.Symlink("LTC_WHITEOUT_FILE", lpath)
	return nil
}

func IsWhiteout(cdir string, apath string) bool {
	lpath := ConvPathAssetToLocal(cdir, apath)
	if info, err := os.Lstat(lpath); err == nil {
		if info.Mode() & os.ModeSymlink != 0 {
			if link, err := os.Readlink(lpath); err == nil && link == "LTC_WHITEOUT_FILE" {
				return true
			}
		}
	}
	return false
}

func IsCached(cdir string, apath string) bool {
	lpath := ConvPathAssetToLocal(cdir, apath)
	if _, err := os.Lstat(lpath); err == nil {
		return true
	}
	return false
}

func CheckAssetPathSanity(apath string, blocklist []string) error {
	if GetPathKind(apath) != PK_Asset {
		return errors.New("Not an asset path") 
	}

	if strings.HasPrefix(apath, ".chart") {
		return errors.New("Invalid asset name")
	}

	if slices.Contains(blocklist, apath) {
		return errors.New("Asset already exists")
	}
	
	return nil
}

func ConvPathAssetToLocal(cdir string, apath string) string {
	return filepath.Join(cdir, apath)
}

func ConvPathLocalToAsset(cdir string, lpath string) string {
	return strings.TrimPrefix(lpath, cdir + string(os.PathSeparator))
}

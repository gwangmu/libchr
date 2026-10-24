package file

import (
	"errors"
	"os"
	"slices"
	"strings"
	"archive/zip"
	"io/fs"
	"path/filepath"

	"github.com/gwangmu/libltc/warning"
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

// This doesn't clear the cache (like 'flushing'). Instead, it writes a
// synced-up LTC to 'writer'. In the meantime, it removes whiteouts (both
// from the cache and the resulting LTC).
func applyCacheToLTCWriter(cdir string, oltcpath string, writer *zip.Writer) (warns warning.Warnings) {
	// Copy over non-overwritten assets (if any).
	if oltcpath != "" {
		if reader, _, err := OpenLTCReader(nil, "", oltcpath); err != nil {
			warns.Add("cannot open existing LTC: %s", err.Error())
		} else {
			for _, f := range reader.File {
				if strings.HasPrefix(f.Name, ".chart") || f.FileInfo().IsDir() {
					continue
				} else if cdir != "" && IsCached(cdir, f.Name) {
					continue
				} else if err := writer.Copy(f); err != nil {
					warns.Add("cannot write asset '%s'.", f.Name)
				}
			}
			reader.Close()
		}
	}

	// Add cache.
	if cdir != "" {
		// Remove whiteouts.
		filepath.WalkDir(cdir, func (p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}

			rp := ConvPathLocalToAsset(cdir, p)
			if IsWhiteout(cdir, rp) {
				os.Remove(p)
			}
			return nil
		})
		
		// Add cached assets.
		if fs := os.DirFS(cdir); fs == nil {
			warns.Add("cannot add cached assets.")
		} else if err := writer.AddFS(fs); err != nil {
			warns.Add("cannot write cached assets.")
		}
	}

	return
}

func ConvPathAssetToLocal(cdir string, apath string) string {
	return filepath.Join(cdir, apath)
}

func ConvPathLocalToAsset(cdir string, lpath string) string {
	return strings.TrimPrefix(lpath, cdir + string(os.PathSeparator))
}

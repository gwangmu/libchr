package file

import (
	"errors"
	"strings"
	"os"
	"io/fs"
	"path/filepath"
)

// FIXME: ideally, this should have a backing LTC file so that the cache
// operations can be done silently without having to export 'cdir'.
type Cache struct {
	cdir string
}

// The cache mechanism is practically the same as OverlayFS in Linux. I'd much 
// rather use it because it'll surely save some key strokes, but I don't expect 
// it to be OS-independent (e.g., Windows). Just implement a poorman's version.
func CreateCache() Cache {
	if cacheDir, err := os.MkdirTemp("", "tmpltcc"); err != nil {
		return Cache{ cdir: "" }
	} else {
		return Cache{ cdir: cacheDir }
	}
}

func (this Cache) IsValid() bool {
	return this.cdir != ""
}

func (this Cache) CreateWhiteout(apath string) error {
	if !this.IsValid() {
		return errors.New("Not a valid cache")
	}

	lpath := this.ConvPathAssetToLocal(apath)
	os.Remove(lpath)

	// If necessary, create underlying directories.
	dirlpath := filepath.Dir(lpath)

	if err := os.MkdirAll(dirlpath, os.ModePerm); err != nil {
		return err
	} else {
		return os.Symlink("LTC_WHITEOUT_FILE", lpath)
	}
}

func (this Cache) IsWhiteout(apath string) bool {
	if !this.IsValid() { 
		return false
	}

	lpath := this.ConvPathAssetToLocal(apath)

	if info, err := os.Lstat(lpath); err == nil {
		if info.Mode() & os.ModeSymlink != 0 {
			if link, err := os.Readlink(lpath); err == nil && link == "LTC_WHITEOUT_FILE" {
				return true
			}
		}
	}

	return false
}

func (this Cache) IsCached(apath string) bool {
	if !this.IsValid() { 
		return false
	}

	lpath := this.ConvPathAssetToLocal(apath)

	_, err := os.Lstat(lpath)
	return err == nil 
}

func (this Cache) GetBackingDirPath() string {
	return this.cdir
}

func (this Cache) ConvPathAssetToLocal(apath string) string {
	return filepath.Join(this.cdir, apath)
}

func (this Cache) ConvPathLocalToAsset(lpath string) string {
	return strings.TrimPrefix(lpath, this.cdir + string(os.PathSeparator))
}

func (this *Cache) Nuke() {
	if this.cdir != "" {
		os.RemoveAll(this.cdir)
		this.cdir = ""
	}
}

func (this Cache) removeAllWhiteouts() {
	if !this.IsValid() { 
		return
	}

	// Remove whiteouts.
	filepath.WalkDir(this.cdir, func (p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		rp := this.ConvPathLocalToAsset(p)
		if this.IsWhiteout(rp) {
			os.Remove(p)
		}
		return nil
	})

	// Purge empty directories.
	// FIXME: unnecessary syscalls.
	for {
		redo := false

		// Remove whiteouts.
		filepath.WalkDir(this.cdir, func (p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if err := os.Remove(p); err == nil {
					redo = true
				}
			}
			return nil
		})

		if !redo {
			break
		}
	}
}

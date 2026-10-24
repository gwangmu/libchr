package file

import (
	"errors"
	"io"
	"os"
	"regexp"
	"strings"
	"archive/zip"
	"io/fs"
	"net/http"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/gwangmu/libltc/warning"
)

type AssetGetter = func (string) *os.File 
type AssetSetter = func (string, *os.File, bool) error

func LoadFileFromURI(assget AssetGetter, uri string) (fobj *File, warns warning.Warnings, err error) {
	_, ids := splitURIIntoPathAndIDs(uri)
	if len(ids) != 0 {
		warns.Add("cannot read chart object")
		return nil, warns, errors.New("Cannot read chart object")
	}

	// Open archive.
	// Reference: https://golang.cafe/blog/golang-unzip-file-example
	ltca, luri, err := OpenLTCReader(assget, "", uri)
	if err != nil {
		warns.Add("cannot load LTC from '%s'.", uri)
		return nil, warns, err
	}
	defer ltca.Close()

	// Initialize File.
	fobj = &File{}

	if uri == luri {
		fobj.Filepath = uri
	}

	// Read LTC objects.
	if ltch, err := ltca.Open(".chart/header"); err == nil {
		if meta, err := toml.NewDecoder(ltch).Decode(&fobj.Header); err != nil {
			warns.Add("cannot read LTC header.")
		} else {
			for _, ukey := range meta.Undecoded() {
				warns.Add("cannot decode a field '%s' in the header.", ukey)
			}
		}
	} else {
		warns.Add("cannot find LTC header.")
	}

	if ltch, err := ltca.Open(".chart/subject"); err == nil {
		if meta, err := toml.NewDecoder(ltch).Decode(&fobj.Subject); err != nil {
			warns.Add("cannot read LTC subject.")
		} else {
			for _, ukey := range meta.Undecoded() {
				warns.Add("cannot decode a field '%s' in the subject.", ukey)
			}
		}
	} else {
		warns.Add("cannot find LTC subject.")
	}

	for _, f := range ltca.File {
		if !strings.HasPrefix(f.Name, ".chart") || f.FileInfo().IsDir() {
			continue
		} else if strings.HasPrefix(f.Name, ".chart/events/") {
			fmobj := Event{}
			if ff, err := f.Open(); err != nil {
				warns.Add("cannot open LTC event.")
			} else if meta, err := toml.NewDecoder(ff).Decode(&fmobj); err != nil {
				warns.Add("cannot read LTC event.")
			} else {
				for _, ukey := range meta.Undecoded() {
					warns.Add("cannot decode a field '%s' in @0@.", ukey, &fmobj)
				}
				fobj.Event = append(fobj.Event, fmobj)
			}
		} else if strings.HasPrefix(f.Name, ".chart/annexs/") {
			fmobj := Annex{}
			if ff, err := f.Open(); err != nil {
				warns.Add("cannot open LTC annex.")
			} else if meta, err := toml.NewDecoder(ff).Decode(&fmobj); err != nil {
				warns.Add("cannot read LTC annex.")
			} else {
				for _, ukey := range meta.Undecoded() {
					warns.Add("cannot decode a field '%s' in @0@.", ukey, &fmobj)
				}
				fobj.Annex = append(fobj.Annex, fmobj)
			}
		} else if strings.HasPrefix(f.Name, ".chart/imports/") {
			fmobj := Import{}
			if ff, err := f.Open(); err != nil {
				warns.Add("cannot open LTC import.")
			} else if meta, err := toml.NewDecoder(ff).Decode(&fmobj); err != nil {
				warns.Add("cannot read LTC import.")
			} else {
				for _, ukey := range meta.Undecoded() {
					warns.Add("cannot decode a field '%s' in @0@.", ukey, &fmobj)
				}
				fobj.Import = append(fobj.Import, fmobj)
			}
		}
	}

	warns.Concat(fobj.Diagnose())

	return
}

func LoadEventFromURI(assget AssetGetter, uri string) (eobj *Event, warns warning.Warnings, err error) {
	return loadEventFromURIImpl(assget, "", uri)
}

func SaveFileToURI(assset AssetSetter, uri string, fobj *File) (warning.Warnings, error) {
	warns := warning.Warnings{}

	// Open an LTC buffer.
	// Reference: https://gosamples.dev/zip-file/
	ltcbuf, err := os.CreateTemp("", "tmpltca")
	if err != nil {
		warns.Add("cannot create an LTC buffer")
		return warns, err
	}
	defer func() { ltcbuf.Close(); os.Remove(ltcbuf.Name()) }()

	if writer := zip.NewWriter(ltcbuf); writer != nil {
		defer writer.Close()

		// Copy over non-overwritten assets (if any).
		if fobj.Filepath != "" {
			if reader, _, err := OpenLTCReader(nil, "", fobj.Filepath); err != nil {
				warns.Add("cannot open existing LTC: %s", err.Error())
			} else {
				defer reader.Close()
				for _, f := range reader.File {
					if fobj.CacheDir != "" && IsCached(fobj.CacheDir, f.Name) {
						continue
					} else if err := writer.Copy(f); err != nil {
						warns.Add("cannot write asset '%s'.", f.Name)
					}
				}
			}
		}

		// Add cache.
		if fobj.CacheDir != "" {
			// Remove whiteouts.
			filepath.WalkDir(fobj.CacheDir, func (p string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() {
					return nil
				}

				rp := ConvPathLocalToAsset(fobj.CacheDir, p)
				if IsWhiteout(fobj.CacheDir, rp) {
					os.Remove(p)
				}
				return nil
			})
			
			// Add cached assets.
			if fs := os.DirFS(fobj.CacheDir); fs == nil {
				warns.Add("cannot add cached assets.")
			} else if err := writer.AddFS(fs); err != nil {
				warns.Add("cannot write cached assets.")
			}
		}
	}

	// TODO: do the reverse action of file.getTOMLString().
	panic("Unimplemented")

	// Write the LTC buffer to URI.
	ltcbuf.Seek(0, io.SeekStart)
	if err := setPathByOSFile(assset, uri, ltcbuf); err != nil {
		warns.Add("cannot write the LTC buffer to URI.")
		return warns, errors.New("LTC not saved")
	} else if GetPathKind(uri) == PK_Local {
		// Update 'fobj.Filepath' if 'uri' is local.
		fobj.Filepath = uri
	}

	return warns, nil
}

func ReadRawDataFromURI(assget AssetGetter, uri string) ([]byte, error) {
	path, ids := splitURIIntoPathAndIDs(uri)
	if len(ids) != 0 {
		return []byte{}, errors.New("Cannot read chart object")
	}

	f, errL := getOSFileFromPath(assget, path)
	if errL != nil {
		return []byte{}, errL
	}
	defer f.Close()

	bs, err := io.ReadAll(f)
	if err != nil {
		return []byte{}, err
	} else {
		return bs, nil
	}
}

func LocalizeURI(assget AssetGetter, base string, uri string) (string, error) {
	path, ids := splitURIIntoPathAndIDs(uri)
	if len(ids) != 0 {
		return "", errors.New("Cannot localize chart object")
	}

	switch GetPathKind(path) {
	case PK_Web:
		resp, err := http.Get(path)
		if err != nil {
			return "", err
		} 
		defer resp.Body.Close()

		tmpltcaf, errC := os.CreateTemp("", "tmpltca")
		if errC != nil {
			return "", errC
		}
		defer tmpltcaf.Close()

		_, errX := io.Copy(tmpltcaf, resp.Body)
		if errX != nil {
			return "", errX
		}

		return tmpltcaf.Name(), nil
	case PK_Local:
		return uri, nil
	case PK_Asset:
		var ltcfe fs.File
		if assget == nil {
			reader, err := zip.OpenReader(base)
			if err != nil {
				return "", err
			} 
			defer reader.Close()

			if _ltcfe, err := reader.Open(path); err != nil {
				return "", err
			} else {
				ltcfe = _ltcfe
			}
		} else {
			ltcfe = assget(path)
		}

		tmpltcaf, errC := os.CreateTemp("", "tmpltca")
		if errC != nil {
			return "", errC
		}
		defer tmpltcaf.Close()

		_, errX := io.Copy(tmpltcaf, ltcfe)
		if errX != nil {
			return "", errX
		}

		return tmpltcaf.Name(), nil
	default:
		return "", errors.New("Bogus URI kind")
	}
}

// Returns a 'zip.ReadCloser' (reader), a local path (lpath), and an error (err).
// If 'uri' is a local kind, 'lpath' should be the same as 'uri'. 
// If 'uri' is an asset kind, 'lpath' is a temporary zip's path on the filesystem.
//  - The temporary zip at 'lpath' is extracted from 'base'.
// If 'uri' is a web kind, 'lpath' is a temporary zip's path on the filesystem.
//  - The temporary zip at 'lpath' is downloaded.
// 'uri' shouldn't have IDs.
func OpenLTCReader(assget AssetGetter, base string, uri string) (*zip.ReadCloser, string, error) {
	path, ids := splitURIIntoPathAndIDs(uri)
	if len(ids) != 0 {
		return nil, "", errors.New("Cannot read chart object")
	}

	if luri, err := LocalizeURI(assget, base, path); err != nil {
		return nil, "", err
	} else {
		if reader, err := zip.OpenReader(luri); err != nil {
			return nil, "", err
		} else {
			return reader, luri, nil
		}
	}
}

//-- private 

func splitURIIntoPathAndIDs(uri string) (string, []string) {
	re := regexp.MustCompile(`\?id=(.*?)$`)
	if matches := re.FindStringSubmatchIndex(uri); matches != nil {
		path := uri[:matches[0]]
		ids := strings.Split(uri[matches[2]:matches[3]], "/")
		return path, ids
	} else {
		return uri, []string{}
	}
}

func getOSFileFromPath(assget AssetGetter, opath string) (f *os.File, err error) {
	switch GetPathKind(opath) {
	case PK_Web:
		// TODO: send a http request with '?id=<id>'.
		// TODO: if failed, fall back to downloading 'path' and find 'id' locally.
		if lpath, err := LocalizeURI(nil, "", opath); err != nil {
			return nil, err
		} else if f, err := os.Open(lpath); err != nil {
			return nil, err
		} else {
			return f, nil
		}
	case PK_Local:
		if f, err := os.Open(opath); err != nil {
			return nil, err
		} else {
			return f, nil
		}
	case PK_Asset:
		if assget == nil {
			return nil, errors.New("Nil asset getter")
		}
		if f := assget(opath); f == nil {
			return nil, errors.New("No such asset") 
		} else {
			return f, nil
		}
	}

	return
}

// Overwrite by default.
func setPathByOSFile(assset AssetSetter, opath string, tf *os.File) error {
	switch GetPathKind(opath) {
	case PK_Web:
		// TODO
		return errors.New("Uploading to web is unimplemented.")
	case PK_Local:
		if of, err := os.Create(opath); err != nil {
			return err
		} else {
			if _, err := io.Copy(of, tf); err != nil {
				return err
			} else {
				return nil
			}
		}
	case PK_Asset:
		if assset == nil {
			return errors.New("Nil asset getter")
		}
		if err := assset(opath, tf, true); err != nil {
			return err
		} else {
			return nil
		}
	default:
		return errors.New("Bogus URI kind")
	}
}

// 'assget' and 'base' are mutually exclusively zero.
func loadEventFromURIImpl(assget AssetGetter, base string, uri string) (eobj *Event, warns warning.Warnings, err error) {
	cpath, ids := splitURIIntoPathAndIDs(uri)
	for i, id := range ids {
		obj := loadChartLocalObject(assget, base, cpath, id)

		if i < len(ids) - 1 {
			if eobj, ok := obj.(*Event); ok && eobj.EmbedChart != nil {
				assget = nil
				base = cpath
				cpath = *eobj.EmbedChart
			} else if iobj, ok := obj.(*Import); ok && iobj.Link != "" {
				assget = nil
				base = cpath
				cpath = iobj.Link
			} else {
				return nil, warns, errors.New("Link not continued")
			}
		} else {
			if eobj, ok := obj.(*Event); ok {
				return eobj, warns, nil
			}
		}
	}
	return nil, warns, errors.New("Referecing non-event or no such file")
}

func loadChartLocalObject(assget AssetGetter, base string, cpath string, id string) any {
	reader, _, err := OpenLTCReader(assget, base, cpath)
	if err != nil {
		return nil
	}
	defer reader.Close()

	var inpath string
	var buf any

	switch id[0:1] {
	case "e":
		inpath = ".chart/events/" + id
		buf = &Event{}
	case "i":
		inpath = ".chart/imports/" + id
		buf = &Import{}
	case "a":
		inpath = ".chart/annexs/" + id
		buf = &Annex{}
	default:
		return nil
	}

	if f, err := reader.Open(inpath); err == nil {
		if _, err := toml.NewDecoder(f).Decode(buf); err == nil {
			if eobj, ok := buf.(*Event); ok && eobj.EmbedEvent != nil {
				if retobj, _, err := loadEventFromURIImpl(assget, base, *eobj.EmbedEvent); err == nil {
					return retobj
				}
			} else {
				return buf
			}
		}
	}

	return nil
}

//-- vvv constants vvv

type PathKind int
const (
	PK_Asset PathKind = iota
	PK_Local
	PK_Web
)

func GetPathKind(uri string) PathKind {
	if protRe := regexp.MustCompile(`^https?://`); protRe.MatchString(uri) {
		return PK_Web
	} else if filepath.IsAbs(uri) || (len(uri) > 2 && uri[0:2] == "./") {
		return PK_Local
	} else {
		return PK_Asset
	}
}

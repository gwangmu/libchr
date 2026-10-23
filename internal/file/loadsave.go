package file

import (
	"fmt"
	"errors"
	"io"
	"os"
	"regexp"
	"strings"
	"archive/zip"
	"net/http"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/gwangmu/libltc/warning"
)

func LoadFileFromURI(base string, uri string) (fobj *File, warns warning.Warnings, err error) {
	_, ids := splitURIIntoPathAndIDs(uri)
	if len(ids) != 0 {
		warns.Add("cannot read chart object")
		return nil, warns, errors.New("Cannot read chart object")
	}

	// Open archive.
	// Reference: https://golang.cafe/blog/golang-unzip-file-example
	ltca, luri, err := openLTCReader(base, uri)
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

	cdir, err := os.MkdirTemp("", "tmpltcc")
	if err != nil {
		fobj.StageDir = cdir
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

func LoadEventFromURI(base string, uri string) (eobj *Event, warns warning.Warnings, err error) {
	cpath, ids := splitURIIntoPathAndIDs(uri)
	for i, id := range ids {
		obj := loadChartLocalObject(base, cpath, id)

		if i < len(ids) - 1 {
			if eobj, ok := obj.(*Event); ok && eobj.EmbedChart != nil {
				base = cpath
				cpath = *eobj.EmbedChart
			} else if iobj, ok := obj.(*Import); ok && iobj.Link != "" {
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

func SaveFileToURI(uri string, fobj *File) (warning.Warnings, error) {
	// TODO: create a temp zip archive.
	// TODO: copy non-whited-outx, non-overwritten files from filepath.
	// TODO: 'AddFS' cachedir to 'uri'.
	// TODO: clear cachedir
	// TODO: do the reverse action of file.getTOMLString().
	// TODO: move the temp zip archive to 'uri'.
	// TODO: update 'filepath' of 'fobj'.
	panic("Unimplemented")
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

func ReadRawDataFromURI(base string, uri string) ([]byte, error) {
	path, ids := splitURIIntoPathAndIDs(uri)
	if len(ids) != 0 {
		return []byte{}, errors.New("Cannot read chart object")
	}

	f, errL := getIOFileFromPath(base, path)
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

func getIOFileFromPath(cpath string, opath string) (f *os.File, err error) {
	switch GetPathKind(opath) {
	case PK_Web:
		// TODO: send a http request with '?id=<id>'.
		// TODO: if failed, fall back to downloading 'path' and find 'id' locally.
		panic("Unimplemented")
	case PK_Local:
		if cpath != "" {
			return nil, errors.New("Wrong argument for local file")
		}
		if f, err := os.Open(opath); err != nil {
			return nil, err
		} else {
			return f, nil
		}
	case PK_Asset:
		if cpath == "" {
			return nil, errors.New("Wrong argument for local file")
		}
		if reader, err := zip.OpenReader(cpath); err != nil {
			return nil, err
		} else {
			if f, err := reader.Open(opath); err != nil {
				return nil, err
			} else {
				return f.(*os.File), nil
			}
		}
	}

	return
}

func loadChartLocalObject(base string, cpath string, id string) any {
fmt.Println(base + " :: " + cpath + " :: " + id)
	reader, _, err := openLTCReader(base, cpath)
	if err != nil {
		return nil
	}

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
				if retobj, _, err := LoadEventFromURI(base, *eobj.EmbedEvent); err == nil {
					return retobj
				}
			} else {
				return buf
			}
		}
	}

	return nil
}

// Returns a 'zip.ReadCloser' (reader), a local path (lpath), and an error (err).
// If 'uri' is a local kind, 'lpath' should be the same as 'uri'. 
// If 'uri' is an asset kind, 'lpath' is a temporary zip's path on the filesystem.
//  - The temporary zip at 'lpath' is extracted from 'base'.
// If 'uri' is a web kind, 'lpath' is a temporary zip's path on the filesystem.
//  - The temporary zip at 'lpath' is downloaded.
// 'uri' shouldn't have IDs.
func openLTCReader(base string, uri string) (*zip.ReadCloser, string, error) {
	path, ids := splitURIIntoPathAndIDs(uri)
	if len(ids) != 0 {
		return nil, "", errors.New("Cannot read chart object")
	}

	switch GetPathKind(path) {
	case PK_Web:
		resp, err := http.Get(path)
		if err != nil {
			return nil, "", err
		} else {
			defer resp.Body.Close()
			tmpltcaf, errC := os.CreateTemp("", "tmpltca")
			if errC != nil {
				return nil, "", errC
			}

			_, err := io.Copy(tmpltcaf, resp.Body)
			if err != nil {
				tmpltcaf.Close()
				return nil, "", err
			}

			tmpltcafn := tmpltcaf.Name()
			tmpltcaf.Close()

			if reader, err := zip.OpenReader(tmpltcafn); err != nil {
				return nil, "", err
			} else {
				return reader, tmpltcafn, nil
			}
		}
	case PK_Local:
		reader, err := zip.OpenReader(path)
		if err != nil {
			return nil, "", err
		} else {
			return reader, path, nil
		}
	case PK_Asset:
		reader, err := zip.OpenReader(base)
		if err != nil {
			return nil, "", err
		} else {
			ltcfe, err := reader.Open(path)
			if err != nil {
				return nil, "", err
			}

			defer reader.Close()
			tmpltcaf, errC := os.CreateTemp("", "tmpltca")
			if errC != nil {
				return nil, "", errC
			}

			_, errP := io.Copy(tmpltcaf, ltcfe)
			if errP != nil {
				tmpltcaf.Close()
				return nil, "", errP
			}

			tmpltcafn := tmpltcaf.Name()
			tmpltcaf.Close()

			if reader, err := zip.OpenReader(tmpltcafn); err != nil {
				return nil, "", err
			} else {
				return reader, tmpltcafn, nil
			}
		}
	default:
		return nil, "", errors.New("Bogus URI kind")
	}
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

// Here's an ultra-hokey strategy to partially make use of 'BurntSushi/toml'
// without re-implementing a whole TOML writer:
//  - for struct-based common objects (i.e., name and time), wrap it with 
// a dummy struct with an array, decode it, and remove the dummy part of the 
// string. (As of writing this, 'BurntSushi/toml' only inlines a table if
// it's embedded in a list.)
//  - for other common objects, return as it is.
//  - otherwise, just assemble strings.
// Why do I use this convoluted measure? For two primary reasons:
//  1) It'll save some typing, for sure. Maybe a week-long labor can be
//     reduced to an hour-long one.
//  2) TOML is a general format, meanting that it _still_ has some quirks
//     in the specification that are hard to miss if I implement a
//     TOML(-compatible) writer from the ground up.
// Now, I admit that it could have been a **lot** simplier if 'BurntSushi/toml'
// have supported forced inline table outputs (and it could be implemented
// in the future because it's not rocket science), but right now, I'm fairly
// lazy to place a feature request and also object-oriented (object:
// the first LTC editor reference implementation).

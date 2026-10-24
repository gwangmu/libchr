package file

import (
	"fmt"
	"bytes"
	"errors"
	"io"
	"os"
	"regexp"
	"math"
	"strconv"
	"strings"
	"archive/zip"
	"io/fs"
	"net/http"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/gwangmu/libltc/warning"
)

type AssetGetter = func (string) *os.File 
type AssetSetter = func (string, []byte, bool) error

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

func LoadEventFromURI(assget AssetGetter, base string, uri string) (eobj *Event, warns warning.Warnings, err error) {
	return loadEventFromURIImpl(assget, base, uri)
}

func SaveFileToURI(assset AssetSetter, uri string, fobj *File) (warns warning.Warnings, err error) {
	var moreWarns warning.Warnings
	var ltcbuf bytes.Buffer

	// Diagnose it first.
	warns.Concat(fobj.Diagnose())

	// Open an LTC buffer.
	// Reference: https://gosamples.dev/zip-file/
	// Reference: https://go.dev/src/archive/zip/example_test.go
	writer := zip.NewWriter(&ltcbuf)
	if writer == nil {
		warns.Add("cannot get a new zip archive writer.")
		return warns, errors.New("Cannot save LTC file.")
	}

	// Copy over non-overwritten assets (if any).
	if fobj.Filepath != "" {
		if reader, _, err := OpenLTCReader(nil, "", fobj.Filepath); err != nil {
			warns.Add("cannot open existing LTC: %s", err.Error())
		} else {
			for _, f := range reader.File {
				if strings.HasPrefix(f.Name, ".chart") || f.FileInfo().IsDir() {
					continue
				} else if fobj.Cache.IsValid() && fobj.Cache.IsCached(f.Name) {
					continue
				} else if err := writer.Copy(f); err != nil {
					warns.Add("cannot write asset '%s'.", f.Name)
				}
			}
			reader.Close()
		}
	}

	// Synchronize LTC with the cache.
	fobj.Cache.removeAllWhiteouts()
	moreWarns = applyCacheToLTCWriter(fobj.Cache, fobj.Filepath, writer)
	warns.Concat(moreWarns)

	// Write LTC chart.
	moreWarns = writeToLTCWriter(writer, ".chart/header", &fobj.Header)
	warns.Concat(moreWarns)

	moreWarns = writeToLTCWriter(writer, ".chart/subject", &fobj.Subject)
	warns.Concat(moreWarns)

	moreWarns = writeIDObjectsToLTCWriter(writer, ".chart/events", fobj.Event)
	warns.Concat(moreWarns)

	moreWarns = writeIDObjectsToLTCWriter(writer, ".chart/annexs", fobj.Annex)
	warns.Concat(moreWarns)

	moreWarns = writeIDObjectsToLTCWriter(writer, ".chart/imports", fobj.Import)
	warns.Concat(moreWarns)

	writer.Close()

	// Write the LTC buffer to URI.
	if err := WriteRawDataToURI(assset, uri, ltcbuf.Bytes()); err != nil {
		warns.Add("cannot write the LTC buffer to URI.")
		return warns, err
	} else if GetPathKind(uri) == PK_Local {
		// Update 'fobj.Filepath' if 'uri' is local.
		fobj.Filepath = uri
	}

	return
}

func ReadRawDataFromURI(assget AssetGetter, base string, uri string) ([]byte, error) {
	_, ids := splitURIIntoPathAndIDs(uri)
	if len(ids) != 0 {
		return []byte{}, errors.New("Cannot read chart object")
	}

	var f *os.File

	switch GetPathKind(uri) {
	case PK_Web:
		// TODO: send a http request with '?id=<id>'.
		// TODO: if failed, fall back to downloading 'path' and find 'id' locally.
		if lpath, err := LocalizeURI(nil, "", uri); err != nil {
			return nil, err
		} else if _f, err := os.Open(lpath); err != nil {
			return nil, err
		} else {
			f = _f
		}
	case PK_Local:
		if base != "" && !filepath.IsAbs(uri) {
			if !filepath.IsAbs(base) {
				return []byte{}, errors.New("!!!INTERNAL ERROR!!! base should be abs.")
			}
fmt.Println("???")
fmt.Println(base, uri)
			uri = filepath.Join(filepath.Dir(base), uri)
fmt.Println(uri)
		}
		if _f, err := os.Open(uri); err != nil {
			return nil, err
		} else {
			f = _f
		}
	case PK_Asset:
		if assget == nil {
			return []byte{}, errors.New("Nil asset getter")
		} else if _f := assget(uri); f == nil {
			return []byte{}, errors.New("No such asset") 
		} else {
			f = _f
		}
	default:
		return []byte{}, errors.New("Bogus URI kind")
	}
	defer f.Close()

	bs, err := io.ReadAll(f)
	if err != nil {
		return []byte{}, err
	} else {
		return bs, nil
	}
}

// Overwrite by default.
func WriteRawDataToURI(assset AssetSetter, uri string, data []byte) error {
	switch GetPathKind(uri) {
	case PK_Web:
		// TODO
		return errors.New("Uploading to web is unimplemented.")
	case PK_Local:
		if of, err := os.Create(uri); err != nil {
			return err
		} else {
			if _, err := of.Write(data); err != nil {
				return err
			} else {
				return nil
			}
		}
	case PK_Asset:
		if assset == nil {
			return errors.New("Nil asset getter")
		} else if err := assset(uri, data, true); err != nil {
			return err
		} else {
			return nil
		}
	default:
		return errors.New("Bogus URI kind")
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
		if base != "" && !filepath.IsAbs(uri) {
			if !filepath.IsAbs(base) {
				return "", errors.New("!!!INTERNAL ERROR!!! base should be abs.")
			}
fmt.Println("!!!")
fmt.Println(base, uri)
			uri = filepath.Join(filepath.Dir(base), uri)
fmt.Println(uri)
		}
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
		defer ltcfe.Close()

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

// This doesn't clear the cache (like 'flushing'). Instead, it writes a
// synced-up LTC to 'writer', assuming no whiteouts.
func applyCacheToLTCWriter(cache Cache, oltcpath string, writer *zip.Writer) (warns warning.Warnings) {
	if cache.IsValid() {
		// Add cached assets.
		if fs := os.DirFS(cache.GetBackingDirPath()); fs == nil {
			warns.Add("cannot add cached assets.")
		} else if err := writer.AddFS(fs); err != nil {
			warns.Add("cannot write cached assets.")
		}
	}

	return
}

func writeToLTCWriter(writer *zip.Writer, apath string, fobj IFileObject) (warns warning.Warnings) {
	data := fobj.getTOMLString()
	if wr, err := writer.Create(apath); err != nil {
		warns.Add("cannot add @0@ to LTC.", fobj)
	} else if _, err := wr.Write([]byte(data)); err != nil {
		warns.Add("cannot write @0@ to LTC.", fobj)
	}
	return
}

func writeIDObjectsToLTCWriter[T IIDFileObject](writer *zip.Writer, apathPrefix string, fobjs []T) (warns warning.Warnings) {
	observedApaths := map[string]any{}
	for _, obj := range fobjs {
		oid := obj.GetID()
		apath := filepath.Join(apathPrefix, oid)

		apathTest := apath
		for try := 0; try < math.MaxInt; try++ {
			if _, ok := observedApaths[apathTest]; ok {
				apathTest = apath + "_" + strconv.Itoa(try)
			} else {
				break
			}
		}
		apath = apathTest

		if _, ok := observedApaths[apath]; ok {
			warns.Add("cannot resolve file name conflict. cannot add @0@ to LTC.", &obj)
			continue
		} else {
			observedApaths[apath] = nil
		}

		moreWarns := writeToLTCWriter(writer, apath, obj)
		warns.Concat(moreWarns)
	}
	return
}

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

// 'assget' and 'base' are mutually exclusively zero.
func loadEventFromURIImpl(assget AssetGetter, base string, uri string) (eobj *Event, warns warning.Warnings, err error) {
	cpath, ids := splitURIIntoPathAndIDs(uri)
	for i, id := range ids {
		obj := loadChartLocalObject(assget, base, cpath, id)

fmt.Printf("???? %s\n", base)
		if i < len(ids) - 1 {
			if eobj, ok := obj.(*Event); ok && eobj.EmbedChart != nil {
				assget = nil
				if base != "" {
					switch GetPathKind(cpath) {
					case PK_Local:
						base = filepath.Join(filepath.Dir(base), cpath) 
					case PK_Web:
						base = ""
					case PK_Asset:
						base = base
					default:
						return nil, warns, errors.New("Bogus path kind")
					} 
				}
				cpath = *eobj.EmbedChart
			} else if iobj, ok := obj.(*Import); ok && iobj.Link != "" {
				assget = nil
				if base != "" {
					switch GetPathKind(cpath) {
					case PK_Local:
						base = filepath.Join(filepath.Dir(base), cpath) 
					case PK_Web:
						base = ""
					case PK_Asset:
						base = base
					default:
						return nil, warns, errors.New("Bogus path kind")
					} 
				}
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

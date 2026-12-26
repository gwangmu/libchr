package file

import (
	"bytes"
	"errors"
	"io"
	"os"
	"regexp"
	"math"
	"slices"
	"strconv"
	"strings"
	"encoding/base64"
	"io/fs"
	"net/http"
	"path/filepath"

	"github.com/alexmullins/zip"
	"github.com/BurntSushi/toml"
	"github.com/gwangmu/libchr/warning"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrPassword = errors.New("wrong password")
)

type AssetGetter = func (string) *os.File 
type AssetSetter = func (string, []byte, bool) error

// "passwd": unused for "assget". only for files.
func LoadFileFromURI(assget AssetGetter, uri string, passwd string) (fobj *File, warns warning.Warnings, err error) {
	_, ids := splitURIIntoPathAndIDs(uri)
	if len(ids) != 0 {
		warns.Add("cannot read chart object")
		return nil, warns, errors.New("Cannot read chart object")
	}

	// Open archive.
	// Reference: https://golang.cafe/blog/golang-unzip-file-example
	ltca, luri, err := OpenCHRReader(assget, "", uri)
	if err != nil {
		warns.Add("cannot load CHR from '%s'.", uri)
		return nil, warns, err
	}
	defer ltca.Close()

	// Initialize File.
	fobj = &File{
		OldPasswd: passwd,
		NewPasswd: passwd,
	}

	if uri == luri {
		fobj.Filepath = uri
	}

	// Read unencrypted metadata.
	if ltcm, err := openFileFromZipByName(ltca, ".meta", ""); err == nil {
		if _, err := toml.NewDecoder(ltcm).Decode(&fobj.Metadata); err != nil {
			warns.Add("cannot read CHR metadata.")
		} else if _, ok := fobj.Metadata["NoPassword"]; !ok {
			if shhp, ok := fobj.Metadata["Password"]; !ok {
				warns.Add("no password information in metadata")
			} else if hhp, err := base64.StdEncoding.DecodeString(shhp); err != nil {
				warns.Add("corrupted password information in metadata")
			} else if err = bcrypt.CompareHashAndPassword(hhp, regularizePassword(passwd)); err != nil {
				warns.Add("password mismatch")
				return fobj, warns, ErrPassword
			}
		}
	} else {
		warns.Add("cannot find CHR metadata.")
	}

	// Warn if the CHR file was unencrypted.
	if _, ok := fobj.Metadata["NoPassword"]; passwd == "" && !ok {
		warns.Add("unencrypted chart. set password!")
	}

	// Read CHR objects.
	if ltch, err := openFileFromZipByName(ltca, ".chart/header", passwd); err == nil {
		if meta, err := toml.NewDecoder(ltch).Decode(&fobj.Header); err != nil {
			warns.Add("cannot read CHR header.")
		} else {
			for _, ukey := range meta.Undecoded() {
				warns.Add("cannot decode a field '%s' in the header.", ukey)
			}
		}
	} else {
		warns.Add("cannot find CHR header.")
	}

	if ltch, err := openFileFromZipByName(ltca, ".chart/subject", passwd); err == nil {
		if meta, err := toml.NewDecoder(ltch).Decode(&fobj.Subject); err != nil {
			warns.Add("cannot read CHR subject.")
		} else {
			for _, ukey := range meta.Undecoded() {
				warns.Add("cannot decode a field '%s' in the subject.", ukey)
			}
		}
	} else {
		warns.Add("cannot find CHR subject.")
	}

	for _, f := range ltca.File {
		if !strings.HasPrefix(f.Name, ".chart") || f.FileInfo().IsDir() {
			continue
		} else if strings.HasPrefix(f.Name, ".chart/events/") {
			fmobj := Event{}
			if passwd != "" {
				f.SetPassword(passwd)
			}
			if ff, err := f.Open(); err != nil {
				warns.Add("cannot open CHR event.")
			} else if meta, err := toml.NewDecoder(ff).Decode(&fmobj); err != nil {
				warns.Add("cannot read CHR event.")
			} else {
				for _, ukey := range meta.Undecoded() {
					warns.Add("cannot decode a field '%s' in @0@.", ukey, &fmobj)
				}
				fobj.Event = append(fobj.Event, fmobj)
			}
		} else if strings.HasPrefix(f.Name, ".chart/annexs/") {
			fmobj := Annex{}
			if passwd != "" {
				f.SetPassword(passwd)
			}
			if ff, err := f.Open(); err != nil {
				warns.Add("cannot open CHR annex.")
			} else if meta, err := toml.NewDecoder(ff).Decode(&fmobj); err != nil {
				warns.Add("cannot read CHR annex.")
			} else {
				for _, ukey := range meta.Undecoded() {
					warns.Add("cannot decode a field '%s' in @0@.", ukey, &fmobj)
				}
				fobj.Annex = append(fobj.Annex, fmobj)
			}
		} else if strings.HasPrefix(f.Name, ".chart/imports/") {
			fmobj := Import{}
			if passwd != "" {
				f.SetPassword(passwd)
			}
			if ff, err := f.Open(); err != nil {
				warns.Add("cannot open CHR import.")
			} else if meta, err := toml.NewDecoder(ff).Decode(&fmobj); err != nil {
				warns.Add("cannot read CHR import.")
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

	// Open an CHR buffer.
	// Reference: https://gosamples.dev/zip-file/
	// Reference: https://go.dev/src/archive/zip/example_test.go
	writer := zip.NewWriter(&ltcbuf)
	if writer == nil {
		warns.Add("cannot get a new zip archive writer.")
		return warns, errors.New("Cannot save CHR file.")
	}

	// Write unencrypted metadata.
	_, nopasswd := fobj.Metadata["NoPassword"]
	moreWarns = writeMetadataToCHRWriter(writer, ".meta", fobj.Metadata, fobj.NewPasswd, nopasswd)
	warns.Concat(moreWarns)

	// Copy over non-overwritten assets (if any).
	if fobj.Filepath != "" {
		if reader, _, err := OpenCHRReader(nil, "", fobj.Filepath); err != nil {
			warns.Add("cannot open existing CHR: %s", err.Error())
		} else {
			for _, f := range reader.File {
				if strings.HasPrefix(f.Name, ".chart") || f.Name == ".meta" || f.FileInfo().IsDir() {
					continue
				} else if fobj.Cache.IsValid() && fobj.Cache.IsCached(f.Name) {
					continue
				} else if err := copyZipFileToZipWriter(writer, f, fobj.NewPasswd, fobj.OldPasswd); err != nil {
					warns.Add("cannot write asset '%s'.", f.Name)
				}
			}
			reader.Close()
		}
	}

	// Synchronize CHR with the cache.
	fobj.Cache.removeAllWhiteouts()
	moreWarns = applyCacheToCHRWriter(fobj.Cache, fobj.Filepath, writer, fobj.NewPasswd)
	warns.Concat(moreWarns)

	// Write CHR chart.
	moreWarns = writeToCHRWriter(writer, ".chart/header", &fobj.Header, fobj.NewPasswd)
	warns.Concat(moreWarns)

	moreWarns = writeToCHRWriter(writer, ".chart/subject", &fobj.Subject, fobj.NewPasswd)
	warns.Concat(moreWarns)

	moreWarns = writeIDObjectsToCHRWriter(writer, ".chart/events", fobj.Event, fobj.NewPasswd)
	warns.Concat(moreWarns)

	moreWarns = writeIDObjectsToCHRWriter(writer, ".chart/annexs", fobj.Annex, fobj.NewPasswd)
	warns.Concat(moreWarns)

	moreWarns = writeIDObjectsToCHRWriter(writer, ".chart/imports", fobj.Import, fobj.NewPasswd)
	warns.Concat(moreWarns)

	writer.Close()

	// Write the CHR buffer to URI.
	if err := WriteRawDataToURI(assset, uri, ltcbuf.Bytes()); err != nil {
		warns.Add("cannot write the CHR buffer to URI.")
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
			uri = filepath.Join(filepath.Dir(base), uri)
		}
		if _f, err := os.Open(uri); err != nil {
			return nil, err
		} else {
			f = _f
		}
	case PK_Asset:
		if assget == nil {
			return []byte{}, errors.New("Nil asset getter")
		} else if _f := assget(uri); _f == nil {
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
			uri = filepath.Join(filepath.Dir(base), uri)
		}
		return uri, nil
	case PK_Asset:
		var ltcfe io.ReadCloser 
		if assget == nil {
			reader, err := zip.OpenReader(base)
			if err != nil {
				return "", err
			} 
			defer reader.Close()

			// TODO: for now, EmbedEvents, EmbedCharts, and Imports are only 
			// possible for password-less CHR files.
			if _ltcfe, err := openFileFromZipByName(reader, path, ""); err != nil {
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
func OpenCHRReader(assget AssetGetter, base string, uri string) (*zip.ReadCloser, string, error) {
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
// synced-up CHR to 'writer', assuming no whiteouts.
func applyCacheToCHRWriter(cache Cache, oltcpath string, writer *zip.Writer, passwd string) (warns warning.Warnings) {
	if cache.IsValid() {
		// Add cached assets.
		if fs := os.DirFS(cache.GetBackingDirPath()); fs == nil {
			warns.Add("cannot add cached assets.")
		} else if err := addFSToZipWriter(writer, fs, passwd); err != nil {
			warns.Add("cannot write cached assets.")
		}
	}

	return
}

// "passwd": encryption password (for writer)
func writeToCHRWriter(writer *zip.Writer, apath string, fobj IFileObject, passwd string) (warns warning.Warnings) {
	var wr io.Writer
	var err error

	data := fobj.getTOMLString()

	if passwd != "" {
		wr, err = writer.Encrypt(apath, passwd)
	} else {
		wr, err = writer.Create(apath)
	}

	if err != nil {
		warns.Add("cannot add @0@ to CHR.", fobj)
	} else if _, err = wr.Write([]byte(data)); err != nil {
		warns.Add("cannot write @0@ to CHR.", fobj)
	}
	return
}

// NOTE: for now, EmbedEvents, EmbedCharts, and Imports are only possible for
// password-less CHR files.

func regularizePassword(passwd string) []byte {
	bp := []byte(passwd)
	for i := 72; i < len(bp); i++ {
		bp[i%72] = bp[i%72] ^ bp[i]
	}
	if len(bp) > 72 {
		bp = bp[:72]
	}
	return bp
}

// "passwd": encryption password (for ltc file)
func writeMetadataToCHRWriter(writer *zip.Writer, apath string, fobj Metadata, passwd string, nopasswd bool) (warns warning.Warnings) {
	if fobj == nil {
		fobj = Metadata{}
	}

	// Update "Password" to hash(hash(newpasswd)).
	delete(fobj, "Password")

	if !nopasswd {
		bp := regularizePassword(passwd)

		if hp, err := bcrypt.GenerateFromPassword(bp, bcrypt.DefaultCost); err != nil {
			warns.Add("Cannot hash the password.")
		} else {
			shp := base64.StdEncoding.EncodeToString(hp)
			fobj["Password"] = shp
		}
	}

	moreWarns := writeToCHRWriter(writer, apath, fobj, "")
	warns.Concat(moreWarns)

	return
}

// "passwd": encryption password (for writer)
func writeIDObjectsToCHRWriter[T IIDFileObject](writer *zip.Writer, apathPrefix string, fobjs []T, passwd string) (warns warning.Warnings) {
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
			warns.Add("cannot resolve file name conflict. cannot add @0@ to CHR.", &obj)
			continue
		} else {
			observedApaths[apath] = nil
		}

		moreWarns := writeToCHRWriter(writer, apath, obj, passwd)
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
	reader, _, err := OpenCHRReader(assget, base, cpath)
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

	// TODO: for now, EmbedEvents, EmbedCharts, and Imports are only possible
	// for password-less CHR files.
	if f, err := openFileFromZipByName(reader, inpath, ""); err == nil {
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

//-- Go standard zip (archive/zip, 1.26) to Encrypted zip (alexmullins/zip).
// Because "alexmullins/zip" is based on "archive/zip" in 2015, some convenience
// methods are missing; other than that, the library seems _almost_ interchangeable
// to the current "archive/zip". Below are the functions that fill the gap caused
// by these missing methods. When possible, they were based on the current 
// implementation in "archive/zip" (e.g., https://cs.opensource.google/go/go/+/refs/tags/go1.27.4:src/archive/zip/writer.go;l=563)

var sortedZipFileCache map[*zip.ReadCloser][]*zip.File = map[*zip.ReadCloser][]*zip.File{}
func openFileFromZipByName(r *zip.ReadCloser, name string, passwd string) (io.ReadCloser, error) {
	// I think the current "archive/zip" somehow supports directory reading
	// (when afaik there is no concept of directory in ZIP), the implementation
	// is a little over-complex than what we need here. Just skip it.

	if _, ok := sortedZipFileCache[r]; !ok {
		files := slices.Clone(r.File)
		slices.SortFunc(files, func (a *zip.File, b *zip.File) int {
			return strings.Compare(a.Name, b.Name)
		})
		sortedZipFileCache[r] = files
	}
	
	files := sortedZipFileCache[r]

	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	f := go127OpenLookupImpl(name, files)
	if f == nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	if passwd != "" {
		f.SetPassword(passwd)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	return rc, nil
}

func go127OpenLookupImpl(name string, files []*zip.File) *zip.File {
	i, _ := slices.BinarySearchFunc(files, name, func(a *zip.File, name string) (ret int) {
		return strings.Compare(a.Name, name)
	})
	if i < len(files) {
		fname := files[i].Name
		if fname == name || len(fname) == len(name)+1 && fname[len(name)] == '/' && fname[:len(name)] == name {
			return files[i]
		}
	}
	return nil
}

func copyZipFileToZipWriter(w *zip.Writer, f *zip.File, newpasswd string, oldpasswd string) error {
	// The forked version of "archive/zip" doesn't offer "*Raw" methods
	// and they use internal methods in the current implmentation. Just fake it
	// with other methods.

	if oldpasswd != "" {
		f.SetPassword(oldpasswd)
	}
	r, err := f.Open()
	if err != nil {
		return err
	}
	var fw io.Writer
	if newpasswd != "" {
		fw, err = w.Encrypt(f.Name, newpasswd)
	} else {
		fw, err = w.Create(f.Name)
	}
	if err != nil {
		return err
	}
	_, err = io.Copy(fw, r)
	return err
}

// "passwd": encryption password (for writer)
func addFSToZipWriter(w *zip.Writer, fsys fs.FS, passwd string) error {
	return fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name == "." {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !d.IsDir() && !info.Mode().IsRegular() {
			return errors.New("zip: cannot add non-regular file")
		}
		h, err := go127FileInfoHeaderImpl(info)
		if err != nil {
			return err
		}
		h.Name = name
		if d.IsDir() {
			h.Name += "/"
		}
		h.Method = zip.Deflate
		if passwd != "" {
			h.SetPassword(passwd)
		}
		fw, err := w.CreateHeader(h)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		f, err := fsys.Open(name)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(fw, f)
		return err
	})
}

func go127FileInfoHeaderImpl(fi fs.FileInfo) (*zip.FileHeader, error) {
	size := fi.Size()
	fh := &zip.FileHeader{
		Name:               fi.Name(),
		UncompressedSize64: uint64(size),
	}
	fh.SetModTime(fi.ModTime())
	fh.SetMode(fi.Mode())
	if fh.UncompressedSize64 > math.MaxUint32 {
		fh.UncompressedSize = math.MaxUint32 
	} else {
		fh.UncompressedSize = uint32(fh.UncompressedSize64)
	}
	return fh, nil
}

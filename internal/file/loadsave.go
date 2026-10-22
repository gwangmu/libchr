package file

import (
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

	bs := []byte{}
	_, err := f.Read(bs)
	if err != nil {
		return []byte{}, err
	} else {
		return bs, nil
	}
}

func LoadFileFromURI(base string, uri string) (fobj *File, warns warning.Warnings, err error) {
	_, ids := splitURIIntoPathAndIDs(uri)
	if len(ids) != 0 {
		warns.Add("cannot read chart object")
		return nil, warns, errors.New("Cannot read chart object")
	}

	// Open archive.
	// Reference: https://golang.cafe/blog/golang-unzip-file-example
	ltca, luri, err := openLTCReaderDownloadIfNeeded(base, uri)
	if err != nil {
		warns.Add("cannot load LTC from '%s'.", uri)
		return nil, warns, err
	}
	defer ltca.Close()

	// Initialize File.
	fobj = &File{}
	fobj.Filepath = luri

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

	return
}

func LoadEventFromURI(base string, uri string) (*Event, warning.Warnings, error) {
	// Split URI into path and ID.
	path, ids := splitURIIntoPathAndIDs(uri)
	warns := warning.Warnings{}
	var err error

	// Derive requested event.
	for i, id := range ids {
		var ltce *Event
		var link string
		for {
			ltce, link, err = loadLTCObjectFromPath(base, path, id)
			if err != nil {
				goto errout
			}
			if ltce == nil || ltce.EmbedEvent == nil {
				break
			} else {
				if ltce, _, err = LoadEventFromURI(base, *ltce.EmbedEvent); err != nil {
					return nil, warns, errors.New("Wrong EmbedEvent")
				}
			}
		}

		if i == len(ids) - 1 {
			if ltce == nil {
				warns.Add("cannot find the event.")
				return nil, warns, errors.New("Event ID not resolved")
			} else {
				return ltce, warns, nil
			}
		} else {
			base = path
			path = link
		}
	}

errout:
	warns.Add("cannot find the event.")
	return nil, warns, err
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

func getPathKind(uri string) PathKind {
	if protRe := regexp.MustCompile(`^https?://`); protRe.MatchString(uri) {
		return PK_Web
	} else if filepath.IsAbs(uri) {
		return PK_Local
	} else {
		return PK_Local

		// TODO: it should eventually be returning this.
		return PK_Asset
	}
}

func getIOFileFromPath(base string, path string) (f *os.File, err error) {
	switch getPathKind(path) {
	case PK_Web:
		// TODO: send a http request with '?id=<id>'.
		// TODO: if failed, fall back to downloading 'path' and find 'id' locally.
		if reader, _, err := openLTCReaderDownloadIfNeeded(base, path); err != nil {
			return nil, err
		} else {
			if f, err := reader.Open(path); err != nil {
				return nil, err
			} else {
				return f.(*os.File), nil
			}
		}
	case PK_Local:
		if f, err := os.Open(path); err != nil {
			return nil, err
		} else {
			return f, nil
		}
	case PK_Asset:
		if reader, err := zip.OpenReader(base); err != nil {
			return nil, err
		} else {
			if f, err := reader.Open(path); err != nil {
				return nil, err
			} else {
				return f.(*os.File), nil
			}
		}
	}

	return
}

func loadLTCObjectFromPath(base string, path string, id string) (maybeLTCE *Event, link string, err error) {
	f, err := getIOFileFromPath(base, path)
	if err != nil {
		return nil, "", err
	}

	var buf map[string]any
	if _, err := toml.NewDecoder(f).Decode(&buf); err != nil {
		return nil, "", err
	} else {
		if _, ok := buf["ID"]; !ok {
			return nil, "", errors.New("Not a valid LTC object")
		}

		var ltce *Event
		if sid, ok := buf["ID"].(string); ok && len(sid) > 1 && sid[0:1] == "e" {
			ltce = &Event{}
			f.Seek(0, io.SeekStart)
			if _, err := toml.NewDecoder(f).Decode(ltce); err != nil {
				return nil, "", err
			} else {
				ltce = nil
			}
		}

		if ltce != nil {
			if ltce.EmbedChart != nil {
				return ltce, *ltce.EmbedChart, nil
			} else {
				return ltce, "", nil
			}
		} else if _, ok := buf["Link"]; ok {
			if slink, ok := buf["Link"].(string); ok {
				return nil, slink, nil
			} else {
				return nil, "", errors.New("Non-string link")
			}
		} else {
			return ltce, "", nil
		}
	}
}

func openLTCReaderDownloadIfNeeded(base string, uri string) (*zip.ReadCloser, string, error) {
	path, ids := splitURIIntoPathAndIDs(uri)
	if len(ids) != 0 {
		return nil, "", errors.New("Cannot read chart object")
	}

	switch getPathKind(path) {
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

type PathKind int
const (
	PK_Asset PathKind = iota
	PK_Local
	PK_Web
)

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

/*
func LoadFromString[T IFileObjectTypes, U IFileObjectPtr[T]](ltcstr string) (U, warning.Warnings, error) {
	var out U = new(T)
	warns := warning.Warnings{}

	if meta, err := toml.Decode(ltcstr, out); err != nil {
		warns.Add(err.Error())
		warns.Add("cannot decode TOML format.")
		return nil, warns, err
	} else {
		for _, ukey := range meta.Undecoded() {
			warns.Add("cannot decode a field '%s' in the LTC file.", ukey)
		}
	}

	moreWarns := out.Diagnose() 
	warns.Concat(moreWarns)

	return out, warns, nil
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

func getLocalPath(uri string) string {
	protRe := regexp.MustCompile(`^https?://`)
	if !protRe.MatchString(uri) {
		path, _ := splitURIIntoPathAndIDs(uri)
		return path
	} else {
		return ""
	}
}

func ReadFileFromURI(uri string) (ret []byte, err error) {
	if getLocalPath(uri) == "" {
		resp, err := http.Get(uri)
		if err != nil {
			return []byte{}, err
		} else {
			defer resp.Body.Close()
			bs, err := io.ReadAll(resp.Body)
			if err != nil {
				return []byte{}, err
			} else {
				return bs, nil
			}
		}
	} else {
		bs, err := os.ReadFile(uri)
		if err != nil {
			return []byte{}, err
		} else {
			return bs, nil
		}
	}
}

func extractObjectByLocalID(filestr string, idstr string) (ostr string, olink string, oembed string, err error) {
	filelines := strings.Split(filestr, "\n")

	idxID := -1
	idxObjHead := -1
	idxObjEnd := -1

	for i, fileline := range filelines {
		fileline = strings.TrimSpace(fileline)
		//fmt.Printf("%d : %s\n", i, fileline)

		if len(fileline) > 1 && fileline[0:1] == "[" {
			idxObjEnd = i-1
			if idxID != -1 {
				break
			}
			idxObjHead = i+1
			olink = ""
			oembed = ""
			continue
		}

		reID := regexp.MustCompile(`^ID\s*=\s*"([a-zA-Z0-9]*)"`)
		if matches := reID.FindStringSubmatch(fileline); matches != nil {
			if matches[1] == idstr {
				idxID = i
				continue
			}
		}

		// FIXME: register 'Link' only when it's in an import object.
		reLink := regexp.MustCompile(`^(?:Link)\s*=\s*"(.*?)"`)
		if matches := reLink.FindStringSubmatch(fileline); matches != nil {
			olink = matches[1]
			continue
		}

		// FIXME: register 'Embed*' only when it's in an event object.
		reEmbed := regexp.MustCompile(`^(?:EmbedChart|EmbedEvent)\s*=\s*"(.*?)"`)
		if matches := reEmbed.FindStringSubmatch(fileline); matches != nil {
			oembed = matches[1]
			continue
		}
	}

	if idxObjEnd == -1 || idxObjEnd < idxObjHead {
		idxObjEnd = len(filelines)
	}
	//fmt.Printf("idxID: %d, idxObjHead: %d, idxObjEnd: %d\n", idxID, idxObjHead, idxObjEnd)

	if idxID == -1 {
		err = errors.New("Object '" + idstr + "' not found.")
		return
	}
	if idxObjHead == -1 || idxObjHead > idxObjEnd {
		err = errors.New("Cannot find the enclosing object of ID '" + idstr + "'")
		return
	}

	ostr = strings.Join(filelines[idxObjHead:idxObjEnd], "\n")
	return
}

func readObjectFromURI(uri string) (ret string, err error) {
	// If `uri` contains ".obj/", the trailing part should be considered 
	// an object ID. Find that id from the preceding path. Otherwise, 
	// simply read the file and return.

	path, ids := splitURIIntoPathAndIDs(uri)

	if len(ids) == 0 {
		filebs, err := ReadFileFromURI(path)
		filestr := string(filebs)
		if err != nil {
			return "", err
		} else {
			ret = filestr
		}
	} else {
		// Sequentially load objects by local IDs.
		curPath := path
		for _, idstr := range ids {
			filebs, err := ReadFileFromURI(curPath)
			filestr := string(filebs)
			if err != nil {
				return "", err
			} else {
				ret = filestr
			}

			if ostr, olink, oembed, err := extractObjectByLocalID(filestr, idstr); err == nil {
				if len(oembed) != 0 {
					// If a link was detected, load it also.
					if newOstr, err := readObjectFromURI(oembed); err == nil {
						ostr = newOstr
					} else {
						return "", err
					}
				}
				ret = ostr
				curPath = olink
			} else {
				return "", err
			}
		}
	}

	return ret, nil
}

func LoadFromURI[T IFileObjectTypes, U IFileObjectPtr[T]](uri string) (U, warning.Warnings, error) {
	bs, err := readObjectFromURI(uri)
	if err != nil {
		warns := warning.Warnings{}
		warns.Add("cannot read an object from URI.")
		return nil, warns, err
	} else {
		var cwdpath string
		lpath := getLocalPath(uri)
		if lpath != "" {
			if maybeCwdpath, err := os.Getwd(); err != nil {
				cwdpath = maybeCwdpath
			} 
			os.Chdir(lpath)
		}
		ret, warns, err := LoadFromString[T, U](string(bs))
		if lpath != "" {
			os.Chdir(cwdpath)
		}
		return ret, warns, err
	}
}

func SaveToString(fobj IFileObject) (string, warning.Warnings, error) {
	warns := warning.Warnings{}

	moreWarns := fobj.Diagnose()
	warns.Concat(moreWarns)

	return fobj.getTOMLString(), warns, nil
}

// For now, saving non-file to URI is unsupported.
func SaveToURI(uri string, fobj IFileObject) (warning.Warnings, error) {
	ltcstr, warns, err := SaveToString(fobj)
	if err != nil {
		warns.Add("unsaved due to errors.")
		return warns, err
	}

	protRe := regexp.MustCompile(`^https?://`)
	if protRe.MatchString(uri) {
		// TODO: probably an online resource. upload TOML string.
		// TODO: send requests after '?'
		warns.Add("saving to an online URI is not supported yet.")
		return warns, errors.New("attempted to save to an online URI")
	} else {
		err = os.WriteFile(uri, []byte(ltcstr), 0600)
		if err != nil {
			warns.Add("cannot write to a local file at '" + uri + "'.")
			return warns, err
		}
	}

	return warns, err
}
*/

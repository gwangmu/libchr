package file

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"path/filepath"
)

type PathKind int
const (
	PK_Unknown PathKind = iota
	PK_Asset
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

func CheckAssetPathSanity(apath string, blocklist []string) error {
	if GetPathKind(apath) != PK_Asset {
		return errors.New("Not an asset path") 
	}

	if strings.HasPrefix(apath, ".chart") || apath == ".meta" {
		return errors.New("Invalid asset name")
	}

	if slices.Contains(blocklist, apath) {
		return errors.New("Asset already exists")
	}
	
	return nil
}

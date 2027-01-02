package libchr

import (
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"time"
	"maps"
	"regexp"
	"io/fs"
	"path/filepath"

	"github.com/gwangmu/libchr/warning"
	"github.com/gwangmu/libchr/internal/file"
)

var (
	ErrPassword = file.ErrPassword
)

type Chart struct {
	Version Version
	CalendarSystem string
	NoteFormat string

	Subject Subject

	attrs map[string][]string

	// `events`, `annexs`, and `imports` will contain imported objects, too.
	events map[string][]*Event			// By category, sorted by StartDate
	annexs []*Annex
	imports []*Import

	embeddingEvent *Event	// Only if this chart is embedded as a subchart. 
	importingObj *Import	// Only if this chart is imported.

	filepath string			// Backing CHR archive. This may be empty.
	cache file.Cache 		// This exists on demand.
	defaultTimezone *time.Location

	meta map[string]string 	// Metadata map
	oldPasswd string 		// TODO: in-memory protection
	newPasswd string 		// TODO: in-memory protection
}

//-- interface IChart (package internal)

func (this *Chart) GetEmbeddingEvent() *Event {
	return this.embeddingEvent
}

func (this *Chart) GetStringifiedSubjectName() string {
	return this.Subject.Name.String()
}

func (this *Chart) resolveReferenceTo(obj IMajor) {
	// Ensure it's the main object itself, not just the common part. 
	obj = obj.GetEnclosingObject()

	// If any chart event points to 'obj', resolve 'ContinuedFrom'.
	if eobj, ok := obj.(*Event); ok {
		for _, evs := range this.events {
			for _, ceobj := range evs {
				ceobj.ContinuedFrom.Link(eobj, false)
			}
		}
		// NOTE: subchart objects should be resolved when it's loaded.
	}

	// Resolve the references from existing annexs to 'obj'.
	for _, caobj := range this.annexs {
		caobj.AttachTo.Link(obj, false)
		caobj.ExtraNoteOf.Link(obj, false)
	}
}

func (this *Chart) unresolveReferenceTo(obj IMajor) {
	// Ensure it's the main object itself, not just the common part. 
	obj = obj.GetEnclosingObject()

	// If 'obj' points to an event, unresolve 'ContinuedFrom'.
	if eobj, ok := obj.(*Event); ok {
		if eobj.IsChartEmbedding() && eobj.IsSubchartLoaded() {
			subchart, _ := eobj.GetSubchart()
			for _, scobj := range subchart.GetAllMajors(true) {
				this.unresolveReferenceTo(scobj)
			}
		}

		for _, evs := range this.events {
			for _, event := range evs {
				event.ContinuedFrom.Unlink(eobj, false)
			}
		}
	}

	// Unresolve the references from existing annexs to 'obj'.
	for _, annex := range this.annexs {
		annex.AttachTo.Unlink(obj, false)
		annex.ExtraNoteOf.Unlink(obj, false)
	}
}

func (this *Chart) changeAnnexCreateDate(aobj *Annex) {
	tmpans := removeMajorFromSlice[Annex](this.annexs, aobj)
	this.annexs = insertAnnexToSlice(tmpans, aobj)
}

func (this *Chart) changeEventStartDate(eobj *Event) {
	category := eobj.GetCategory()
	tmpevs := removeMajorFromSlice[Event](this.events[category], eobj)
	this.events[category] = insertEventToSlice(tmpevs, eobj)
}

func (this *Chart) changeEventCategory(eobj *Event, oldc string) {
	newc := eobj.GetCategory()
	this.events[oldc] = removeMajorFromSlice[Event](this.events[oldc], eobj)
	this.ReserveEventCategory(newc)
	this.events[newc] = insertEventToSlice(this.events[newc], eobj)
}

//-- interface IWarningObj

func (this Chart) Summary() (ret string) {
	ret = "the CHR chart"
	if !this.Subject.IsUnknown() {
		ret += " for " + this.Subject.Summary()
	} else if this.filepath != "" {
		ret += " from the file at '" + this.filepath + "'"
	}
	return
}

func (this Chart) IsUnknown() bool {
	return this.Subject.IsUnknown() && this.filepath == ""
}

//-- struct Subject: interface IExportable[file.File]

func (this *Chart) export() (ret file.File, warns warning.Warnings) {
	var moreWarns warning.Warnings

	ret.Filepath = filepath.ToSlash(this.filepath)
	ret.Header.Version = this.Version.Summary()
	ret.Header.CalendarSystem = this.CalendarSystem
	ret.Header.NoteFormat = this.NoteFormat
	ret.Header.Attrs = convAttrsChartToFile(this.attrs)
	ret.Cache = this.cache

	ret.Metadata = this.meta
	ret.OldPasswd = this.oldPasswd
	ret.NewPasswd = this.newPasswd

	if this.IsExplicitNoPassword() {
		ret.NewPasswd = ""
	}

	ret.Subject, moreWarns = this.Subject.export()
	warns.Concat(moreWarns)

	for category, evs := range this.events {
		for _, eobj := range evs {
			if category != eobj.GetCategory() {
				warns.Add("!!!INTERNAL WARN!!! @0@ isn't classified as the same category in the chart.", eobj)
			}

			// Only export chart-local objects.
			if (eobj.parent == nil && this.embeddingEvent == nil && this.importingObj == nil) ||
				(eobj.parent != nil && (this.embeddingEvent == eobj.parent || this.importingObj == eobj.parent)) {
				var feobj file.Event
				feobj, moreWarns = eobj.export()
				warns.Concat(moreWarns)
				ret.Event = append(ret.Event, feobj)
			}
		}
	}

	for _, aobj := range this.annexs {
		// Only export chart-local objects.
		if (aobj.parent == nil && this.embeddingEvent == nil && this.importingObj == nil) ||
			(aobj.parent != nil && (this.embeddingEvent == aobj.parent || this.importingObj == aobj.parent)) {
			var faobj file.Annex
			faobj, moreWarns = aobj.export()
			warns.Concat(moreWarns)
			ret.Annex = append(ret.Annex, faobj)
		}
	}

	for _, iobj := range this.imports {
		// Only export chart-local objects.
		if (iobj.parent == nil && this.embeddingEvent == nil && this.importingObj == nil) ||
			(iobj.parent != nil && (this.embeddingEvent == iobj.parent || this.importingObj == iobj.parent)) {
			var fiobj file.Import
			fiobj, moreWarns = iobj.export()
			warns.Concat(moreWarns)
			ret.Import = append(ret.Import, fiobj)
		}
	}

	// NOTE: `this.embeddingEvent` is not exported.
	// NOTE: `this.importingObj` is not exported.

	return
}

//-- method (main object association)

func (this *Chart) getNextNumberID(kind MajorKind) mNumberID {
	mainobjArr := []IMajor{}

	switch kind {
	case MOK_Event:
		for _, evs := range this.events {
			for _, o := range evs {
				mainobjArr = append(mainobjArr, o)
			}	
		}
	case MOK_Annex:
		for _, o := range this.annexs {
			mainobjArr = append(mainobjArr, o)
		}
	case MOK_Import:
		for _, o := range this.imports {
			mainobjArr = append(mainobjArr, o)
		}
	default:
		return mNID_Invalid
	}

	// Next next ID = Max existing numID + 1
	// FIXME: error out if 'maxNumID' == UINT_MAX - 1. Unlikely, but still.
	var maxNumID mNumberID = 0
	for _, mainobj := range mainobjArr {
		if mainobj.getNumberID() == mNID_Invalid {
			continue
		}
		maxNumID = max(maxNumID, mainobj.getNumberID())
	}
	if maxNumID == mNID_Max {
		panic("Cannot get new number ID.")
	} else {
		return maxNumID + 1
	}
}

//-- method (getters)

func (this *Chart) IsExplicitNoPassword() bool {
	_, err := this.GetMetadata("NoPassword")
	return err == nil
}

func (this *Chart) GetPassword() string {
	return this.newPasswd
}

func (this *Chart) GetOrgPassword() string {
	return this.oldPasswd
}

func (this *Chart) GetMetadata(k string) (string, error) {
	if v, ok := this.meta[k]; !ok {
		return "", errors.New("No metadata for the requested key")
	} else {
		return v, nil
	}
}

func (this *Chart) GetDefaultTimezone() *time.Location {
	return this.defaultTimezone
}

func (this *Chart) GetFilepath() string {
	return this.filepath
}

func (this *Chart) GetEvents() []*Event {
	ret := []*Event{}
	for _, evs := range this.events {
		ret = append(ret, evs...)
	}
	return ret
}

func (this *Chart) GetAnnexs() []*Annex {
	return this.annexs
}

func (this *Chart) GetImports() []*Import {
	return this.imports
}

func (this *Chart) GetAssetPaths() []string {
	asspaths := []string{}
	wopaths := []string{}

	cache := this.getCache()
	if cache.IsValid() {
		filepath.WalkDir(cache.GetBackingDirPath(), func (p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}

			rp := cache.ConvPathLocalToAsset(p)
			if d.IsDir() && strings.HasPrefix(rp, ".chart") {
				return fs.SkipDir
			}
			if cache.IsWhiteout(rp) {
				wopaths = append(wopaths, rp)
			} else {
				asspaths = append(asspaths, rp)
			}
			return nil
		})
	}
	
	if this.filepath != "" {
		if reader, _, err := file.OpenCHRReader(nil, "", this.filepath); err == nil {
			for _, f := range reader.File {
				if strings.HasPrefix(f.Name, ".chart") || f.Name == ".meta" || f.FileInfo().IsDir() {
					continue
				}
				if !slices.Contains(asspaths, f.Name) {
					asspaths = append(asspaths, f.Name)
				}
			}
			reader.Close()
		}
	}

	ret := []string{}
	for _, ap := range asspaths {
		if !slices.Contains(wopaths, ap) {
			ret = append(ret, ap)
		}
	}
	return ret
}

func (this *Chart) GetAsset(path string) ([]byte, error) {
	if f := this.GetAssetOSFile(path); f == nil {
		return []byte{}, errors.New("Cannot find asset")
	} else {
		defer f.Close()
		if bs, err := io.ReadAll(f); err == nil {
			return bs, nil
		} else {
			return []byte{}, errors.New("Cannot read asset")
		}
	}
}

// NOTE: Make sure to close it after use!!!
func (this *Chart) GetAssetOSFile(apath string) *os.File {
	if err := file.CheckAssetPathSanity(apath, []string{}); err != nil {
		return nil
	}

	cache := this.getCache()
	
	if cache.IsValid() {
		if cache.IsWhiteout(apath) {
			return nil
		}

		lpath := cache.ConvPathAssetToLocal(apath)

		// If not cached, cache it. 
		if _, err := os.Stat(lpath); err != nil {
			if this.filepath == "" {
				return nil
			} else if tpath, err := file.LocalizeURI(nil, this.filepath, apath); err != nil {
				return nil
			} else if err := this.moveTempFileToCache(apath, tpath); err != nil {
				os.Remove(tpath)
				return nil 
			}
		}

		if f, err := os.Open(lpath); err != nil {
			return nil
		} else {
			return f
		}
	} else {
		if tpath, err := file.LocalizeURI(nil, this.filepath, apath); err != nil {
			return nil
		} else if f, err := os.Open(tpath); err != nil {
			os.Remove(tpath)
			return nil
		} else {
			os.Remove(tpath)	// Remove the (would-be) garbage ahead-of-time.
			return f
		}
	}
	
	return nil
}

func (this *Chart) GetAttrKeys() []string {
	return slices.Collect(maps.Keys(this.attrs))
}

func (this *Chart) GetAttrs(key string) []string {
	if attrlist, ok := this.attrs[key]; ok {
		// `attrlist` CANNOT be an empty list. (at least [""])
		return attrlist
	} else {
		return []string{}
	}
}

func (this *Chart) HasAttrKey(key string) bool {
	_, ok := this.attrs[key]
	return ok 
}

func (this *Chart) HasChangedPassword() bool {
	return this.oldPasswd != this.newPasswd
}

//-- method (setters)

func (this *Chart) SetExplicitNoPassword(nopasswd bool) {
	if nopasswd {
		this.SetMetadata("NoPassword", "true")
	} else {
		this.RemoveMetadata("NoPassword")
	}
}

func (this *Chart) SetPassword(passwd string) {
	this.newPasswd = passwd
}

func (this *Chart) SetMetadata(k string, v string) {
	this.meta[k] = v
}

func (this *Chart) RemoveMetadata(k string) {
	delete(this.meta, k)
}

func (this *Chart) SetDefaultTimezone(tz *time.Location) {
	this.defaultTimezone = tz
}

func (this *Chart) SetSubject(subject Subject) {
	this.Subject.setParent(nil)
	subject.setParent(this)
	this.Subject = subject
}

func (this *Chart) setEmbeddingEvent(o *Event) {
	this.embeddingEvent = o
}

func (this *Chart) AddAttr(key string, value string) {
	if _, ok := this.attrs[key]; !ok {
		this.attrs[key] = []string{}
	}
	this.attrs[key] = append(this.attrs[key], value)
}

func (this *Chart) RemoveAttrKey(key string) {
	if _, ok := this.attrs[key]; ok {
		delete(this.attrs, key)
	}
}

func (this *Chart) RemoveAttr(key string, value string) {
	if attrlist, ok := this.attrs[key]; ok {
		for i, elem := range attrlist {
			if elem == value {
				newattrlist := append(attrlist[:i], attrlist[i+1:]...)
				if len(newattrlist) != 0 {
					this.attrs[key] = newattrlist
				} else {
					delete(this.attrs, key)
				}
				return
			}
		}
	}
}

func (this *Chart) ClearAttrs() {
	this.attrs = map[string][]string{}
}

//-- method (main object manipulation)

func (this *Chart) GetObjectByQualifiedID(absQualID string) IMajor {
	return this.getObjectByQualID(absQualID, this)
}

func (this *Chart) GetObjectByIntrinsicID(intrID string) IMajor {
	objs := this.getObjectsWithIDGetter(intrID, func (obj IMajor) string {
		return obj.GetIntrinsicID()
	}, true)

	if len(objs) > 0 {
		return objs[0]
	} else {
		return nil
	}
}

func (this *Chart) GetAllObjectsByIntrinsicID(intrID string) []IMajor {
	return this.getObjectsWithIDGetter(intrID, func (obj IMajor) string {
		return obj.GetIntrinsicID()
	}, false)
}

func (this *Chart) GetAllMajors(inclLoadedSubchartObjs bool) (ret []IMajor) {
	for _, evs := range this.events {
		for _, eobj := range evs {
			ret = append(ret, eobj)
			if inclLoadedSubchartObjs && eobj.IsChartEmbedding() && eobj.IsSubchartLoaded() {
				schart, _ := eobj.GetSubchart()
				for _, seobj := range schart.GetAllMajors(true) {
					ret = append(ret, seobj)
				}
			}
		}
	}
	for _, aobj := range this.annexs {
		ret = append(ret, aobj)
	}
	for _, iobj := range this.imports {
		ret = append(ret, iobj)
	}
	return
}

func (this *Chart) GetEventCategories() []string {
	return slices.Collect(maps.Keys(this.events))
}

func (this *Chart) GetEventsInCategory(category string) []*Event {
	if evs, ok := this.events[category]; ok {
		return evs
	} else {
		return []*Event{}
	}
}

func (this *Chart) GetUnknownDateEventsInCategory(category string) (ret []*Event) {
	if evs, ok := this.events[category]; !ok {
		return
	} else {
		inbound := false 
		for _, eobj := range evs {
			if !inbound {
				// Check inbound (based on StartDate).
				inbound = eobj.GetStartDate().IsFloating() && eobj.GetEndDate().IsFloating()
			}
			
			if inbound {
				if !(eobj.GetStartDate().IsFloating() && eobj.GetEndDate().IsFloating()) {
					break
				}
			}

			if inbound {
				ret = append(ret, eobj)
			}
		}
		return
	}
}

// start, end: all inclusive.
func (this *Chart) GetEventsInCategoryBetween(category string, start Time, end Time) (ret []*Event) {
	start.SetUsage(TUK_Start)
	end.SetUsage(TUK_End)

	if evs, ok := this.events[category]; !ok {
		return
	} else {
		inbound := false 
		for _, eobj := range evs {
			if !inbound {
				// Check inbound (based on StartDate).
				inbound = eobj.GetStartDate().IsAfter(start)
			}
			
			if inbound {
				// Check out-of-bound (based on StartDate).
				if eobj.GetStartDate().IsAfter(end) {
					break
				}
			}

			if inbound {
				// Add if it's actually inbound.
				if end.IsAfter(eobj.GetEndDate()) {
					ret = append(ret, eobj)
				}
			}
		}
		return
	}
}

func (this *Chart) GetAnnexsBetween(start Time, end Time) (ret []*Annex) {
	start.SetUsage(TUK_Start)
	end.SetUsage(TUK_End)

	inbound := false 
	for _, aobj := range this.annexs {
		if !inbound {
			// Check inbound (based on CreateDate).
			inbound = aobj.GetCreateDate().IsAfter(start)
		}
		
		if inbound {
			// Check out-of-bound (based on CreateDate).
			if aobj.GetCreateDate().IsAfter(end) {
				break
			}
		}

		if inbound {
			ret = append(ret, aobj)
		}
	}
	return
}

func (this *Chart) GetUnknownDateAnnexs() (ret []*Annex) {
	inbound := false 
	for _, aobj := range this.annexs {
		if !inbound {
			// Check inbound (based on CreateDate).
			inbound = aobj.GetCreateDate().IsFloating()
		}
		
		if inbound {
			// Check out-of-bound (based on CreateDate).
			if !aobj.GetCreateDate().IsFloating() {
				break
			}
		}

		if inbound {
			ret = append(ret, aobj)
		}
	}
	return
}

func (this *Chart) AddObject(obj IMajor) error {
	if obj == nil || obj.GetKind() == MOK_Unknown {
		return errors.New("Bogus object. Cannot add to the chart")
	}

	obj = obj.GetEnclosingObject()
	objKind := obj.GetKind()

	switch objKind {
	case MOK_Event:
		eobj, _ := obj.(*Event)

		// Skip if already added.
		category := eobj.GetCategory()
		if evs, ok := this.events[category]; ok {
			if slices.Contains(evs, eobj) {
				return errors.New("Object already exist")
			}
		}

		// Associate 'obj' to this chart.
		obj.setChart(this)
		if obj.getNumberID() == mNID_Unassigned {
			nnid := this.getNextNumberID(objKind)
			obj.setNumberID(nnid)
		}

		// Resolve references.
		this.resolveReferenceTo(eobj)
		eobj.resolveReferenceTo(this)

		// Insert 'obj' to the slice.
		this.ReserveEventCategory(category)
		this.events[category] = insertEventToSlice(this.events[category], eobj)
	case MOK_Annex:
		aobj, _ := obj.(*Annex)

		// Skip if already added.
		if slices.Contains(this.annexs, aobj) {
			return errors.New("Object already exist")
		}

		// Associate 'obj' to this chart.
		obj.setChart(this)
		if obj.getNumberID() == mNID_Unassigned {
			nnid := this.getNextNumberID(objKind)
			obj.setNumberID(nnid)
		}

		// Resolve references.
		this.resolveReferenceTo(aobj)
		aobj.resolveReferenceTo(this)

		// Insert 'obj' to the slice.
		this.annexs = insertAnnexToSlice(this.annexs, aobj)
	case MOK_Import:
		iobj, _ := obj.(*Import)

		// Skip if already added.
		if slices.Contains(this.imports, iobj) {
			return errors.New("Object already exist")
		}

		// Associate 'obj' to this chart.
		obj.setChart(this)
		if obj.getNumberID() == mNID_Unassigned {
			nnid := this.getNextNumberID(objKind)
			obj.setNumberID(nnid)
		}

		// Resolve references.
		this.resolveReferenceTo(iobj)
		iobj.resolveReferenceTo(this)

		// Insert 'obj' to the slice.
		this.imports = append(this.imports, iobj)

		// Recursively add imported objects.
		this.addImportedObjects(iobj)
	}

	return nil
}

func (this *Chart) addImportedObjects(iobj *Import) {
	if iobj.IsLoaded() {
		for _, imobj := range iobj.GetDirectImportedEvents() {
			// The number ID shouldn't have been changed, but correct it
			// anyway as a precautionary measure.
			orgNumID := imobj.numID
			this.AddObject(imobj)
			imobj.setNumberID(orgNumID)	
		}
		for _, imobj := range iobj.GetDirectImportedAnnexs() {
			orgNumID := imobj.numID
			this.AddObject(imobj)
			imobj.setNumberID(orgNumID)
		}
		for _, imobj := range iobj.GetDirectImportedImports() {
			orgNumID := imobj.numID
			this.AddObject(imobj)
			imobj.setNumberID(orgNumID)
		}
	}
}

func (this *Chart) RemoveObject(obj IMajor) {
	if obj == nil || obj.GetKind() == MOK_Unknown {
		return
	}

	objKind := obj.GetKind()

	switch objKind {
	case MOK_Event:
		eobj, _ := obj.(*Event)

		// Unresolve references.
		this.unresolveReferenceTo(eobj)
		eobj.unresolveReferenceTo(this)

		// Remove 'obj' from the slice.
		category := eobj.GetCategory()
		this.events[category] = removeMajorFromSlice[Event](this.events[category], eobj)

		// Dissociate 'obj' to this chart.
		obj.setChart(nil)
		obj.setNumberID(mNID_Unassigned)
	case MOK_Annex:
		aobj, _ := obj.(*Annex)

		// Unresolve references.
		this.unresolveReferenceTo(aobj)
		aobj.unresolveReferenceTo(this)

		// Remove 'obj' from the slice.
		this.annexs = removeMajorFromSlice[Annex](this.annexs, aobj)

		// Dissociate 'obj' to this chart.
		obj.setChart(nil)
		obj.setNumberID(mNID_Unassigned)
	case MOK_Import:
		iobj, _ := obj.(*Import)

		// Recursively remove imported objects.
		this.removeImportedObjects(iobj)

		// Unresolve references.
		this.unresolveReferenceTo(iobj)
		iobj.unresolveReferenceTo(this)

		// Remove 'obj' from the slice.
		this.imports = removeMajorFromSlice[Import](this.imports, iobj)
		for _, ieobj := range iobj.GetAllImportedEvents() {
			category := ieobj.GetCategory()
			this.events[category] = removeMajorFromSlice[Event](this.events[category], ieobj)
		}
		for _, iaobj := range iobj.GetAllImportedAnnexs() {
			this.annexs = removeMajorFromSlice[Annex](this.annexs, iaobj)
		}
		for _, iiobj := range iobj.GetAllImportedImports() {
			this.imports = removeMajorFromSlice[Import](this.imports, iiobj)
		}

		// Dissociate 'obj' to this chart.
		obj.setChart(nil)
		obj.setNumberID(mNID_Unassigned)
	}
}

func (this *Chart) removeImportedObjects(iobj *Import) {
	if iobj.IsLoaded() {
		for _, imobj := range iobj.GetDirectImportedEvents() {
			orgNumID := imobj.numID
			this.RemoveObject(imobj)
			imobj.setChart(iobj.loadedChart)
			imobj.setNumberID(orgNumID)
		}
		for _, imobj := range iobj.GetDirectImportedAnnexs() {
			orgNumID := imobj.numID
			this.RemoveObject(imobj)
			imobj.setChart(iobj.loadedChart)
			imobj.setNumberID(orgNumID)
		}
		for _, imobj := range iobj.GetDirectImportedImports() {
			orgNumID := imobj.numID
			this.RemoveObject(imobj)
			imobj.setChart(iobj.loadedChart)
			imobj.setNumberID(orgNumID)
		}
	}
}

func (this *Chart) AddAsset(apath string, data []byte, overwrite bool) error {
	blist := []string{}
	if !overwrite {
		blist = this.GetAssetPaths()
	}
		
	if err := file.CheckAssetPathSanity(apath, blist); err != nil {
		return err
	}

	if tmpltcaf, err := os.CreateTemp("", "tmpltca"); err != nil {
		return err
	} else {
		defer tmpltcaf.Close()
		if _, err := tmpltcaf.Write(data); err != nil {
			return err
		} else {
			return this.moveTempFileToCache(apath, tmpltcaf.Name())
		}
	}
}

func (this *Chart) AddAssetByURI(apath string, uri string, overwrite bool) error {
	blist := []string{}
	if !overwrite {
		blist = this.GetAssetPaths()
	}
		
	if err := file.CheckAssetPathSanity(apath, blist); err != nil {
		return err
	}

	if luri, err := file.LocalizeURI(this.GetAssetOSFile, "", uri); err != nil {
		return err
	} else {
		return this.moveTempFileToCache(apath, luri)
	}
}

func (this *Chart) ReserveEventCategory(category string) {
	if _, ok := this.events[category]; !ok {
		this.events[category] = []*Event{}
	}
}

func (this *Chart) RenameEventCategory(oldname string, newname string) {
	if oldname == newname {
		return
	}

	if _, ok := this.events[oldname]; ok {
		events := this.events[oldname]
		delete(this.events, oldname)

		for _, eobj := range events {
			eobj.setCategoryRaw(newname)
		}
		this.events[newname] = events
	}
}

// Remove the category only if it's empty.
func (this *Chart) RemoveEventCategory(category string) error {
	if evs, ok := this.events[category]; ok {
		if len(evs) != 0 {
			return errors.New("Not an empty category")
		} else {
			delete(this.events, category)
		}
	}
	return nil
}

func (this *Chart) RemoveAsset(apath string) error {
	if err := file.CheckAssetPathSanity(apath, []string{}); err != nil {
		return err
	}

	cache := this.getCache()
	if !cache.IsValid() {
		return errors.New("No cachedir")
	}

	// Check an asset exists at 'apath'.
	if f := this.GetAssetOSFile(apath); f == nil {
		return errors.New("No asset")
	}

	return cache.CreateWhiteout(apath)
}

func (this *Chart) ExtractAsset(apath string, lpath string) error {
	if err := file.CheckAssetPathSanity(apath, []string{}); err != nil {
		return err 
	}

	if tpath, err := file.LocalizeURI(this.GetAssetOSFile, "", apath); err != nil {
		return err
	} else {
		defer os.Remove(tpath)
		err := os.Rename(tpath, lpath)
		if err != nil {
			// Last resort: copy file.
			tfile, err := os.Open(tpath)
			if err != nil {
				return err
			}
			defer tfile.Close()

			lfile, err := os.Create(lpath)
			if err != nil {
				return err
			}
			defer lfile.Close()

			_, err = io.Copy(lfile, tfile)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

//-- method (creation & save)

func createChartFromParsed(o *file.File) (*Chart, warning.Warnings) {
	if o == nil {
		return CreateEmptyChart(), warning.Warnings{}
	}

	chart := CreateEmptyChart()
	warns := warning.Warnings{}

	// Load metadata-ish fragments.
	chart.meta = o.Metadata
	chart.oldPasswd = o.OldPasswd
	chart.newPasswd = o.NewPasswd

	if chart.meta == nil {
		chart.meta = map[string]string{}
	}

	// Load small preamble objects.
	chart.filepath = filepath.FromSlash(o.Filepath)
	chart.Version = GetVersion(o.Header.Version)
	chart.CalendarSystem = o.Header.CalendarSystem
	chart.NoteFormat = o.Header.NoteFormat
	chart.attrs = convAttrsFileToChart(o.Header.Attrs)

	// Load subject object.
	subject, moreWarns := createSubjectFromParsed(o.Subject)
	warns.Concat(moreWarns)
	subject.setParent(chart)
	chart.Subject = subject

	// Load event objects.
	for _, fevent := range o.Event {
		cevent, moreWarns := createEventFromParsed(fevent)
		warns.Concat(moreWarns)
		chart.AddObject(cevent)
	}
	
	// Load annex objects.
	for _, fannex := range o.Annex {
		cannex, moreWarns := createAnnexFromParsed(fannex)
		warns.Concat(moreWarns)
		chart.AddObject(cannex)
	}

	// Load import objects.
	for _, fimport := range o.Import {
		cimport, moreWarns := createImportFromParsed(fimport)
		warns.Concat(moreWarns)
		chart.AddObject(cimport)
	}

	// Diagnose main objects. (non-local: comfirmed after adding to chart)
	for _, cevs := range chart.events {
		for _, cevent := range cevs {
			if cevent.parent == nil {
				warns.Concat(cevent.DiagnoseNonLocal())
			}
		}
	}
	for _, cannex := range chart.annexs {
		if cannex.parent == nil {
			warns.Concat(cannex.DiagnoseNonLocal())
		}
	}
	for _, cimport := range chart.imports {
		if cimport.parent == nil {
			warns.Concat(cimport.DiagnoseNonLocal())
		}
	}

	return chart, warns
}

func CreateChart(uri string, passwd string) (*Chart, warning.Warnings, error) {
	// As a small service, put a relative path "./" in front.
	// Without this, the components down the road will try to load the chart
	// from the asset pool (which we don't have at this point).
	if file.GetPathKind(uri) == file.PK_Asset {
		uri = "." + string(os.PathSeparator) + uri
	}

	// FIXME: change directory. or better: append relative path with local uri dir.

	// Parse CHR file in TOML format.
	ltcf, warns, err := file.LoadFileFromURI(nil, uri, passwd)
	if err != nil {
		chart, _ := createChartFromParsed(ltcf)
		return chart, warns, err
	}

	// Recursively convert (TOML-format) file to (in-memory) chart.
	chart, warnsMore := createChartFromParsed(ltcf)
	warns = append(warns, warnsMore...)

	return chart, warns, nil
}

func CreateEmptyChart() *Chart {
	return &Chart{
		Version: VER_26_09_1,
		CalendarSystem: "",
		NoteFormat: "",

		Subject: Subject{},

		attrs: map[string][]string{},

		events: map[string][]*Event{},
		annexs: []*Annex{},
		imports: []*Import{},

		embeddingEvent: nil,

		filepath: "",
		cache: file.Cache{}, 

		meta: map[string]string{},
	}
}

func (this *Chart) SaveAt(filepath string) (warns warning.Warnings, err error) {
	if file.GetPathKind(filepath) == file.PK_Asset {
		filepath = "." + string(os.PathSeparator) + filepath 
	}

	fobj, moreWarnsE := this.export()
	warns.Concat(moreWarnsE)

	moreWarnsS, err := file.SaveFileToURI(nil, filepath, &fobj)
	warns.Concat(moreWarnsS)
	if err == nil {
		this.filepath = filepath
	} else {
		warns.Add("file not saved.")
	}

	return warns, err
}

func (this *Chart) Save() (warning.Warnings, error) {
	if this.filepath == "" {
		warns := warning.Warnings{}
		warns.Add("no backing CHR. cannot save.")
		return warns, errors.New("no backing file")
	} else {
		return this.SaveAt(this.filepath)
	}
}

// Warning: this doesn't save!
func (this *Chart) Close() {
	// TODO: recursive close

	if this.importingObj != nil {
		this.importingObj.SetLink("")
		this.importingObj = nil
	}

	if this.embeddingEvent != nil {
		this.embeddingEvent.unloadEmbeddedChart()
		this.embeddingEvent = nil
	}
		
	// Nuke cache.
	if this.cache.IsValid() {
		this.cache.Nuke()
	}

	*this = *CreateEmptyChart()
}

//-- method (util)

func (this *Chart) getCache() file.Cache {
	if !this.cache.IsValid() {
		// If needed, create a cache dir.
		this.cache = file.CreateCache()
	}

	return this.cache
}

func (this *Chart) moveTempFileToCache(apath string, tpath string) error {
	cache := this.getCache()
	if !cache.IsValid() {
		return errors.New("Cannot create cache dir")
	}

	lpath := cache.ConvPathAssetToLocal(apath)
	os.MkdirAll(filepath.Dir(lpath), os.ModePerm)
	err := os.Rename(tpath, lpath)
	if err == nil {
		return nil
	}

	// As a fallback mechanism, create a cache entry and copy contents.
	if fa, err := os.Create(lpath); err == nil {
		defer fa.Close()
		if ft, err := os.Open(tpath); err == nil {
			defer ft.Close()
			if _, err := io.Copy(fa, ft); err == nil {
				return nil
			}
		}
	}

	return errors.New("Cannot move a temporary file to the cache")
}

func (this *Chart) getObjectByQualID(qualID string, baseChart *Chart) IMajor {
	if baseChart == nil {
		baseChart = this
	}

	inChartQualIDs := splitIntoInChartQualIDs(qualID)
	curChart := baseChart 
	for i, inChartQualID := range inChartQualIDs {
		curObj := curChart.getObjectByInChartQualID(inChartQualID, curChart)

		if curObj != nil {
			if i == len(inChartQualIDs) - 1 {
				return curObj
			} else if eobj, ok := curObj.(*Event); ok {
				if eobj.IsChartEmbedding() && eobj.IsSubchartLoaded() {
					curChart, _ = eobj.GetSubchart()
					continue
				} else {
					break
				}
			}
		}
	}
	return nil
}

func (this *Chart) getObjectByInChartQualID(relQualID string, baseChart *Chart) IMajor {
	objs := this.getObjectsWithIDGetter(relQualID, func (obj IMajor) string {
		return obj.GetRelQualifiedID(baseChart)
	}, true)

	if len(objs) > 0 {
		return objs[0]
	} else {
		return nil
	}
}

func (this *Chart) getObjectsWithIDGetter(id string, idGetter func(IMajor) string, onlyFirst bool) (ret []IMajor) {
	objKind := findObjectKindByID(id)
	switch objKind {
	case MOK_Event:
		for _, evs := range this.events {
			for _, event := range evs {
				if idGetter(event) == id {
					ret = append(ret, event)
					if onlyFirst {
						return
					}
				}
			}
		}
	case MOK_Annex:
		for _, annex := range this.annexs {
			if idGetter(annex) == id {
				ret = append(ret, annex)
				if onlyFirst {
					return
				}
			}
		}
	case MOK_Import:
		for _, cimport := range this.imports {
			if idGetter(cimport) == id {
				ret = append(ret, cimport)
				if onlyFirst {
					return
				}
			}
		}
	}
	return 
}

func splitIntoInChartQualIDs(absQualID string) (ret []string) {
	re := regexp.MustCompile(`e[0-9]+/`)

	prevI := 0
	for prevI < len(absQualID) {
		if idxs := re.FindStringIndex(absQualID[prevI:]); idxs != nil {
			ret = append(ret, absQualID[prevI:prevI+idxs[1]-1])
			prevI += idxs[1]
		} else {
			break
		}
	}
	if prevI < len(absQualID) {
		ret = append(ret, absQualID[prevI:])
	}

	return 
}

func findObjectKindByID(id string) MajorKind {
	ids := strings.Split(id, "/")
	if len(ids) != 0 {
		lastid := ids[len(ids)-1]
		re := regexp.MustCompile(`^([a-z])[0-9]+$`)
		if match := re.FindStringSubmatch(lastid); match != nil {
			kind, _ := GetMajorKind(match[1])
			return kind
		}
	}
	return MOK_Unknown
}

func insertEventToSlice(evs []*Event, eobj *Event) (ret []*Event) {
	// Events are inserted by its start date (ascending).
	inserted := false
	for i, oeobj := range evs {
		if oeobj.GetStartDate().IsAfter(eobj.GetStartDate()) {
			ret = slices.Insert(evs, i, eobj)
			inserted = true
			break
		}
	}
	if !inserted {
		ret = append(evs, eobj)
	}
	return
}

func insertAnnexToSlice(ans []*Annex, aobj *Annex) (ret []*Annex) {
	// Annexs are inserted by its creation date (ascending).
	inserted := false
	for i, oaobj := range ans {
		if oaobj.GetCreateDate().IsAfter(aobj.GetCreateDate()) {
			ret = slices.Insert(ans, i, aobj)
			inserted = true
			break
		}
	}
	if !inserted {
		ret = append(ans, aobj)
	}
	return
}

func removeMajorFromSlice[T any, TPtr iMajorPtr[T]](objs []TPtr, obj TPtr) []TPtr {
	idx := slices.Index(objs, obj)
	if idx != -1 {
		return slices.Delete(objs, idx, idx+1)
	} else {
		return objs
	}
}

//-- struct Subject

type Subject struct {
	Name Name
	Sex string

	chart *Chart
	startDate Time
	endDate Time
}

//-- struct Subject: interface IWarningObj

func (this Subject) Summary() (ret string) {
	ret = this.Name.Summary()
	
	extraStr := warning.BuildSummaryString(
		wse{"", this.Sex}, 
		wse{"started", this.startDate},
		wse{"ended", this.endDate},
	)
	if (len(extraStr) > 0) {
		ret += " (" + extraStr + ")"
	}
	return
}

func (this Subject) IsUnknown() bool {
	return this.Name.IsUnknown() && this.startDate.IsUnknown() &&
			this.endDate.IsUnknown() && this.Sex == ""
}

//-- struct Subject: interface IDiagnosable

func (this *Subject) DiagnoseLocal() (warns warning.Warnings) {
	if this.Name.IsUnknown() {
		warns.Add("unknown subject.")
	}

	if this.endDate.IsFloating() {
		this.endDate = InfiniteFuture
		this.endDate.SetUsage(TUK_End)
	}

	if this.startDate.IsFloating() {
		this.startDate = InfinitePast
		this.startDate.SetUsage(TUK_End)
	}
       
	amb, inv := this.correctStartEndDates()
	if amb {
        warns.Add("@0@ had an ambiguous date. corrected.", this)
    }
	if inv {
        warns.Add("@0@ had an inverted start/end date pair. corrected.", this)
    }

	return
}

func (this *Subject) DiagnoseNonLocal() warning.Warnings {
	return warning.Warnings{}
}

//-- struct Subject: method (getters)

func (this *Subject) GetParent() *Chart {
	return this.chart
}

func (this *Subject) GetStartDate() Time {
	r := this.startDate.Clone()
	if this.chart != nil && this.chart.defaultTimezone != nil {
		r.SetDefaultTimezone(this.chart.defaultTimezone)
	}
	return r
}

func (this *Subject) GetEndDate() Time {
	r := this.endDate.Clone()
	if this.chart != nil && this.chart.defaultTimezone != nil {
		r.SetDefaultTimezone(this.chart.defaultTimezone)
	}
	return r
}

//-- struct Subject: method (setters)

func (this *Subject) setParent(c *Chart) {
	this.chart = c
}

func (this *Subject) SetStartDate(t Time) {
	t.SetUsage(TUK_Start)
	this.startDate = t
	this.correctStartEndDates()
}

func (this *Subject) SetEndDate(t Time) {
	t.SetUsage(TUK_End)
	this.endDate = t
	this.correctStartEndDates()
}

func (this *Subject) SetStartEndDatePair(st Time, et Time) {
	st.SetUsage(TUK_Start)
	et.SetUsage(TUK_End)
	this.startDate = st
	this.endDate = et
	this.correctStartEndDates()
}

//-- struct Subject: interface IExportable[file.Subject]

func (this *Subject) export() (ret file.Subject, warns warning.Warnings) {
	var moreWarns warning.Warnings
	warns = this.DiagnoseLocal()

	ret.Name, moreWarns = this.Name.export()
	warns.Concat(moreWarns)

	if !this.startDate.IsInfinitePast() && !this.startDate.IsFloating() {
		ft, moreWarns := this.startDate.export()
		warns.Concat(moreWarns)
		ret.StartDate = &ft
	}

	if !this.endDate.IsInfiniteFuture() && !this.endDate.IsFloating() {
		ft, moreWarns := this.endDate.export()
		warns.Concat(moreWarns)
		ret.EndDate = &ft
	}

	ret.Sex = this.Sex

	return
}

//-- struct Subject: method (creation) 

func createSubjectFromParsed(o file.Subject) (Subject, warning.Warnings) {
	subject := Subject{
		Name: Name{},
		Sex: "",

		startDate: CreateEmptyTime(TUK_Start),
		endDate: CreateEmptyTime(TUK_End),
	}

	subject.Name = createNameFromParsed(o.Name)
	subject.Sex = o.Sex

	subject.startDate = createTimeFromParsed(o.StartDate, TUK_Start)
	subject.endDate = createTimeFromParsed(o.EndDate, TUK_End)

	warns := subject.DiagnoseLocal()

	return subject, warns
}

//-- struct Subject: method (private)

func (this *Subject) correctStartEndDates() (ambiguous bool, inverted bool) {
	nts, nte, amb, inv := correctStartEndDatePair(this.startDate, this.endDate)

	// Reflect corrected results.
	if !this.startDate.Equal(nts) {
		this.startDate = nts
	}

	if !this.endDate.Equal(nte) {
		this.endDate = nte
	}

	ambiguous = amb
	inverted = inv

	return
}

//-- vvv Constants vvv

//-- type Version

type Version int 
const (
	VER_26_09_1 Version = iota
)
const VER_Unknown Version = -1

//-- type Version: interface IWarningObj

func (ver Version) Summary() string {
	switch ver {
	case VER_26_09_1:
		return "26.09.1"
	default:
		return "?"
	}
}

func (ver Version) IsUnknown() bool {
	return ver.Summary() == "?"
}

//-- type Version: method (creation)

func GetVersion(reqverstr string) Version {
	switch reqverstr {
	case "26.09.1":
		return VER_26_09_1
	default:
		return VER_Unknown
	}
}

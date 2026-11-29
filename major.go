package libchr

import (
	"errors"
	"maps"
	"math"
	"os"
	"slices"
	"strings"
	"time"
	"path/filepath"
)

type IMajor interface {
	Equal(IMajor) bool

	GetKind() MajorKind
	GetCommon() *MajorCommon
	GetEnclosingObject() IMajor

	GetTitle() string
	GetNote() *Note

	GetChart() *Chart
	setChart(c *Chart)
	GetBaseLTCPath() string

	getNumberID() mNumberID 
	setNumberID(nid mNumberID)

	getUnresRelQualID() string
	markUnresolved(unresRelQualID string, refcer IMajor)
	unmarkUnresolved()
	IsUnresolved() bool

	GetIntrinsicID() string 
	GetQualifiedID() string
	GetRelQualifiedID(baseChart *Chart) string

	GetParent() IMajor
	setParent(p IMajor)

	GetDefaultTimezone() *time.Location

	IsImported() bool	// Imported by an import object?
	IsEmbedded() bool	// Embedded in an event object? (incl. subchart objs)
	IsIncluded() bool	// Imported or embedded?
	IsLocallyImported() bool	// Imported within a subchart? 

	GetAttrKeys() []string
	GetAttrs(key string) []string
	HasAttrKey(key string) bool
	AddAttr(key string, value string)
	RemoveAttrKey(key string)
	RemoveAttr(key string, value string)
	ClearAttrs()

	convIDRelToAbs(relid string) string
	convIDAbsToRel(absid string) string

	resolveReferenceTo(c *Chart)
	unresolveReferenceTo(c *Chart)
}

type iMajorPtr[T any] interface {
	*T
	IMajor
}

type MajorCommon struct {
	enclosing IMajor			// Enclosing object of this common struct

	chart *Chart				// Associated chart
	parent IMajor				// Included by...
	numID mNumberID 				// Numeric part of ID

	unresRelQualID string		// **UNRESOLVED** local qualified ID
	unresRefcer IMajor 			// Referencer of **UNRESOLVED** obj (=this) 

	note Note
	attrs map[string][]string	// Attributes

	ExtraNote	// Pointed by 'ExtraNoteOf' 
	Attached 	// Pointed by 'AttachTo'
}

func (this *MajorCommon) Equal(that IMajor) bool {
	return this == that.GetCommon()
}

//-- struct MajorCommon: method

func (this *MajorCommon) GetKind() MajorKind {
	switch this.enclosing.(type) {
	case *Event:
		return MOK_Event
	case *Annex:
		return MOK_Annex
	case *Import:
		return MOK_Import
	default:
		return MOK_Unknown
	}
}

func (this *MajorCommon) GetCommon() *MajorCommon {
	return this
}

func (this *MajorCommon) GetEnclosingObject() IMajor {
	return this.enclosing
}

func (this *MajorCommon) GetTitle() string {
	if this.enclosing != nil {
		switch mobj := this.enclosing.(type) {
		case *Event:
			return mobj.GetTitle()
		case *Annex:
			return mobj.GetTitle()
		case *Import:
			return mobj.GetTitle()
		}
	}
	return "(unknown)"
}

func (this *MajorCommon) GetNote() *Note {
	return &this.note
}

// Relationship Taxonomy:
//  - Chart and main objects: "association"
//  - Main object and main object: "parental"
//  - Subchart and subchart event object: "embedding"

func (this *MajorCommon) GetChart() *Chart {
	return this.chart
}

func (this *MajorCommon) setChart(c *Chart) {
	this.chart = c
}

func (this *MajorCommon) GetBaseLTCPath() (ret string) {
	if this.chart != nil && this.chart.GetFilepath() != "" {
		ret = this.chart.GetFilepath()
	} else if cwd, err := os.Getwd(); err != nil {
		ret = filepath.Join(cwd, "dummy")
	}
	return
}

func (this *MajorCommon) getNumberID() mNumberID {
	return this.numID
}

func (this *MajorCommon) setNumberID(nid mNumberID) {
	this.numID = nid
}

func (this *MajorCommon) getUnresRelQualID() string {
	return this.unresRelQualID
}

func (this *MajorCommon) markUnresolved(unresRelQualID string, refcer IMajor) {
	this.unresRelQualID = unresRelQualID
	this.unresRefcer = refcer 
}

func (this *MajorCommon) unmarkUnresolved() {
	this.unresRelQualID = ""
}

func (this MajorCommon) IsUnresolved() bool {
	return this.unresRelQualID != ""
}

func (this *MajorCommon) GetIntrinsicID() string {
	if this.IsUnresolved() {
		unresRelQualID := this.unresRelQualID
		lastidx := strings.LastIndex(unresRelQualID, "/")

		if lastidx == -1 {
			return unresRelQualID
		} else if len(unresRelQualID) < lastidx + 1 {
			return "?"
		} else {
			return unresRelQualID[lastidx+1:]
		}
	} else {
		if this.numID == mNID_Invalid || this.numID == mNID_Unassigned {
			return "?"
		} else {
			return convIDInternalToString(this.GetKind(), this.numID)
		}
	}
}

func (this *MajorCommon) GetRelQualifiedID(baseChart *Chart) (ret string) {
	if this.IsUnresolved() {
		ret = this.GetQualifiedID()
		if this.unresRefcer != nil {
			if c := this.unresRefcer.GetChart(); c != nil {
				if eceobj := c.GetEmbeddingEvent(); eceobj != nil {
					ret = strings.TrimPrefix(eceobj.GetQualifiedID(), ret)
				}
			}
		}
		return
	} else {
		if this.parent != nil && (this.chart != baseChart || 
			this.parent.GetChart() == baseChart) {
			ret = this.parent.GetRelQualifiedID(baseChart) + "/"
		}
		ret += this.GetIntrinsicID()
		return
	}
}

func (this *MajorCommon) GetQualifiedID() (ret string) {
	if this.IsUnresolved() {
		unresRelQualID := this.unresRelQualID
		prefixid := ""
		if this.unresRefcer != nil {
			if c := this.unresRefcer.GetChart(); c != nil {
				if eceobj := c.GetEmbeddingEvent(); eceobj != nil {
					prefixid = eceobj.GetQualifiedID() + "/"
				}
			}
		}
		return prefixid + unresRelQualID
	} else {
		if this.parent != nil {
			ret = this.parent.GetQualifiedID() + "/"
		}
		ret += this.GetIntrinsicID()
		return
	}
}

func (this *MajorCommon) GetParent() IMajor {
	return this.parent
}

func (this *MajorCommon) setParent(p IMajor) {
	this.parent = p
}

func (this *MajorCommon) GetDefaultTimezone() *time.Location {
	if this.chart != nil && this.chart.GetDefaultTimezone() != nil {
		return this.chart.GetDefaultTimezone()
	} else if utctz, err := time.LoadLocation("UTC"); err == nil {
		return utctz
	} else {
		panic("Cannot load UTC")
	}
}

func (this *MajorCommon) IsImported() bool {
	if this.parent != nil {
		if this.parent.GetKind() == MOK_Import {
			return true
		} else {
			return this.parent.IsImported()
		}
	} else {
		return false
	}
}

func (this *MajorCommon) IsEmbedded() bool {
	if this.parent != nil {
		if this.parent.GetKind() == MOK_Event {
			return true
		} else {
			return this.parent.IsEmbedded()
		}
	} else {
		return false
	}
}

func (this *MajorCommon) IsIncluded() bool {
	return this.IsImported() || this.IsEmbedded()
}

func (this *MajorCommon) IsLocallyImported() bool {
	return this.parent != nil && this.parent.GetKind() == MOK_Import 
}

func (this *MajorCommon) GetAttrKeys() []string {
	return slices.Collect(maps.Keys(this.attrs))
}

func (this *MajorCommon) GetAttrs(key string) []string {
	if attrlist, ok := this.attrs[key]; ok {
		// `attrlist` CANNOT be an empty list. (at least [""])
		return attrlist
	} else {
		return []string{}
	}
}

func (this *MajorCommon) HasAttrKey(key string) bool {
	_, ok := this.attrs[key]
	return ok 
}
	
// `{Add,Remove}Attr` are passive methods; they don't update other
// objects that may be referenced by the added/removed attribute.

func (this *MajorCommon) AddAttr(key string, value string) {
	if _, ok := this.attrs[key]; !ok {
		this.attrs[key] = []string{}
	}
	this.attrs[key] = append(this.attrs[key], value)
}

func (this *MajorCommon) RemoveAttrKey(key string) {
	if _, ok := this.attrs[key]; ok {
		delete(this.attrs, key)
	}
}

func (this *MajorCommon) RemoveAttr(key string, value string) {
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

func (this *MajorCommon) ClearAttrs() {
	this.attrs = map[string][]string{}
}

func (this *MajorCommon) convIDRelToAbs(relid string) string {
	if this.parent != nil {
		return this.parent.GetQualifiedID() + "/" + relid
	} else {
		return relid
	}
}

func (this *MajorCommon) convIDAbsToRel(absid string) string {
	if this.parent != nil {
		return strings.TrimPrefix(absid, this.parent.GetQualifiedID() + "/")
	} else {
		return absid
	}
}

func (this *MajorCommon) resolveReferenceTo(c *Chart) {
	// No epSource. Nothing to do.
	return
}

func (this *MajorCommon) unresolveReferenceTo(c *Chart) {
	// No epSource. Nothing to do.
	return
}

// Unresolved = non-empty `unresRelQualID`
// `unresRelQualID` should be a "qualified" ID, meaning if an object was included,
// the `unresRelQualID` here should prepend the qualified ID of the chart-embedding event object.

func CreateEmptyMajorCommon() *MajorCommon {
	obj := &MajorCommon{
		chart: nil,
		parent: nil,
		numID: mNID_Unassigned,
		unresRelQualID: "",

		attrs: map[string][]string{},
	}
	obj.enclosing = obj
	return obj
}

//-- vvv Constants vvv

//-- type mNumberID

type mNumberID uint64
const mNID_Max = math.MaxUint64 - 2 
const mNID_Unassigned = math.MaxUint64 -1
const mNID_Invalid = math.MaxUint64

//-- type MajorKind

type MajorKind int
const (
	MOK_Unknown MajorKind = iota
	MOK_Event
	MOK_Annex
	MOK_Import
)

//-- type MajorKind: method (stringify)

func (mok MajorKind) Prefix() (string, error) {
	switch mok {
	case MOK_Event:
		return "e", nil
	case MOK_Annex:
		return "a", nil
	case MOK_Import:
		return "i", nil
	default:
		return "?", errors.New("Bogus main object kind")
	}
}

//-- type MajorKind: method (creation)

func GetMajorKind(prefix string) (MajorKind, error) {
	switch prefix {
	case "e":
		return MOK_Event, nil
	case "a":
		return MOK_Annex, nil
	case "i":
		return MOK_Import, nil
	default:
		return MOK_Unknown, errors.New("Bogus main object prefix")
	}
}

/*
//-- type IntervalKind 

// Let's say there is an "interval" (start ~ end) with respect to another
// "interval" (estart ~ eend).
//
//   |-------|==========|--------|
//   ^       ^          ^        ^
// start   estart      eend     end
//
// Inclusive: include equals at the boundary. (start <= estart && eend <= end)
// Extended: include stradding ones. (start <= eend || estart <= end)

type IntervalKind int
const (
	IK_Inclusive IntervalKind = iota
	IK_Extended
)
*/

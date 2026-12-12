package libchr

import (
	"slices"
	"path/filepath"

	"github.com/gwangmu/libchr/warning"
	"github.com/gwangmu/libchr/internal/file"
)

type Annex struct {
	MajorCommon

	title string
	createDate Time

	timeOffed bool
	preoffCreateDate Time

	links []string

	AttachTo	// Specifying 'AttachTo'
	ExtraNoteOf	// Specifying 'ExtraNoteOf'
}

func (this *Annex) Equal(that IMajor) bool {
	return this.GetCommon() == that.GetCommon()
}

//-- interface IMajor

func (this *Annex) resolveReferenceTo(c *Chart) {
	for _, cobj := range c.GetAllMajors(true) {
		this.AttachTo.Link(cobj, false)
		this.ExtraNoteOf.Link(cobj, false)
	}
}

func (this *Annex) unresolveReferenceTo(c *Chart) {
	for _, cobj := range c.GetAllMajors(true) {
		this.AttachTo.Unlink(cobj, false)
		this.ExtraNoteOf.Unlink(cobj, false)
	}
}

//-- interface IWarningObj

func (this *Annex) Summary() (ret string) {
	if this.title != "" {
		ret = "the annex '" + this.title + "'"
	} else {
		ret = "a untitled annex"
	}

	maybeOldID := ""
	if this.HasAttrKey("OldID") && len(this.GetAttrs("OldID")) > 0 {
		maybeOldID = this.GetAttrs("OldID")[0]
	}

	extraStr := warning.BuildSummaryString(
		wse{"ID", this.GetIntrinsicID()},
		wse{"OldID", maybeOldID},
		wse{"Created", this.createDate}, 
	)
	if (len(extraStr) > 0) {
		ret += " (" + extraStr + ")"
	}
	
	return
}

func (this Annex) IsUnknown() bool {
	return this.title == "" && this.GetIntrinsicID() == ""
}

//-- interface IDiagnosable

func (this *Annex) DiagnoseLocal() (warns warning.Warnings) {
	for akey, avals := range this.attrs {
		if akey == "AttachTo" || akey == "ExtraNoteOf" {
			newAvals := []string{}
			for _, aval := range avals {
				if aval == "" {
					warns.Add("a 'ContinuedFrom' attribute in @0@ is empty. removed.", this)
				} else {
					newAvals = append(newAvals, aval)
				}
			}
			this.attrs[akey] = newAvals
		}
	}

	return
}

func (this *Annex) DiagnoseNonLocal() (warns warning.Warnings) {
	if this.GetChart() == nil {
		warns.Add("@0@ is not associated to any chart.", this)
		return
	}

	// Check invalid ID.
	if this.numID == mNID_Invalid {
		newNumID := this.chart.getNextNumberID(MOK_Annex)
		this.numID = newNumID
		warns.Add("@0@ had an invalid ID. auto-corrected to 'a%d'.", this, newNumID)
	}

	// Check duplicate ID.
	for _, aobj := range this.chart.GetAnnexs() {
		// Only check against the object on the same import level.
		if aobj != this && aobj.parent == this.parent && aobj.numID == this.numID {
			this.AddAttr("OldID", this.GetIntrinsicID())
			newNumID := this.chart.getNextNumberID(MOK_Annex)
			this.numID = newNumID
			warns.Add("@0@ had a duplicated ID. auto-corrected to 'a%d'.", this, newNumID)
			break
		}
	}

	for _, objIn := range this.AttachTo.Get() {
		oid := objIn.GetRelQualifiedID(this.GetChart())

		if objIn.IsUnresolved() {
			warns.Add("@0@ has a dangling 'AttachTo' to '%s'.", this, oid)
		} 

		if !objIn.IsUnresolved() && !objIn.GetCommon().Attached.Has(this) {
			warns.Add("!!!INTERNAL WARN!!! @0@ has 'AttachTo' to '%s', but it doesn't reference back. corrected.", this, oid)
			objIn.GetCommon().Attached.add(this)
		}
	}

	for _, objIn := range this.ExtraNoteOf.Get() {
		oid := objIn.GetRelQualifiedID(this.GetChart())

		if objIn.IsUnresolved() {
			warns.Add("@0@ has a dangling 'ExtraNoteOf' to '%s'.", this, oid)
		} 

		if !objIn.IsUnresolved() && !objIn.GetCommon().ExtraNote.Has(this) {
			warns.Add("!!!INTERNAL WARN!!! @0@ has 'ExtraNoteOf' to '%s', but it doesn't reference back. corrected.", this, oid)
			objIn.GetCommon().ExtraNote.add(this)
		}
	}

	return
}

//-- interface IExportable[file.Annex]

func (this *Annex) export() (ret file.Annex, warns warning.Warnings) {
	ret.ID = this.GetIntrinsicID()
	ret.Title = this.title

	if !this.createDate.IsFloating() {
		t, moreWarns := this.createDate.export()
		warns.Concat(moreWarns)
		ret.CreateDate = &t
	}

	if len(this.links) > 0 {
		ret.Links = []string{}
		for _, l := range this.links {
			ll := filepath.ToSlash(l)
			ret.Links = append(ret.Links, ll)
		}
	}

	// Convert links.
	if len(this.AttachTo.Get()) > 0 {
		if _, ok := this.attrs["AttachTo"]; !ok {
			this.attrs["AttachTo"] = []string{}
		}
		for _, obj := range this.AttachTo.Get() {
			relid := obj.GetRelQualifiedID(this.chart)
			if !slices.Contains(this.attrs["AttachTo"], relid) {
				this.attrs["AttachTo"] = append(this.attrs["AttachTo"], relid)
			}
		}
	}

	if len(this.ExtraNoteOf.Get()) > 0 {
		if _, ok := this.attrs["ExtraNoteOf"]; !ok {
			this.attrs["ExtraNoteOf"] = []string{}
		}
		for _, obj := range this.ExtraNoteOf.Get() {
			relid := obj.GetRelQualifiedID(this.chart)
			if !slices.Contains(this.attrs["ExtraNoteOf"], relid) {
				this.attrs["ExtraNoteOf"] = append(this.attrs["ExtraNoteOf"], relid)
			}
		}
	}

	ret.Note = file.Note(this.note.String())
	ret.Attrs = convAttrsChartToFile(this.attrs)

	return
}

//-- method (getters)

func (this *Annex) GetTitle() string {
	return this.title
}

func (this *Annex) GetCreateDate() Time {
	r := this.createDate.Clone()
	r.SetDefaultTimezone(this.GetDefaultTimezone())
	return r
}

func (this *Annex) GetLinks() []string {
	return slices.Clone(this.links)
}

func (this *Annex) HasLink() bool {
	return len(this.links) > 0
}

//-- method (setters)

func (this *Annex) SetTitle(t string) {
	this.title = t
}

func (this *Annex) SetCreateDate(t Time) {
	oldCreateDate := this.createDate
	t.SetUsage(TUK_General)
	this.createDate = t
	if !oldCreateDate.Equal(t) && this.chart != nil {
		this.chart.changeAnnexCreateDate(this)
	}
}

func (this *Annex) AddLink(path string) {
	this.links = append(this.links, path)
}

func (this *Annex) InsertLink(path string, idx int) {
	idx = max(0, min(len(this.links), idx))
	this.links = slices.Insert(this.links, idx, path)
}

func (this *Annex) RemoveLink(idx int) {
	if idx < 0 || idx >= len(this.links) {
		return
	}
	this.links = append(this.links[:idx], this.links[idx+1:]...)
}

// `(un)resolve*` kind of methods: only for the objects that can be "unresolved."
// For the lists having `(un)resolve*`, its `remove*` function accepts a
// qualified ID instead of an object pointer because the underlying object
// in the list could not have been resolved yet. For the other lists, `remove*`
// functions accept object pointers.

//-- method (creation)

func createAnnexFromParsed(o file.Annex) (*Annex, warning.Warnings) {
	annex := CreateEmptyAnnex()
	warns := warning.Warnings{}

	kind, numID := convIDStringToInternal(o.ID)
	annex.numID = numID
	annex.attrs = convAttrsFileToChart(o.Attrs)

	if kind != MOK_Annex || numID == mNID_Invalid {
		annex.numID = mNID_Invalid
		annex.AddAttr("OldID", o.ID)
	}

	note, moreWarns := CreateNoteFromString(o.Note)
	warns.Concat(moreWarns)
	annex.note = note

	annex.title = o.Title

	if o.CreateDate != nil {
		annex.createDate = createTimeFromParsed(o.CreateDate, TUK_General)
	}

	if o.Links != nil {
		for _, fl := range o.Links {
			l := filepath.FromSlash(fl)
			annex.links = append(annex.links, l)
		}
	}
	
	// Diagnose and partially auto-correct.
	moreWarns = annex.DiagnoseLocal()
	warns.Concat(moreWarns)
	
	// Create unresolved references.
	for akey, avals := range annex.attrs {
		if akey == "AttachTo" {
			for _, aval := range avals {
				annex.AttachTo.Reserve(aval)
			}
		} else if akey == "ExtraNoteOf" {
			for _, aval := range avals {
				annex.ExtraNoteOf.Reserve(aval)
			}
		}
	}

	delete(annex.attrs, "AttachTo")
	delete(annex.attrs, "ExtraNoteOf")

	return annex, warns
}

func CreateEmptyAnnex() *Annex {
	aobj := &Annex{
		MajorCommon: *CreateEmptyMajorCommon(),

		title: "",
		createDate: CreateEmptyTime(TUK_General),

		links: []string{},
	}
	aobj.enclosing = aobj
	aobj.AttachTo.initialize(aobj)
	aobj.ExtraNoteOf.initialize(aobj)
	return aobj
}

//-- method (util)

func (this *Annex) shiftCreateDateRaw(t Time) {
	oldCreateDate := this.GetCreateDate()

	if this.timeOffed {
		this.unshiftCreateDateRaw()
	} else {
		this.preoffCreateDate = this.createDate
		this.timeOffed = true
	}

	this.createDate = this.createDate.Add(t)
	if !oldCreateDate.Equal(t) && this.chart != nil {
		this.chart.changeAnnexCreateDate(this)
	}
}

func (this *Annex) unshiftCreateDateRaw() {
	if this.timeOffed {
		this.createDate = this.preoffCreateDate
		this.timeOffed = false
	}
}

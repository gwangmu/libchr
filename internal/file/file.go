package file

import (
	"bytes"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/gwangmu/libchr/warning"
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

// A small note: internal file struct's file paths should all contain forward 
// slashes for file seps. The main LTC struct's file paths should contain OS-
// specific paths.

type wse = warning.SummaryElement

type IFileObjectTypes interface {
	File | Subject | Event | Annex | Import | Name | Time | Metadata
}

type IFileObject interface {
	Diagnose() warning.Warnings
	getTOMLString() string
}

type IIDFileObject interface {
	IFileObject
	GetID() string
}

type IFileObjectPtr[T any] interface {
	*T
	IFileObject
}

type IExportable[T IFileObjectTypes] interface {
	export() (T, warning.Warnings)
}

//-- struct File

type File struct {
	Filepath string		// LTC archive (zip)
	OldPasswd string	// Old LTC password TODO: in-memory protection
	NewPasswd string	// New LTC password TODO: in-memory protection
	Metadata Metadata

	Cache Cache 		// Cache directory (pre-archiving)
	Header Header
	Subject Subject
	Event []Event
	Annex []Annex
	Import []Import	
}

func (this File) Equal(that File) bool {
	if !(this.Filepath == that.Filepath &&
		this.Header.Equal(that.Header) &&
		this.Subject.Equal(that.Subject)) {
		return false
	}

	if len(this.Event) != len(that.Event) ||
		len(this.Annex) != len(that.Annex) ||
		len(this.Import) != len(that.Import) {
		return false
	}

	for _, fobj := range this.Event {
		if !slices.ContainsFunc(that.Event, func (o Event) bool { return o.Equal(fobj) }) {
			return false
		}
	}

	for _, fobj := range this.Annex {
		if !slices.ContainsFunc(that.Annex, func (o Annex) bool { return o.Equal(fobj) }) {
			return false
		}
	}

	for _, fobj := range this.Import {
		if !slices.ContainsFunc(that.Import, func (o Import) bool { return o.Equal(fobj) }) {
			return false
		}
	}

	return true
}

//-- struct File: interface IWarningObj

func (this File) Summary() (ret string) {
	ret = "the LTC file"
	if this.Filepath != "" {
		ret += " at '" + this.Filepath + "'"
	} else if !this.Subject.IsUnknown() {
		ret += " for " + this.Subject.Summary()
	}
	return
}

func (this File) IsUnknown() bool {
	return this.Filepath == "" && this.Subject.IsUnknown()
}

//-- struct File: interface IFileObject

func (this File) Diagnose() warning.Warnings {
	warns := warning.Warnings{}

	if this.Subject.IsUnknown() {
		warns.Add("@0@ has an unknown subject.", this)
	}
	warns.Concat(this.Subject.Diagnose())

	for _, event := range this.Event {
		warns.Concat(event.Diagnose())
	}

	for _, annex := range this.Annex {
		warns.Concat(annex.Diagnose())
	}

	for _, fimport := range this.Import {
		warns.Concat(fimport.Diagnose())
	}

	// NOTE: check duplicate ID --> chart side

	return warns
}

func (this File) getTOMLString() string {
	// I shouldn't use it, but will just leave it here for future ref.
	// This was written when an entire LTC chart format was planned to be TOML.

	r := []string{}

	r = append(r, strings.Split(this.Header.getTOMLString(), "\n")...)

	r = append(r, "", "[Subject]")
	r = append(r, strings.Split(this.Subject.getTOMLString(), "\n")...)

	for _, obj := range this.Event {
		r = append(r, "", "[[Event]]")
		r = append(r, strings.Split(obj.getTOMLString(), "\n")...)
	}

	for _, obj := range this.Annex {
		r = append(r, "", "[[Annex]]")
		r = append(r, strings.Split(obj.getTOMLString(), "\n")...)
	}

	for _, obj := range this.Import {
		r = append(r, "", "[[Import]]")
		r = append(r, strings.Split(obj.getTOMLString(), "\n")...)
	}

	return strings.Join(r, "\n")
}

//-- struct Header

type Header struct {
	Version string			`toml:"FormatVersion"`
	CalendarSystem string	`toml:"CalendarSystem,omitempty"`
	NoteFormat string		`toml:"NoteFormat,omitempty"`
	Attrs AttrList 			`toml:"Attrs,omitempty"`
}

func (this Header) Equal(that Header) bool {
	return this.Version == that.Version &&
		this.CalendarSystem == that.CalendarSystem &&
		this.NoteFormat == that.NoteFormat
}

//-- struct Header: interface IWarningObj

func (this Header) Summary() string {
	return this.Version
}

func (this Header) IsUnknown() bool {
	return this.Version == ""
}

//-- struct Header: interface IFileObject

func (this Header) Diagnose() warning.Warnings {
	return warning.Warnings{}
}

func (this Header) getTOMLString() string {
	r := []string{}

	addTOMLLine(&r, "FormatVersion", this.Version, false)
	addTOMLLine(&r, "CalendarSystem", this.CalendarSystem, true)
	addTOMLLine(&r, "NoteFormat", this.NoteFormat, true)
	addTOMLLine(&r, "Attrs", this.Attrs, true)

	return strings.Join(r, "\n")
}

//-- struct Subject

type Subject struct {
	Name Name			`toml:"Name"`
	StartDate *Time		`toml:"StartDate"`
	EndDate *Time		`toml:"EndDate,omitempty"`
	Sex string			`toml:"Sex,omitempty"`
}

func (this Subject) Equal(that Subject) bool {
	return this.Name.Equal(that.Name) &&
		((this.StartDate == nil && that.StartDate == nil) ||
		 (this.StartDate != nil && that.StartDate != nil && this.StartDate.Equal(*that.StartDate))) &&
		((this.EndDate == nil && that.EndDate == nil) ||
		 (this.EndDate != nil && that.EndDate != nil && this.EndDate.Equal(*that.EndDate))) &&
		this.Sex == that.Sex
}

//-- struct Subject: interface IWarningObj

func (this Subject) Summary() (ret string) {
	ret = this.Name.Summary()

	extraStr := warning.BuildSummaryString(
		wse{"", this.Sex}, 
		wse{"Started", this.StartDate},
		wse{"Ended", this.EndDate},
	)
	if (len(extraStr) > 0) {
		ret += " (" + extraStr + ")"
	}
	return
}

func (this Subject) IsUnknown() bool {
	return this.Name.IsUnknown() && this.Sex == "" && 
		this.StartDate != nil && this.StartDate.IsUnknown() && 
		this.EndDate != nil && this.EndDate.IsUnknown()
}

//-- struct Subject: interface IFileObject

func (this Subject) Diagnose() warning.Warnings {
	return warning.Warnings{}
}

func (this Subject) getTOMLString() string {
	r := []string{}

	addTOMLLine(&r, "Name", this.Name, false)
	addTOMLLine(&r, "StartDate", this.StartDate, false)
	addTOMLLine(&r, "EndDate", this.EndDate, true)
	addTOMLLine(&r, "Sex", this.Sex, true)

	return strings.Join(r, "\n")
}

//-- struct Event

type Event struct {
	ID string			`toml:"ID"`
	Title *string		`toml:"Title,omitempty"`
	Category string		`toml:"Category,omitempty"`
	EmbedChart *string 	`toml:"EmbedChart,omitempty"`
	EmbedEvent *string 	`toml:"EmbedEvent,omitempty"`
	StartDate *Time		`toml:"StartDate,omitempty"`
	EndDate *Time		`toml:"EndDate,omitempty"`
	Note Note 			`toml:"Note,omitempty"`
	Attrs AttrList 		`toml:"Attrs,omitempty"`
}

func (this Event) Equal(that Event) bool {
	if !(this.ID == that.ID &&
		((this.Title == nil && that.Title == nil) ||
		 (*this.Title == *that.Title)) &&
		this.Category == that.Category &&
		((this.EmbedChart == nil && that.EmbedChart == nil) ||
		 (*this.EmbedChart == *that.EmbedChart)) &&
		((this.EmbedEvent == nil && that.EmbedEvent == nil) ||
		 (*this.EmbedEvent == *that.EmbedEvent)) &&
		((this.StartDate == nil && that.StartDate == nil) ||
		 (this.StartDate != nil && that.StartDate != nil && this.StartDate.Equal(*that.StartDate))) &&
		((this.EndDate == nil && that.EndDate == nil) ||
		 (this.EndDate != nil && that.EndDate != nil && this.EndDate.Equal(*that.EndDate))) &&
		this.Note == that.Note) {
		return false
	}

	if len(this.Attrs) != len(that.Attrs) {
		return false
	}

	for _, attr := range this.Attrs {
		attr = strings.TrimSpace(attr)
		attr = strings.TrimSuffix(attr, ":")
		if !slices.ContainsFunc(that.Attrs, func (a2 string) bool { 
				a2 = strings.TrimSpace(a2)
				a2 = strings.TrimSuffix(a2, ":")
				return attr == a2
			}) {
			return false
		}
	}

	return true
}

//-- struct Event: interface IWarningObj

func (this Event) Summary() (ret string) {
	if this.Title != nil {
		ret = "the event '" + *this.Title + "'"
	} else {
		ret = "an untitled event"
	}

	extraStr := ""
	if this.Title == nil {
		extraStr = warning.BuildSummaryString(
			wse{"ID", this.ID},
			wse{"Category", this.Category}, 
			wse{"Embedded-chart", this.EmbedChart},
			wse{"Started", this.StartDate}, 
			wse{"Ended", this.EndDate},
		)
	} else {
		extraStr = warning.BuildSummaryString(
			wse{"ID", this.ID},
			wse{"Category", this.Category},
			wse{"Embedded-chart", this.EmbedChart},
		)
	}
	if (len(extraStr) > 0) {
		ret += " (" + extraStr + ")"
	}

	return
}

func (this Event) IsUnknown() bool {
	return this.ID == "" && this.Title == nil && 
		this.Category == "" && this.EmbedChart == nil &&
		(this.StartDate == nil || this.StartDate.IsUnknown()) &&
		(this.EndDate == nil || this.EndDate.IsUnknown())
}

//-- struct Event: interface IIDFileObject

func (this Event) GetID() string {
	return this.ID
}

//-- struct Event: interface IFileObject

func (this Event) Diagnose() warning.Warnings {
	warns := warning.Warnings{}

	re := regexp.MustCompile(`^e[0-9]+$`)
	if !re.MatchString(this.ID) {
		warns.Add("@0@ has a non-standard event ID (not 'e<number>'). this will be auto-fixed.", this)
	}

	if this.EmbedChart == nil && this.EmbedEvent == nil {
		if this.Title == nil {
			warns.Add("@0@ has no title, but it's not an embedding event.", this)
		}
	}

	// NOTE: the after-ness of EndDate will be done on the chart side.

	return warns
}

func (this Event) getTOMLString() string {
	r := []string{}

	addTOMLLine(&r, "ID", this.ID, false)
	addTOMLLine(&r, "Title", this.Title, true)
	addTOMLLine(&r, "Category", this.Category, true)
	addTOMLLine(&r, "EmbedChart", this.EmbedChart, true)
	addTOMLLine(&r, "EmbedEvent", this.EmbedEvent, true)
	addTOMLLine(&r, "StartDate", this.StartDate, true)
	addTOMLLine(&r, "EndDate", this.EndDate, true)
	addTOMLLine(&r, "Attrs", this.Attrs, true)
	addTOMLLine(&r, "Note", this.Note, true)

	return strings.Join(r, "\n")
}

//-- struct Annex

type Annex struct {
	ID string 			`toml:"ID"`
	Title string 		`toml:"Title,omitempty"`
	CreateDate *Time	`toml:"CreateDate,omitempty"`
	Links []string 		`toml:"Links,omitempty"`
	Note Note 			`toml:"Note,omitempty"`
	Attrs AttrList 		`toml:"Attrs,omitempty"`
}

func (this Annex) Equal(that Annex) bool {
	if !(this.ID == that.ID &&
		this.Title == that.Title &&
		((this.CreateDate == nil && that.CreateDate == nil) ||
		 (this.CreateDate != nil && that.CreateDate != nil && this.CreateDate.Equal(*that.CreateDate))) &&
		((this.Links == nil && that.Links == nil) ||
		 (this.Links != nil && that.Links != nil && slices.Equal(this.Links, that.Links))) &&
		this.Note == that.Note) {
		return false
	}

	if len(this.Attrs) != len(that.Attrs) {
		return false
	}

	for _, attr := range this.Attrs {
		attr = strings.TrimSpace(attr)
		attr = strings.TrimSuffix(attr, ":")
		if !slices.ContainsFunc(that.Attrs, func (a2 string) bool { 
				a2 = strings.TrimSpace(a2)
				a2 = strings.TrimSuffix(a2, ":")
				return attr == a2
			}) {
			return false
		}
	}

	return true
}

//-- struct Annex: interface IWarningObj

func (this Annex) Summary() (ret string) {
	if this.Title != "" {
		ret = "the annex '" + this.Title + "'"
	} else {
		ret = "an untitled annex"
	}

	extraStr := warning.BuildSummaryString(
		wse{"ID", this.ID},
		wse{"Created", this.CreateDate}, 
	)
	if (len(extraStr) > 0) {
		ret += " (" + extraStr + ")"
	} else {
		ret = "an unknown annex"
	}

	return
}

func (this Annex) IsUnknown() bool {
	return this.ID == ""
}

//-- struct Annex: interface IIDFileObject

func (this Annex) GetID() string {
	return this.ID
}

//-- struct Annex: interface IFileObject

func (this Annex) Diagnose() warning.Warnings {
	warns := warning.Warnings{}

	re := regexp.MustCompile(`^a[0-9]+$`)
	if !re.MatchString(this.ID) {
		warns.Add("@0@ has a non-standard annex ID (not 'a<number>').", this)
	}

	// NOTE: default format and encoding --> chart side.

	return warns
}

func (this Annex) getTOMLString() string {
	r := []string{}

	addTOMLLine(&r, "ID", this.ID, false)
	addTOMLLine(&r, "Title", this.Title, true)
	addTOMLLine(&r, "CreateDate", this.CreateDate, true)
	addTOMLLine(&r, "Links", this.Links, true)
	addTOMLLine(&r, "Attrs", this.Attrs, true)
	addTOMLLine(&r, "Note", this.Note, true)

	return strings.Join(r, "\n")
}

//-- struct Import

type Import struct {
	ID string					`toml:"ID"`
	Link string 				`toml:"Link"`
	Title *string				`toml:"Title,omitempty"`
	MaskStartDate *Time			`toml:"MaskStartDate,omitempty"`
	MaskEndDate *Time			`toml:"MaskEndDate,omitempty"`
	MaskCategories *[]string	`toml:"MaskCategories,omitempty"`
	Offset *Time				`toml:"Offset,omitempty"`
	Note Note 					`toml:"Note,omitempty"`
	Attrs AttrList 				`toml:"Attrs,omitempty"`
}

func (this Import) Equal(that Import) bool {
	if !(this.ID == that.ID &&
		this.Link == that.Link &&
		((this.Title == nil && that.Title == nil) ||
		 (*this.Title == *that.Title)) &&
		((this.MaskStartDate == nil && that.MaskStartDate == nil) ||
		 (this.MaskStartDate != nil && that.MaskStartDate != nil && this.MaskStartDate.Equal(*that.MaskStartDate))) &&
		((this.MaskEndDate == nil && that.MaskEndDate == nil) ||
		 (this.MaskEndDate != nil && that.MaskEndDate != nil && this.MaskEndDate.Equal(*that.MaskEndDate))) &&
		((this.Offset == nil && that.Offset == nil) ||
		 (this.Offset != nil && that.Offset != nil && this.Offset.Equal(*that.Offset))) &&
		this.Note == that.Note) {
		return false
	}

	if (this.MaskCategories == nil && that.MaskCategories != nil) ||
		(this.MaskCategories != nil && that.MaskCategories == nil) {
		return false
	}

	if this.MaskCategories != nil {
		if len(*this.MaskCategories) != len(*that.MaskCategories) {
			return false
		}

		for _, c := range *this.MaskCategories {
			if !slices.Contains(*that.MaskCategories, c) {
				return false
			}
		}
	}

	if len(this.Attrs) != len(that.Attrs) {
		return false
	}

	for _, attr := range this.Attrs {
		attr = strings.TrimSpace(attr)
		attr = strings.TrimSuffix(attr, ":")
		if !slices.ContainsFunc(that.Attrs, func (a2 string) bool { 
				a2 = strings.TrimSpace(a2)
				a2 = strings.TrimSuffix(a2, ":")
				return attr == a2
			}) {
			return false
		}
	}

	return true
}

//-- struct Import: interface IWarningObj

func (this Import) Summary() (ret string) {
	if this.Title != nil {
		ret = "the import '" + *this.Title + "'"
	} else {
		ret = "an untitled import"
	}

	extraStr := warning.BuildSummaryString(
		wse{"ID", this.ID},
		wse{"From", this.MaskStartDate},
		wse{"To", this.MaskEndDate},
		wse{"Offset", this.Offset},
	)
	if (len(extraStr) > 0) {
		ret += " (" + extraStr + ")"
	}

	return
}

func (this Import) IsUnknown() bool {
	return this.Link == "" && this.MaskStartDate == nil &&
			this.MaskEndDate == nil && this.Offset == nil
}

//-- struct Import: interface IIDFileObject

func (this Import) GetID() string {
	return this.ID
}

//-- struct Import: interface IFileObject

func (this Import) Diagnose() warning.Warnings {
	warns := warning.Warnings{}

	re := regexp.MustCompile(`^i[0-9]+$`)
	if !re.MatchString(this.ID) {
		warns.Add("@0@ has a non-standard import ID (not 'i<number>').", this)
	}

	return warns
}

func (this Import) getTOMLString() string {
	r := []string{}

	addTOMLLine(&r, "ID", this.ID, false)
	addTOMLLine(&r, "Link", this.Link, false)
	addTOMLLine(&r, "Title", this.Title, true)
	addTOMLLine(&r, "MaskStartDate", this.MaskStartDate, true)
	addTOMLLine(&r, "MaskEndDate", this.MaskEndDate, true)
	addTOMLLine(&r, "MaskCategories", this.MaskCategories, true)
	addTOMLLine(&r, "Offset", this.Offset, true)
	addTOMLLine(&r, "Attrs", this.Attrs, true)
	addTOMLLine(&r, "Note", this.Note, true)

	return strings.Join(r, "\n")
}

//-- struct Name

type Name struct {
	First string		`toml:"First"`
	Middle string		`toml:"Middle,omitempty"`
	Last string			`toml:"Last,omitempty"`
	Attrs AttrList 		`toml:"Attrs,omitempty"`
}

func (this Name) Equal(that Name) bool {
	if !(this.First == that.First &&
		this.Middle == that.Middle &&
		this.Last == that.Last) {
		return false
	}

	for _, attr := range this.Attrs {
		attr = strings.TrimSpace(attr)
		attr = strings.TrimSuffix(attr, ":")
		if !slices.ContainsFunc(that.Attrs, func (a2 string) bool { 
				a2 = strings.TrimSpace(a2)
				a2 = strings.TrimSuffix(a2, ":")
				return attr == a2
			}) {
			return false
		}
	}

	return true
}

//-- struct Name: interface IWarningObj

func (this Name) Summary() string {
	names := []string{}
	if this.First != "" {
		names = append(names, this.First)
	}
	if this.Middle != "" {
		names = append(names, this.Middle)
	}
	if this.Last != "" {
		names = append(names, this.Last)
	}

	if len(this.Attrs) != 0 {
		addname := strings.Join(this.Attrs, ", ")
		names = append(names, "(" + addname + ")")
	}

	if (len(names) > 0) {
		return strings.Join(names, " ")
	} else {
		return "an unknown name"
	}
}

func (this Name) IsUnknown() bool {
	return this.First == "" && this.Middle == "" && this.Last == "" &&
		len(this.Attrs) == 0
}
//-- struct Name: interface IFileObject

func (this Name) Diagnose() warning.Warnings {
	return warning.Warnings{}
}

func (this Name) getTOMLString() string {
	return getInlinedTOMLString(this)
}

//-- struct Time

type Time struct {
	Year *int			`toml:"Year,omitempty"`
	Month *int			`toml:"Month,omitempty"`
	Day *int  			`toml:"Day,omitempty"`
	Hour *int			`toml:"Hour,omitempty"`
	Minute *int			`toml:"Minute,omitempty"`
	Second *int			`toml:"Second,omitempty"`
	Timezone *string	`toml:"Timezone,omitempty"`
	Attrs AttrList 		`toml:"Attrs,omitempty"`
}

func (this Time) Equal(that Time) bool {
	if !(((this.Year == nil && that.Year == nil) ||
		 *this.Year == *that.Year) &&
		((this.Month == nil && that.Month == nil) ||
		 *this.Month == *that.Month) &&
		((this.Day == nil && that.Day == nil) ||
		 *this.Day == *that.Day) &&
		((this.Hour == nil && that.Hour == nil) ||
		 *this.Hour == *that.Hour) &&
		((this.Minute == nil && that.Minute == nil) ||
		 *this.Minute == *that.Minute) &&
		((this.Second == nil && that.Second == nil) ||
		 *this.Second == *that.Second) &&
		((this.Timezone == nil && that.Timezone == nil) ||
		 *this.Timezone == *that.Timezone)) {
		return false
	}

	for _, attr := range this.Attrs {
		attr = strings.TrimSpace(attr)
		attr = strings.TrimSuffix(attr, ":")
		if !slices.ContainsFunc(that.Attrs, func (a2 string) bool { 
				a2 = strings.TrimSpace(a2)
				a2 = strings.TrimSuffix(a2, ":")
				return attr == a2
			}) {
			return false
		}
	}

	return true
}

//-- struct Time: interface IWarningObj

func (this Time) Summary() (ret string) {
	if slices.Contains(this.Attrs, "InfiniteFuture") {
		return "an infinite future time"
	} else if slices.Contains(this.Attrs, "InfinitePast") {
		return "an infinite past time"
	} else if this.IsUnknown() {
		return "an unknown time"
	} else {
		ret = "the time"
	}

	stime := []string{}
	if this.Year != nil {
		stime = append(stime, fmt.Sprintf("%04d", *this.Year))
	} else {
		stime = append(stime, "????")
	}
	if this.Month != nil {
		stime = append(stime, fmt.Sprintf("%02d", *this.Month))
	} else {
		stime = append(stime, "??")
	}
	if this.Day != nil {
		stime = append(stime, fmt.Sprintf("%02d", *this.Day))
	} else {
		stime = append(stime, "??")
	}
	if this.Hour != nil {
		stime = append(stime, fmt.Sprintf("%02d", *this.Hour))
	} else {
		stime = append(stime, "??")
	} 
	if this.Minute != nil {
		stime = append(stime, fmt.Sprintf("%02d", *this.Minute))
	} else {
		stime = append(stime, "??")
	}
	if this.Second != nil {
		stime = append(stime, fmt.Sprintf("%02d", *this.Second))
	} else {
		stime = append(stime, "??")
	}

	sextra := []string{}
	if this.Timezone != nil {
		sextra = append(sextra, *this.Timezone)
	}
	if len(this.Attrs) != 0 {
		sextra = append(sextra, this.Attrs...)
	}

	ret += " " + strings.Join(stime[0:3], "-")
	if this.Hour != nil || this.Minute != nil || this.Second == nil {
		ret += " " + strings.Join(stime[3:6], ":")
	}
	if len(sextra) != 0 {
		ret += " (" + strings.Join(sextra, ", ") + ")"
	}

	return
}

func (this Time) IsUnknown() bool {
	return this.Year == nil && this.Month == nil && this.Day == nil &&
		this.Hour == nil && this.Minute == nil && this.Second == nil &&
		this.Timezone == nil
}

//-- struct Time: interface IFileObject

func (this Time) Diagnose() warning.Warnings {
	return warning.Warnings{}
}

func (this Time) getTOMLString() string {
	return getInlinedTOMLString(this)
}

//-- type AttrList

type AttrList []string

//-- type AttrList: interface IFileObject

func (this AttrList) Diagnose() warning.Warnings {
	return warning.Warnings{}
}

func (this AttrList) getTOMLString() string {
	out := new(bytes.Buffer)
	enc := toml.NewEncoder(out)
	err := enc.Encode(this)
	if err != nil {
		return "\"!!!INTERNAL ERROR!!! cannot encode TOML.\""
	}
	return out.String()
}

//-- type Note

type Note string

//-- type Note: interface IFileObject

func (this Note) Diagnose() warning.Warnings {
	return warning.Warnings{}
}

func (this Note) getTOMLString() string {
	if strings.Contains(string(this), "\n") {
		s := strings.TrimRight(string(this), "\n")
		sv := strings.Replace(s, `"`, `\"`, -1)
		return "\"\"\"\n" + sv + "\n\"\"\""
	} else {
		sv := strings.Replace(string(this), `"`, `\"`, -1)
		return "\"" + sv + "\""
	}
}

//-- func (util)

func getInlinedTOMLString(o any) string {
	wrap := struct{ Dummy [][]any }{ [][]any{ []any{ o } } }

	out := new(bytes.Buffer)
	enc := toml.NewEncoder(out)
	err := enc.Encode(wrap)
	if err != nil {
		return "\"!!!INTERNAL ERROR!!! cannot encode TOML.\""
	}

	sout := out.String()
	sout = strings.TrimSpace(sout)
	sout = strings.TrimPrefix(sout, "Dummy = [[")
	sout = strings.TrimSuffix(sout, "]]")
	return sout
}

func addTOMLLine(r *[]string, k string, v any, omitempty bool) {
	if tsv, ok := v.(IFileObject); ok {
		if omitempty && reflect.ValueOf(v).IsZero() {
			return
		}
		sv := ""
		if tsv != nil && !reflect.ValueOf(tsv).IsZero() {
			sv = tsv.getTOMLString()
		} else {
			switch v.(type) {
			case string:
				sv = "\"\""
			case *string:
				sv = "\"\""
			default:
				sv = "{}"
			}
		}
		*r = append(*r, fmt.Sprintf("%s = %s", k, sv))
	} else if sv, ok := v.(string); ok {
		if omitempty && sv == "" {
			return
		}
		sv = strings.Replace(sv, `"`, `\"`, -1)
		*r = append(*r, fmt.Sprintf("%s = \"%s\"", k, sv))
	} else if spv, ok := v.(*string); ok {
		if omitempty && (spv == nil || *spv == "") {
			return
		}
		sv := ""
		if spv != nil {
			sv = *spv
		}
		sv = strings.Replace(sv, `"`, `\"`, -1)
		*r = append(*r, fmt.Sprintf("%s = \"%s\"", k, sv))
	} else if slpv, ok := v.(*[]string); ok {
		if omitempty && slpv == nil {
			return
		}
		sv := ""
		if slpv != nil {
			// 'AttrList' is '[]string', and it knows how to spit out TOML. Let's use it.
			_sl := AttrList(*slpv)
			sv = _sl.getTOMLString()
		}
		*r = append(*r, fmt.Sprintf("%s = %s", k, sv))
	} else if slpv, ok := v.([]string); ok {
		if omitempty && slpv == nil {
			return
		}
		sv := ""
		if slpv != nil {
			_sl := AttrList(slpv)
			sv = _sl.getTOMLString()
		}
		*r = append(*r, fmt.Sprintf("%s = %s", k, sv))
	} else {
		panic("Unrecognized TOML type for addTOMLLine")
	}
	return
}

//-- struct Metadata

type Metadata map[string]string

func (this Metadata) Diagnose() warning.Warnings {
	return warning.Warnings{}
}

func (this Metadata) getTOMLString() string {
	out := new(bytes.Buffer)
	enc := toml.NewEncoder(out)
	if err := enc.Encode(this); err == nil {
		return out.String()
	} else {
		return ""
	}
}

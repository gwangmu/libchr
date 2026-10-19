package libltc

import (
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gwangmu/libltc/warning"
	"github.com/gwangmu/libltc/internal/file"
)

type wse = warning.SummaryElement

//-- struct Name

type Name struct {
	First string
	Middle string
	Last string
	Attrs map[string][]string
}

//-- struct Name: interface IStringifiable

func (this *Name) String() string {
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

	return strings.Join(names, " ")
}

//-- struct Name: interface WarningObj

func (this Name) Summary() string {
	strname := this.String()
	if len(this.Attrs) != 0 {
		addname := strings.Join(convAttrsChartToFile(this.Attrs), ", ")
		strname += " (" + addname + ")"
	}
	return strname
}

func (this Name) IsUnknown() bool {
	return this.First == "" && this.Middle == "" && this.Last == "" &&
		len(this.Attrs) == 0
}

//-- struct Name : method (creation)

func createNameFromParsed(o file.Name) Name {
	return Name{
		First: o.First,
		Middle: o.Middle,
		Last: o.Last,
		Attrs: convAttrsFileToChart(o.Attrs),
	}
}

//-- struct Time

type TimeUsageKind int
const (
	TUK_General TimeUsageKind = iota
	TUK_Start
	TUK_End
	TUK_Amount
)

type Time struct {
	Attrs map[string][]string

	year *int
	month *int
	day *int
	hour *int
	minute *int
	second *int

	// Having a non-UTC timezone will be considered the Gregorian calendar.
	timezone *time.Location

	// Time usages are never considered in unknown-ness or ambiguity.
	usage TimeUsageKind
}

//-- struct Time: interface IStringifiable

func (this Time) String() (ret string) {
	if this.IsUnknown() {
		if this.IsInfiniteFuture() {
			return "(inf)"
		} else if this.IsInfinitePast() {
			return "(-inf)"
		}
		return "(unknown)"
	}

	stime := []string{
		this.GetYearString(),
		this.GetMonthString(),
		this.GetDayString(),
		this.GetHourString(),
		this.GetMinuteString(),
		this.GetSecondString(),
	}

	if !this.IsAmount() {
		ret += strings.Join(stime[0:3], "-")
		if this.hour != nil || this.minute != nil || this.second != nil {
			ret += " " + strings.Join(stime[3:6], ":")
		}
	} else {
		stime = slices.DeleteFunc(stime, func (s string) bool { return len(s) > 0 && s[0:1] == "_" })
		ret += strings.Join(stime, " ")
	}

	return
}

//-- struct Time: interface WarningObj

// Dump inner details without simplification.
func (this Time) Summary() (ret string) {
	if this.IsUnknown() {
		if this.IsInfiniteFuture() {
			return "(inf)"
		} else if this.IsInfinitePast() {
			return "(-inf)"
		}
		return "(unknown)"
	}

	stime := []string{
		this.GetYearString(),
		this.GetMonthString(),
		this.GetDayString(),
		this.GetHourString(),
		this.GetMinuteString(),
		this.GetSecondString(),
	}

	if !this.IsAmount() {
		ret += strings.Join(stime[0:3], "-")
		ret += " " + strings.Join(stime[3:6], ":")

		switch this.usage {
		case TUK_Start:
			ret += ".___"
		case TUK_End:
			ret += ".***"
		default:
			ret += ".???"
		}
	} else {
		ret += strings.Join(stime, " ")
	}

	sextra := []string{}
	if this.timezone != nil {
		sextra = append(sextra, this.timezone.String())
	}
	if len(this.Attrs) != 0 {
		sextra = append(sextra, convAttrsChartToFile(this.Attrs)...)
	}

	if len(sextra) != 0 {
		ret += " (" + strings.Join(sextra, ", ") + ")"
	}

	return
}

func (this Time) IsUnknown() bool {
	return this.year == nil && this.month == nil && this.day == nil &&
		this.hour == nil && this.minute == nil && this.second == nil &&
		this.timezone == nil
}

//-- struct Time: methods (getters and setters)

func (this Time) GetGOTime() time.Time {
	yc := this.GetYear()

	mc := this.GetMonth() 
	switch mc {
	case TKValue_Max:
		// FIXME: currently using the Gragorian calendar max.
		mc = 12
	case TKValue_Unknown:
		fallthrough
	case TKValue_Min:
		mc = 1
	}

	dc := this.GetDay()
	switch dc {
	case TKValue_Max:
		// FIXME: currently using the Gragorian calendar max.
		dc = time.Date(0, time.Month(mc+1), 0, 0, 0, 0, 0, this.GetTimezone()).Day()
	case TKValue_Unknown:
		fallthrough
	case TKValue_Min:
		dc = 1
	}

	hc := this.GetHour()
	switch hc {
	case TKValue_Max:
		hc = 23
	case TKValue_Unknown:
		fallthrough
	case TKValue_Min:
		hc = 0
	}

	mmc := this.GetMinute()
	switch mmc {
	case TKValue_Max:
		mmc = 59
	case TKValue_Unknown:
		fallthrough
	case TKValue_Min:
		mmc = 0
	}

	sc := this.GetSecond()
	switch sc {
	case TKValue_Max:
		sc = 59
	case TKValue_Unknown:
		fallthrough
	case TKValue_Min:
		sc = 0
	}

	nc := 0
	switch this.usage {
	case TUK_End: 
		nc = 1
	case TUK_Start:
		nc = -1
	}

	return time.Date(yc, time.Month(mc), dc, hc, mmc, sc, nc, this.GetTimezone())
}

func (this Time) GetYear() int {
	if this.year == nil {
		if this.month == nil && this.day == nil && this.hour == nil && this.minute == nil && this.second == nil {
			switch this.usage {
			case TUK_End:
				return TKValue_Max
			case TUK_Start:
				return TKValue_Min 
			default:
				return TKValue_Unknown
			}
		} else {
			return TKValue_Unknown
		}
	} else {
		return *this.year
	}
}

func (this Time) GetYearString() string {
	v := this.GetYear() 

	if !this.IsAmount() {
		switch v {
		case TKValue_Max:
			return "****"
		case TKValue_Min:
			return "____"
		case TKValue_Unknown:
			return "????"
		default:
			return fmt.Sprintf("%04d", v)
		}
	} else {
		switch v {
		case TKValue_Unknown:
			return "_y"
		default:
			return fmt.Sprintf("%dy", v)
		}
	}
}

func (this Time) GetMonth() int {
	if this.month == nil {
		if this.day == nil && this.hour == nil && this.minute == nil && this.second == nil {
			switch this.usage {
			case TUK_End:
				return TKValue_Max
			case TUK_Start:
				return TKValue_Min 
			default:
				return TKValue_Unknown
			}
		} else {
			return TKValue_Unknown
		}
	} else {
		return *this.month
	}
}

func (this Time) GetMonthString() string {
	v := this.GetMonth() 

	if !this.IsAmount() {
		switch v {
		case TKValue_Max:
			return "**"
		case TKValue_Min:
			return "__"
		case TKValue_Unknown:
			return "??"
		default:
			return fmt.Sprintf("%02d", v)
		}
	} else {
		switch v {
		case TKValue_Unknown:
			return "_M"
		default:
			return fmt.Sprintf("%dM", v)
		}
	}
}

func (this Time) GetDay() int {
	if this.day == nil {
		if this.hour == nil && this.minute == nil && this.second == nil {
			switch this.usage {
			case TUK_End:
				return TKValue_Max
			case TUK_Start:
				return TKValue_Min 
			default:
				return TKValue_Unknown
			}
		} else {
			return TKValue_Unknown
		}
	} else {
		return *this.day
	}
}

func (this Time) GetDayString() string {
	v := this.GetDay() 

	if !this.IsAmount() {
		switch v {
		case TKValue_Max:
			return "**"
		case TKValue_Min:
			return "__"
		case TKValue_Unknown:
			return "??"
		default:
			return fmt.Sprintf("%02d", v)
		}
	} else {
		switch v {
		case TKValue_Unknown:
			return "_d"
		default:
			return fmt.Sprintf("%dd", v)
		}
	}
}

func (this Time) GetHour() int {
	if this.hour == nil {
		if this.minute == nil && this.second == nil {
			switch this.usage {
			case TUK_End:
				return TKValue_Max
			case TUK_Start:
				return TKValue_Min 
			default:
				return TKValue_Unknown
			}
		} else {
			return TKValue_Unknown
		}
	} else {
		return *this.hour
	}
}

func (this Time) GetHourString() string {
	v := this.GetHour()

	if !this.IsAmount() {
		switch v {
		case TKValue_Max:
			return "**"
		case TKValue_Min:
			return "__"
		case TKValue_Unknown:
			return "??"
		default:
			return fmt.Sprintf("%02d", v)
		}
	} else {
		switch v {
		case TKValue_Unknown:
			return "_h"
		default:
			return fmt.Sprintf("%dh", v)
		}
	}
}

func (this Time) GetMinute() int {
	if this.minute == nil {
		if this.second == nil {
			switch this.usage {
			case TUK_End:
				return TKValue_Max
			case TUK_Start:
				return TKValue_Min 
			default:
				return TKValue_Unknown
			}
		} else {
			return TKValue_Unknown
		}
	} else {
		return *this.minute
	}
}

func (this Time) GetMinuteString() string {
	v := this.GetMinute()
	
	if !this.IsAmount() {
		switch v {
		case TKValue_Max:
			return "**"
		case TKValue_Min:
			return "__"
		case TKValue_Unknown:
			return "??"
		default:
			return fmt.Sprintf("%02d", v)
		}
	} else {
		switch v {
		case TKValue_Unknown:
			return "_m"
		default:
			return fmt.Sprintf("%dm", v)
		}
	}
}

func (this Time) GetSecond() int {
	if this.second == nil {
		switch this.usage {
		case TUK_End:
			return TKValue_Max
		case TUK_Start:
			return TKValue_Min 
		default:
			return TKValue_Unknown
		}
	} else {
		return *this.second
	}
}

func (this Time) GetSecondString() string {
	v := this.GetSecond()

	if !this.IsAmount() {
		switch v {
		case TKValue_Max:
			return "**"
		case TKValue_Min:
			return "__"
		case TKValue_Unknown:
			return "??"
		default:
			return fmt.Sprintf("%02d", v)
		}
	} else {
		switch v {
		case TKValue_Unknown:
			return "_s"
		default:
			return fmt.Sprintf("%ds", v)
		}
	}
}

func (this Time) GetTimezone() *time.Location {
	if this.timezone == nil {
		utcloc, err := time.LoadLocation("UTC")
		if err == nil {
			return utcloc
		} else {
			panic("UTC not loaded")
		}
	} else {
		return this.timezone
	}
}

func (this Time) GetUsage() TimeUsageKind {
	return this.usage
}

func (this *Time) SetGOTime(date time.Time, tz bool) {
	nyear := date.Year()
	nmonth := int(date.Month())
	nday := date.Day()
	nhour := date.Hour()
	nminute := date.Minute()
	nsecond := date.Second()

	this.year = &nyear
	this.month = &nmonth
	this.day = &nday
	this.hour = &nhour
	this.minute = &nminute
	this.second = &nsecond

	if tz {
		this.timezone = date.Location()
	}
}

func (this *Time) SetYear(v int) {
	this.year = &v
}

func (this *Time) UnsetYear() {
	this.year = nil
}

func (this *Time) SetMonth(v int) {
	this.month = &v
}

func (this *Time) UnsetMonth() {
	this.month = nil
}

func (this *Time) SetDay(v int) {
	this.day = &v
}

func (this *Time) UnsetDay() {
	this.day = nil
}

func (this *Time) SetHour(v int) {
	this.hour = &v
}

func (this *Time) UnsetHour() {
	this.hour = nil
}

func (this *Time) SetMinute(v int) {
	this.minute = &v
}

func (this *Time) UnsetMinute() {
	this.minute = nil
}

func (this *Time) SetSecond(v int) {
	this.second = &v
}

func (this *Time) UnsetSecond() {
	this.second = nil
}

func (this *Time) SetTimezone(v *time.Location) {
	this.timezone = v
}

func (this *Time) SetUsage(v TimeUsageKind) {
	this.usage = v
}

//-- struct Time: method (util)

func (this Time) IsInfiniteFuture() bool {
	_, ok := this.Attrs["InfiniteFuture"]
	return ok && this.IsUnknown()
}

func (this Time) IsInfinitePast() bool {
	_, ok := this.Attrs["InfinitePast"]
	return ok && this.IsUnknown()
}

func (this Time) IsInfinite() bool {
	return this.IsInfiniteFuture() || this.IsInfinitePast()
}

func (this Time) IsFloating() bool {
	return this.IsUnknown() && !this.IsInfinite()
}

// Return value is undefined if either of the times is unknown (non-inf) or ambiguous.
// Infinite futures are after themselves. Same for infinite pasts.
func (this Time) IsAfter(that Time) bool {
 	if this.IsFloating() || that.IsFloating() { 
		return false
	} else if this.IsInfiniteFuture() || that.IsInfinitePast() {
		return true
	} else if this.IsInfinitePast() || that.IsInfiniteFuture() {
		return false 
	} else {
		thisv := this.getPseudoGregonianTimeValue() 
		thatv := that.getPseudoGregonianTimeValue()

		// If the timezone is different, assume Gregorian calendars.
		if this.GetTimezone() != that.GetTimezone() {
			correctPseudoGregorianTimeValue(thisv, this.GetTimezone())
			correctPseudoGregorianTimeValue(thatv, that.GetTimezone())

			_, tzoff1 := time.Now().In(this.GetTimezone()).Zone()
			_, tzoff2 := time.Now().In(that.GetTimezone()).Zone()
			tzoff := tzoff2 - tzoff1
			
			thatv[5] += tzoff

			correctPseudoGregorianTimeValue(thisv, this.GetTimezone())
			correctPseudoGregorianTimeValue(thatv, that.GetTimezone())
		}

		if thisv[0] > thatv[0] {
			return true 
		} else if thisv[0] == thatv[0] {
			if thisv[1] > thatv[1] {
				return true 
			} else if thisv[1] == thatv[1] {
				if thisv[2] > thatv[2] {
					return true 
				} else if thisv[2] == thatv[2] {
					if thisv[3] > thatv[3] {
						return true 
					} else if thisv[3] == thatv[3] { 
						if thisv[4] > thatv[4] {
							return true
						} else if thisv[4] == thatv[4] {
							if thisv[5] > thatv[5] {
								return true 
							} else {
								// Tie-breaking
								if this.usage == TUK_End {
									return true
								} else if this.usage == TUK_General && that.usage != TUK_End {
									return true
								} else if this.usage == TUK_Start && that.usage == TUK_Start {
									return true
								}
							}
						}
					}
				}
			}
		}

		return false
	}
}

func (this Time) getPseudoGregonianTimeValue() []int {
	tv := []int{
		this.GetYear(),
		this.GetMonth(),
		this.GetDay(),
		this.GetHour(),
		this.GetMinute(),
		this.GetSecond(),
	}

	switch tv[0] {
	case TKValue_Unknown:
		fallthrough
	case TKValue_Min:
		tv[0] = 0
	}

	switch tv[1] {
	case TKValue_Max:
		tv[1] = 12
	case TKValue_Unknown:
		tv[1] = 0
	case TKValue_Min:
		tv[1] = 1
	}

	switch tv[2] {
	case TKValue_Max:
		tv[2] = 31
	case TKValue_Unknown:
		tv[2] = 0
	case TKValue_Min:
		tv[2] = 1
	}

	switch tv[3] {
	case TKValue_Max:
		tv[3] = 23 
	case TKValue_Unknown:
		fallthrough
	case TKValue_Min:
		tv[3] = 0 
	}

	switch tv[4] {
	case TKValue_Max:
		tv[4] = 59
	case TKValue_Unknown:
		fallthrough
	case TKValue_Min:
		tv[4] = 0 
	}

	switch tv[5] {
	case TKValue_Max:
		tv[5] = 59
	case TKValue_Unknown:
		fallthrough
	case TKValue_Min:
		tv[5] = 0 
	}

	return tv
}

func correctPseudoGregorianTimeValue(tv []int, tz *time.Location) {
	gotime := time.Date(tv[0], time.Month(tv[1]), tv[2], tv[3], tv[4], tv[5], 0, tz)

	tv[0] = gotime.Year()
	tv[1] = int(gotime.Month())
	tv[2] = gotime.Day()
	tv[3] = gotime.Hour()
	tv[4] = gotime.Minute()
	tv[5] = gotime.Second()
}

func (this Time) IsSimultaneous(that Time) bool {
	if !this.IsInfinitePast() && !this.IsInfiniteFuture() &&
		!that.IsInfinitePast() && !that.IsInfiniteFuture() {
		return this.GetYear() == that.GetYear() && 
			this.GetMonth() == that.GetMonth() &&
			this.GetDay() == that.GetDay() && 
			this.GetHour() == that.GetHour() &&
			this.GetMinute() == that.GetMinute() && 
			this.GetSecond() == that.GetSecond() &&
			this.GetTimezone() == that.GetTimezone()
	} else if (this.IsInfinitePast() && that.IsInfinitePast()) ||
		(this.IsInfiniteFuture() && that.IsInfiniteFuture()) {
		return true
	} else {
		return false
	}
}

func (this Time) Equal(that Time) bool {
	hasSameAttrs := maps.EqualFunc(this.Attrs, that.Attrs, func(thisAvals []string, thatAvals []string) bool {
		return slices.Equal(thisAvals, thatAvals)
	})

	return hasSameAttrs && this.IsSimultaneous(that)
}

// NOTE: infinite times are both unknown and ambiguous.
func (this Time) IsAmbiguous() bool {
	return this.year == nil || this.month == nil
}

func (this Time) IsAmount() bool {
	return this.usage == TUK_Amount
}

func (this Time) Add(that Time) Time {
	if !this.IsAmount() && that.IsAmount() {
		return timeAddDateAmount(this, that)
	} else if this.IsAmount() && !that.IsAmount() {
		return timeAddDateAmount(that, this)
	} else if !this.IsAmount() && !that.IsAmount() {
		that.usage = TUK_Amount
		return timeAddDateAmount(this, that)
	} else if this.IsAmount() && that.IsAmount() {
		return timeAddAmountAmount(this, that)
	} else {
		// Shouldn't reach here. Go for the most generic way.
		return UnknownTime
	}
}

func (this Time) Sub(that Time) Time {
	if !this.IsAmount() && that.IsAmount() {
		return timeAddDateAmount(this, that.Negate())
	} else if this.IsAmount() && !that.IsAmount() {
		return timeAddDateAmount(that.Negate(), this)
	} else if !this.IsAmount() && !that.IsAmount() {
		return timeSubDateDate(this, that)
	} else if this.IsAmount() && that.IsAmount() {
		return timeAddAmountAmount(this, that.Negate())
	} else {
		// Shouldn't reach here. Go for the most generic way.
		return UnknownTime
	}
}

func (this Time) Negate() (ret Time) {
	ret = this.Clone()

	if ret.year != nil {
		*ret.year = -*ret.year
	}
	if ret.month != nil {
		*ret.month = -*ret.month
	}
	if ret.day != nil {
		*ret.day = -*ret.day
	}
	if ret.hour != nil {
		*ret.hour = -*ret.hour
	}
	if ret.minute != nil {
		*ret.minute = -*ret.minute
	}
	if ret.second != nil {
		*ret.second = -*ret.second
	}
		
	return ret 
}

/*
// Limitation 1: this method assumes Gregorian calendars.
// Supporting non-Gregorian calendars is future work.
// Limitation 2: the timezone of RHS is ignored. (i.e., UTC assumed)
// Limitation 3: Adding infinity or adding to infinity result in infinity.
// Adding infinite future to infinite past is undefined.
// Hyperreal-style infinity sum is maybe useful, but it's also future work.
// The usage of the end result will follow 'this'.
func (this Time) Add(that Time) Time {
	_, negate := that.Attrs["Negative"]

	orgUsage := this.GetUsage()
	that.SetUsage(TUK_General)
	that.SetTimezone(nil)

	infPastThat := false
	infFutureThat := false
	if !negate {
		infPastThat = that.IsInfinitePast()
		infFutureThat = that.IsInfiniteFuture()
	} else {
		infPastThat = that.IsInfiniteFuture()
		infFutureThat = that.IsInfinitePast()
	}

	ret := CreateEmptyTime(TUK_General)

	if this.IsFloating() || that.IsFloating() {
		ret = UnknownTime
		ret.SetUsage(this.GetUsage())
	} else if this.IsInfinitePast() || infPastThat {
		ret = InfinitePast
		ret.SetUsage(this.GetUsage())
	} else if this.IsInfiniteFuture() || infFutureThat {
		ret = InfiniteFuture
		ret.SetUsage(this.GetUsage())
	} else {
		ret.Attrs = this.Attrs
		ret.timezone = this.timezone

		thisv := this.getPseudoGregonianTimeValue()
		thatv := that.getPseudoGregonianTimeValue()

		if negate {
			for i, _ := range thatv {
				thatv[i] = -thatv[i]
			}
		}
		
		// Make go.time happy by adding one month if both are 0.
		// (Same for days)
		appeaseMonth := 0 
		if thisv[1] == 0 && thatv[1] == 0 {
			appeaseMonth = 1 
		}

		appeaseDay := 0 
		if thisv[2] == 0 && thatv[2] == 0 {
			appeaseDay = 1 
		}

		retd := time.Date(thisv[0], time.Month(thisv[1] + appeaseMonth), thisv[2] + appeaseDay, thisv[3], thisv[4], thisv[5], 0, this.GetTimezone())

		// Add time portion.
		timeref := time.Date(2026, time.Month(1), 1, 0, 0, 0, 0, this.GetTimezone())
		timed := time.Date(2026, time.Month(1), 1, thatv[3], thatv[4], thatv[5], 0, this.GetTimezone())
		dur := timed.Sub(timeref)
		retd = retd.Add(dur)

		// Add date portion.
		retd = retd.AddDate(thatv[0], thatv[1], thatv[2])

		// Migrate results.
		ret.SetYear(retd.Year())
		ret.SetMonth(int(retd.Month()))
		ret.SetDay(retd.Day())
		ret.SetHour(retd.Hour())
		ret.SetMinute(retd.Minute())
		ret.SetSecond(retd.Second())
		
		// Cancel go.time appeasing. 
		if appeaseMonth > 0 {
			ret.SetMonth(ret.GetMonth() - appeaseMonth)
		}
		if appeaseDay > 0 {
			ret.SetDay(ret.GetDay() - appeaseDay)
		}

		//// DEBUG
		//fmt.Println(retd)
		//fmt.Println(ret.Summary())
		//// DEBUG

		retv := ret.getPseudoGregonianTimeValue()

		// Unset unwanted fields. (two directions)
		if isSpecialTimeValue(this.GetSecond()) && isUnknownTimeValueOrZero(that.GetSecond()) && ret.GetSecond() == thisv[5] {
			ret.UnsetSecond()
			if isSpecialTimeValue(this.GetMinute()) && isUnknownTimeValueOrZero(that.GetMinute()) && ret.GetMinute() == thisv[4] {
				ret.UnsetMinute()
				if isSpecialTimeValue(this.GetHour()) && isUnknownTimeValueOrZero(that.GetHour()) && ret.GetHour() == thisv[3] {
					ret.UnsetHour()
					if isSpecialTimeValue(this.GetDay()) && isUnknownTimeValueOrZero(that.GetDay()) && ret.GetDay() == thisv[2] {
						ret.UnsetDay()
						if isSpecialTimeValue(this.GetMonth()) && isUnknownTimeValueOrZero(that.GetMonth()) && ret.GetMonth() == thisv[1] {
							ret.UnsetMonth()
							if isSpecialTimeValue(this.GetYear()) && isUnknownTimeValueOrZero(that.GetYear()) && ret.GetYear() == thisv[0] {
								ret.UnsetYear()
							}
						}
					}
				}
			}
		}

		if isSpecialTimeValue(this.GetYear()) && isUnknownTimeValueOrZero(that.GetYear()) && retv[0] == thisv[0] {
			ret.UnsetYear()
			if isSpecialTimeValue(this.GetMonth()) && isUnknownTimeValueOrZero(that.GetMonth()) && retv[1] == thisv[1] {
				ret.UnsetMonth()
				if isSpecialTimeValue(this.GetDay()) && isUnknownTimeValueOrZero(that.GetDay()) && retv[2] == thisv[2] {
					ret.UnsetDay()
					if isSpecialTimeValue(this.GetHour()) && isUnknownTimeValueOrZero(that.GetHour()) && ret.GetHour() == thisv[3] {
						ret.UnsetHour()
						if isSpecialTimeValue(this.GetMinute()) && isUnknownTimeValueOrZero(that.GetMinute()) && ret.GetMinute() == thisv[4] {
							ret.UnsetMinute()
							if isSpecialTimeValue(this.GetSecond()) && isUnknownTimeValueOrZero(that.GetSecond()) && ret.GetSecond() == thisv[5] {
								ret.UnsetSecond()
							}
						}
					}
				}
			}
		}

		ret.usage = orgUsage
	}	

	//fmt.Printf("%s + %s = %s\n", this.String(), that.String(), ret.String())
	return ret
}

func sumTimeValues(tv1 int, tv2 int, tc int, tmax int, negate bool) (ntc int, ntv int, tset bool) {
	if tc != 0 || tv1 != TKValue_Unknown || tv2 != TKValue_Unknown {
		ctv1 := tv1 
		switch ctv1 {
		case TKValue_Max:
			ctv1 = tmax-1
		case TKValue_Unknown:
			fallthrough
		case TKValue_Min:
			ctv1 = 0
		}

		ctv2 := tv2
		switch ctv2 {
		case TKValue_Max:
			ctv2 = tmax-1
		case TKValue_Unknown:
			fallthrough
		case TKValue_Min:
			ctv2 = 0
		}

		if negate {
			ctv2 = -ctv2
		}

		ctvsum := ctv1 + ctv2 + tc
		ntc, ntv = ctvsum / tmax, ctvsum % tmax 
		for ntv < 0 {
			ntc -= 1
			ntv += tmax
		}
		//fmt.Printf("%d --> %d, %d --> %d, %d : %d, %d\n", tv1, ctv1, tv2, ctv2, tc, ntc, ntv)
		if !(tv1 == TKValue_Max && ntv == tmax-1) && 
			!((tv1 == TKValue_Min || tv1 == TKValue_Unknown) && ntv == 0) {
			tset = true
		}
	}
	return
}

func (this Time) Sub(that Time) Time {
	return this.Add(that.Negate())
}
*/

//-- struct NoteSnippet: method

func (this *Time) ToTimeTag() string {
	if this.IsUnknown() {
		return "<!-- Edit: -->"
	} else {
		t := *this
		t.Attrs = map[string][]string{}
		return "<!-- Edit: " + t.String() + " -->"
	}	
}

//-- struct Time: method (creation)

func createTimeFromParsed(optr *file.Time, usage TimeUsageKind) (ret Time) {
	if optr == nil {
		return
	} 
	
	o := *optr

	if !slices.Contains(o.Attrs, "InfiniteFuture") &&
		!slices.Contains(o.Attrs, "InfinitePast") {
		if o.Year != nil {
			nyear := *o.Year
			ret.year = &nyear
		}

		if o.Month != nil {
			nmonth := *o.Month
			ret.month = &nmonth
		}
		
		if o.Day != nil {
			nday := *o.Day
			ret.day = &nday
		}
		
		if o.Hour != nil {
			nhour := *o.Hour
			ret.hour = &nhour
		}
		
		if o.Minute != nil {
			nminute := *o.Minute
			ret.minute = &nminute
		}
		
		if o.Second != nil {
			nsecond := *o.Second
			ret.second = &nsecond
		}

		if o.Timezone != nil {
			loc, tzerr := time.LoadLocation(*o.Timezone)

			if tzerr == nil {
				ret.timezone = loc
			} else {
				utcloc, tzerr := time.LoadLocation("UTC")
				if tzerr == nil {
					ret.timezone = utcloc
				} else {
					panic("UTC not loaded")
				}
			}
		}
	}

	ret.Attrs = convAttrsFileToChart(o.Attrs)
	ret.usage = usage

	if _, ok := ret.Attrs["Negative"]; ok {
		delete(ret.Attrs, "Negative")
		ret = ret.Negate()
	}

	return
}

func CreateEmptyTime(usage TimeUsageKind) (ret Time) {
	ret.usage = usage
	return
}

func CreateTimeFromTag(tagstr string) Time {
	ret := CreateEmptyTime(TUK_General)
	re := regexp.MustCompile(`^([0-9*_?]{4})(?:-([0-9*_?]{2}))?(?:-([0-9*_)?]{2}))?(?:\s+([0-9*_?]{2}):([0-9*_?]{2})(?::([0-9*_?]{2}))?)?(?:\s*\((.*)\))?`)
	matches := re.FindStringSubmatch(tagstr)

	if matches == nil {
		matches = make([]string, 8)
	}

	if len(matches) < 8 {
		panic("Time tag matching unexpectedly too short")
	}

	if nyear, yerr := strconv.Atoi(matches[1]); yerr == nil {
		ret.SetYear(nyear)
		if nmonth, merr := strconv.Atoi(matches[2]); merr == nil {
			ret.SetMonth(nmonth)
			if nday, derr := strconv.Atoi(matches[3]); derr == nil {
				ret.SetDay(nday)
				if nhour, herr := strconv.Atoi(matches[4]); herr == nil {
					ret.SetHour(nhour)
					if nminute, mmerr := strconv.Atoi(matches[5]); mmerr == nil {
						ret.SetMinute(nminute)
						if nsecond, serr := strconv.Atoi(matches[6]); serr == nil {
							ret.SetSecond(nsecond)
						} else {
							ret.SetSecond(0)
						}
					}
				}

				if matches[7] != "" {
					// Use the timezone if it's available.
					if loc, err := time.LoadLocation(matches[7]); err == nil {
						ret.timezone = loc
					}	
				}
			}
		}
	}

	return ret
}

func (this Time) Clone() (ret Time) {
	ret = this
	
	ret.Attrs = map[string][]string{}
	for ak, avs := range this.Attrs {
		ret.Attrs[ak] = slices.Clone(avs)
	}

	return
}

var InfinitePast Time = Time{ Attrs: map[string][]string{ "InfinitePast": []string{""} } }
var InfiniteFuture Time = Time{ Attrs: map[string][]string{ "InfiniteFuture": []string{""} } }
var UnknownTime Time = Time{} 

func TimeAt(vs ...int) Time {
	t := CreateEmptyTime(TUK_General)
	for i, v := range vs {
		switch i {
		case 0:
			t.SetYear(v)
		case 1:
			t.SetMonth(v)
		case 2:
			t.SetDay(v)
		case 3:
			t.SetHour(v)
		case 4:
			t.SetMinute(v)
		case 5:
			t.SetSecond(v)
		}
	}
	return t
}

func TimeAmount(vs ...int) Time {
	t := TimeAt(vs...)
	t.usage = TUK_Amount
	return t
}

func isSpecialTimeValue(v int) bool {
	return v == TKValue_Max || v == TKValue_Min || v == TKValue_Unknown
}

//-- struct NoteSnippet

type NoteSnippet struct {
	Time Time
	Text string
}

//-- struct NoteSnippet: interface IStringifiable

func (this *NoteSnippet) String() string {
	return this.Time.ToTimeTag() + "\n" + this.Text
}

//-- struct Note

type Note struct {
	Title string	// `Title` of normal notes: ignored
	Snippets []NoteSnippet
}

//-- struct Note: interface IStringifiable

func (this *Note) String() (ret string) {
	for i, snippet := range this.Snippets {
		if i == 0 && snippet.Time.IsUnknown() {
			ret += snippet.Text + "\n"
		} else {
			ret += snippet.String() + "\n"
		}
	}
	if len(ret) > 1 {
		ret = ret[:len(ret)-1]
	}

	if this.Title != "" {
		ret = "<!-- Title: " + this.Title + " -->\n" + ret
	}
	
	return
}

//-- struct Note: interface IWarningObj

func (this Note) Summary() (ret string) {
	if this.Title != "" {
		ret = "a note titled '" + this.Title + "'"
	} else {
		ret = "an untitled note"
	}

	if len(this.Snippets) > 1 && this.Snippets[0].Text != "" {
		ret += " ("

		fraglen := min(10, len(this.Snippets[0].Text))
		ret += "\"" + this.Snippets[0].Text[:fraglen] + "...\""
		
		if !this.Snippets[0].Time.IsUnknown() {
			ret += " @ " + this.Snippets[0].Time.String()
		}

		ret += ")"
	}

	return
}

func (this Note) IsUnknown() bool {
	if this.Title != "" {
		return false
	} else {
		if len(this.Snippets) == 0 {
			return true
		} else {
			for _, snippet := range this.Snippets {
				if len(snippet.Text) != 0 {
					return false
				}
			}
			return true
		}
	}
}

//-- struct Note: method (creation)

func CreateNoteFromString(notestr string) (Note, warning.Warnings) {
	note := Note{}
	snippet := NoteSnippet{}
	warns := warning.Warnings{}

	notelines := strings.Split(notestr, "\n")
	for i, line := range notelines {
		line = strings.TrimRight(line, "\r")
		if i == 0 {
			re := regexp.MustCompile(`^\s*<!--\s*Title:(.*)-->\s*$`)
			if matches := re.FindStringSubmatch(line); matches != nil {
				note.Title = strings.TrimSpace(matches[1])
				continue
			}
		}

		re := regexp.MustCompile(`^\s*<!--\s*Edit:(.*)-->\s*$`)
		if matches := re.FindStringSubmatch(line); matches != nil {
			// Append new snippet. As a special case, if it's before the first 
			// snippet, just update the time.
			if len(note.Snippets) != 0 || len(snippet.Text) != 0 {
				snippet.Text = strings.TrimRight(snippet.Text, "\r\n")
				note.Snippets = append(note.Snippets, snippet)
				snippet = NoteSnippet{}
			}

			snippet.Time = CreateTimeFromTag(strings.TrimSpace(matches[1]))

			if i != 0 && snippet.Time.IsUnknown() {
				warns.Add("Unknown time tag in @0@.", &note)
			}
			continue
		}

		snippet.Text += line + "\n"
	}
	snippet.Text = strings.TrimRight(snippet.Text, "\r\n")
	note.Snippets = append(note.Snippets, snippet)

	return note, warns
}

//-- method (utils)

func convAttrsFileToChart(attrs []string) (cattrs map[string][]string) {
	cattrs = map[string][]string{}
	for _, attr := range attrs {
		key, value, _ := strings.Cut(attr, ":")
		if _, ok := cattrs[key]; !ok {
			cattrs[key] = []string{}
		}
		cattrs[key] = append(cattrs[key], value)
	}
	return
}

func convAttrsChartToFile(attrs map[string][]string) (fattrs []string) {
	for akey, avals := range attrs {
		for _, aval := range avals {
			if aval != "" {
				fattrs = append(fattrs, akey + ":" + aval)
			} else {
				fattrs = append(fattrs, akey)
			}
		}
	}
	return
}

func convIDStringToInternal(id string) (MajorKind, mNumberID) {
	// According to the specification, the first letter should specify the kind.
	if len(id) < 1 {
		return MOK_Unknown, mNID_Invalid
	}

	kind, err := GetMajorKind(id[0:1])
	if err != nil {
		return MOK_Unknown, mNID_Invalid
	} else if len(id) < 2 {
		return kind, mNID_Invalid
	}

	nid, err := strconv.ParseUint(id[1:], 10, 64)
	if err != nil {
		return kind, mNID_Invalid
	}

	return kind, mNumberID(nid)
}

func convIDInternalToString(kind MajorKind, nid mNumberID) string {
	if prefix, err := kind.Prefix(); err == nil {
		return prefix + strconv.FormatUint(uint64(nid), 10)
	} else {
		return "?"
	}
}

func sanitizeStartEndDatePair(ts Time, te Time, fixedStart bool) (nts Time, nte Time, sanitized bool) {
	nts = ts
	nte = te
	sanitized = false

	if fixedStart {
		if ts.IsFloating() {
			nte = UnknownTime
			nte.SetUsage(TUK_End)
			sanitized = true
		} else if te.IsFloating() {
			nte = InfiniteFuture
			nte.SetUsage(TUK_End)
			sanitized = true
		}
	} else {
		if te.IsFloating() {
			nts = UnknownTime
			nts.SetUsage(TUK_Start)
			sanitized = true
		} else if ts.IsFloating() {
			nts = InfinitePast
			nts.SetUsage(TUK_Start)
			sanitized = true
		}
	}

	return
}

// Only outcome: none, ambiguous, inverted, or ambigous AND THEN inverted.
func correctStartEndDatePair(ts Time, te Time) (nts Time, nte Time, ambiguous bool, inverted bool) {
	nts = ts
	nte = te

	// Correct ambiguity.
	if !ts.IsFloating() && !ts.IsInfinite() && ts.IsAmbiguous() && !te.IsAmbiguous() {
		newStartDate := ts
		if ts.year == nil && ts.month == nil {
			// Can still be inverted. To be treated below.
			newStartDate.SetYear(te.GetYear())
			newStartDate.SetMonth(te.GetMonth())
		} else if ts.year == nil {
			if te.GetMonth() >= ts.GetMonth() {
				newStartDate.SetYear(te.GetYear())
			} else {
				newStartDate.SetYear(te.GetYear() - 1)
			}
		} else /* if ts.month == nil */ {
			newStartDate.SetMonth(te.GetMonth())
		}

		nts = newStartDate
		ambiguous = true
	} else if !te.IsFloating() && !te.IsInfinite() && te.IsAmbiguous() && !ts.IsAmbiguous() {
		newEndDate := te
		if te.year == nil && te.month == nil {
			// Can still be inverted. To be treated below.
			newEndDate.SetYear(ts.GetYear())
			newEndDate.SetMonth(ts.GetMonth())
		} else if te.year == nil {
			if te.GetMonth() >= ts.GetMonth() {
				newEndDate.SetYear(ts.GetYear())
			} else {
				newEndDate.SetYear(ts.GetYear() + 1)
			}
		} else /* if te.month == nil */ {
			newEndDate.SetMonth(ts.GetMonth())
		}
		nte = newEndDate
		ambiguous = true
	}

	// Correct order.
	if !nts.IsFloating() && !nte.IsFloating() {
		if nts.IsAfter(nte) {
			tmpt := nts
			tmpsu := nts.GetUsage()
			tmpeu := nte.GetUsage()
			nts = nte
			nte = tmpt
			nts.SetUsage(tmpsu)
			nte.SetUsage(tmpeu)
			inverted = true
		}
	}

	return
}

func timeAddDateAmount(this Time, that Time) Time {
	if this.GetUsage() == TUK_Amount || that.GetUsage() != TUK_Amount {
		return UnknownTime
	}

	ret := this.Clone()
	thisv := this.getPseudoGregonianTimeValue()
	thatv := that.getPseudoGregonianTimeValue()

	retd := time.Date(thisv[0], time.Month(thisv[1]), thisv[2], thisv[3], thisv[4], thisv[5], 0, this.GetTimezone())

	// Add time portion.
	timeref := time.Date(2026, time.Month(1), 1, 0, 0, 0, 0, this.GetTimezone())
	timed := time.Date(2026, time.Month(1), 1, thatv[3], thatv[4], thatv[5], 0, this.GetTimezone())
	dur := timed.Sub(timeref)
	retd = retd.Add(dur)

	// Add date portion.
	retd = retd.AddDate(thatv[0], thatv[1], thatv[2])

	// Migrate results.
	ret.SetYear(retd.Year())
	ret.SetMonth(int(retd.Month()))
	ret.SetDay(retd.Day())
	ret.SetHour(retd.Hour())
	ret.SetMinute(retd.Minute())
	ret.SetSecond(retd.Second())

	// Unset unknown fields.
	unsetUnwantedTimeField(this, that, &ret)

	return ret
}

// Amount times don't recognize the timezone.
func timeAddAmountAmount(this Time, that Time) Time {
	if this.GetUsage() != TUK_Amount || that.GetUsage() != TUK_Amount {
		return UnknownTime
	}

	ret := this.Clone()
	ret.UnsetYear()
	ret.UnsetMonth()
	ret.UnsetDay()
	ret.UnsetHour()
	ret.UnsetMinute()
	ret.UnsetSecond()

	thisv := this.getPseudoGregonianTimeValue()
	thatv := that.getPseudoGregonianTimeValue()

	for i := 0; i < 6; i++ {
		thisv[i] += thatv[i]
	}

	// Regularlize time values.
	regularlizeTimeAmount(thisv)

	// Migrate results.
	if thisv[0] != 0 {
		ret.SetYear(thisv[0])
	}
	if thisv[1] != 0 {
		ret.SetMonth(thisv[1])
	}
	if thisv[2] != 0 {
		ret.SetDay(thisv[2])
	}
	if thisv[3] != 0 {
		ret.SetHour(thisv[3])
	}
	if thisv[4] != 0 {
		ret.SetMinute(thisv[4])
	}
	if thisv[5] != 0 {
		ret.SetSecond(thisv[5])
	}

	// Unset unknown fields.
	unsetUnwantedTimeField(this, that, &ret)

	return ret
}

func timeSubDateDate(this Time, that Time) Time {
	if this.GetUsage() == TUK_Amount || that.GetUsage() == TUK_Amount {
		return UnknownTime
	}

	// If the timezone is different, assume Gregorian calendars.
	if this.GetTimezone() != that.GetTimezone() {
		_, tzoff1 := time.Now().In(this.GetTimezone()).Zone()
		_, tzoff2 := time.Now().In(that.GetTimezone()).Zone()
		tzoff := tzoff2 - tzoff1
		
		that = that.Add(TimeAmount(0, 0, 0, 0, 0, tzoff))
		that.SetTimezone(this.GetTimezone())
	}

	if !that.IsAfter(this) {
		tmpt := that
		that = this
		this = tmpt
	}

	thisv := this.getPseudoGregonianTimeValue()
	thatv := that.getPseudoGregonianTimeValue()
	if that.usage == TUK_End && this.usage != TUK_End {
		thatv[5] += 1
	}
	thisd := time.Date(thisv[0], time.Month(thisv[1]), thisv[2], thisv[3], thisv[4], thisv[5], 0, this.GetTimezone())
	thatd := time.Date(thatv[0], time.Month(thatv[1]), thatv[2], thatv[3], thatv[4], thatv[5], 0, that.GetTimezone())

	// Subtract time portion.
	time1 := time.Date(2026, time.Month(1), 1, thisv[3], thisv[4], thisv[5], 0, this.GetTimezone())
	time2 := time.Date(2026, time.Month(1), 1, thatv[3], thatv[4], thatv[5], 0, this.GetTimezone())
	timediff := int(time2.Sub(time1) / 1000000000)

	// Subtract date portion.
	// Day diff code snippet: https://dev.to/samwho/get-the-number-of-days-between-two-dates-in-go-5bf3
    days := -thisd.YearDay()
    for year := thisd.Year(); year < thatd.Year(); year++ {
        days += time.Date(year, time.December, 31, 0, 0, 0, 0, time.UTC).YearDay()
    }
    days += thatd.YearDay()

	// Migrate results.
	retv := []int{ 0, 0, days, 0, 0, timediff }
	regularlizeTimeAmount(retv)

	sidx := 0
	for ; sidx < 6; sidx++ {
		if retv[sidx] != 0 {
			break
		}
	}

	eidx := 6
	for ; eidx > 0; eidx-- {
		if retv[eidx-1] != 0 {
			break
		}
	}

	ret := CreateEmptyTime(TUK_Amount)

	setters := []func(int){
		ret.SetYear,
		ret.SetMonth,
		ret.SetDay,
		ret.SetHour,
		ret.SetMinute,
		ret.SetSecond,
	}

	if eidx > sidx {
		for i := sidx; i < eidx; i++ {
			setters[i](retv[i])
		}
	} else {
		ret.SetSecond(0)
	}

	return ret
}

func regularlizeTimeAmount(thisv []int) {
	// FIXME: overflow hazard
	thisv[2] = thisv[2] + 365*thisv[0]
	thisv[0] = 0

	thisv[2] = thisv[2] + 30*thisv[1]
	thisv[1] = 0

	thisv[3] = thisv[3] + 24*thisv[2]
	thisv[2] = 0

	thisv[4] = thisv[4] + 60*thisv[3]
	thisv[3] = 0

	thisv[5] = thisv[5] + 60*thisv[4]
	thisv[4] = 0

	carry := 0
	carry, thisv[5] = ((thisv[5] + carry) / 60), ((thisv[5] + carry) % 60)
	carry, thisv[4] = ((thisv[4] + carry) / 60), ((thisv[4] + carry) % 60)
	carry, thisv[3] = ((thisv[3] + carry) / 24), ((thisv[3] + carry) % 24)

	// Years need another treatment because 365 is not divisible by 30.
	thisv[0], carry = ((thisv[2] + carry) / 365), ((thisv[2] + carry) % 365)
	thisv[1], thisv[2] = (carry / 30), (carry % 30)
	return
}

// FIXME: optimize this.
func unsetUnwantedTimeField(this Time, that Time, ret *Time) {
	thisv := this.getPseudoGregonianTimeValue()
	retv := ret.getPseudoGregonianTimeValue()

	// Unset unwanted fields. (two directions)
	if isSpecialTimeValue(this.GetSecond()) && isSpecialTimeValue(that.GetSecond()) && retv[5] == thisv[5] {
		ret.UnsetSecond()
		if isSpecialTimeValue(this.GetMinute()) && isSpecialTimeValue(that.GetMinute()) && retv[4] == thisv[4] {
			ret.UnsetMinute()
			if isSpecialTimeValue(this.GetHour()) && isSpecialTimeValue(that.GetHour()) && retv[3] == thisv[3] {
				ret.UnsetHour()
				if isSpecialTimeValue(this.GetDay()) && isSpecialTimeValue(that.GetDay()) && retv[2] == thisv[2] {
					ret.UnsetDay()
					if isSpecialTimeValue(this.GetMonth()) && isSpecialTimeValue(that.GetMonth()) && retv[1] == thisv[1] {
						ret.UnsetMonth()
						if isSpecialTimeValue(this.GetYear()) && isSpecialTimeValue(that.GetYear()) && retv[0] == thisv[0] {
							ret.UnsetYear()
						}
					}
				}
			}
		}
	}

	if isSpecialTimeValue(this.GetYear()) && isSpecialTimeValue(that.GetYear()) && retv[0] == thisv[0] {
		ret.UnsetYear()
		if isSpecialTimeValue(this.GetMonth()) && isSpecialTimeValue(that.GetMonth()) && retv[1] == thisv[1] {
			ret.UnsetMonth()
			if isSpecialTimeValue(this.GetDay()) && isSpecialTimeValue(that.GetDay()) && retv[2] == thisv[2] {
				ret.UnsetDay()
				if isSpecialTimeValue(this.GetHour()) && isSpecialTimeValue(that.GetHour()) && retv[3] == thisv[3] {
					ret.UnsetHour()
					if isSpecialTimeValue(this.GetMinute()) && isSpecialTimeValue(that.GetMinute()) && retv[4] == thisv[4] {
						ret.UnsetMinute()
						if isSpecialTimeValue(this.GetSecond()) && isSpecialTimeValue(that.GetSecond()) && retv[5] == thisv[5] {
							ret.UnsetSecond()
						}
					}
				}
			}
		}
	}

	return 
}

//-- vvv Constants vvv

//-- type mTimeKind

const TKValue_Max int = math.MaxInt
const TKValue_Min int = math.MinInt 
const TKValue_Unknown int = math.MinInt + 1 

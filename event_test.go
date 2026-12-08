package libchr 

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"github.com/gwangmu/libchr/internal/file"
	"github.com/gwangmu/libchr/internal/test"
)

type fileEvent = file.Event

func TestSingleEvent_Event(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'single_event.chr'...")
	file, wf, err := file.LoadFileFromURI(nil, "./single_event.chr", "")
	if err != nil {
		t.Fatal(err)
		return
	}
	test.PrintAllWarnings(wf)

	t.Logf("Loading event...")
	event, we := createEventFromParsed(file.Event[0])
	test.PrintAllWarnings(we)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(event.GetTitle(), "Wherever")
	test.AssertEQ(event.GetCategory(), "Residence")
	test.AssertEQ(event.GetStartDate().Summary(), "1991-03-29 __:__:__.___ (UTC, Attr0)")
	test.AssertEQ(event.GetEndDate().Summary(), "1991-04-** **:**:**.*** (UTC, Attr1)")
	test.AssertEQ(event.HasAttrKey("Attr2"), true)
	test.AssertEQ(event.GetAttrs("Attr2")[0], "")
	test.AssertEQ(event.HasAttrKey("Attr3"), true)
	test.AssertEQ(event.GetAttrs("Attr3")[0], "")
	test.AssertEQ(event.HasAttrKey("Attr4"), true)
	test.AssertEQ(event.GetAttrs("Attr4")[0], "Val")
	test.AssertEQ(event.HasAttrKey("Attr5"), true)
	test.AssertEQ(event.GetAttrs("Attr5")[0], "Val0")
	test.AssertEQ(event.GetAttrs("Attr5")[1], "Val1")
	test.AssertEQ(event.GetNote().Title, "")
	test.AssertEQ(event.GetNote().Snippets[0].Time.String(), "(unknown)")
	test.AssertEQ(event.GetNote().Snippets[0].Text, "Some note")

	t.Log("End test.")
}

func TestContinuedEvent_Event(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'cont_events.chr'...")
	file, wf, err := file.LoadFileFromURI(nil, "./cont_events.chr", "")
	if err != nil {
		t.Fatal(err)
		return
	}
	test.PrintAllWarnings(wf)

	t.Logf("Loading events...")
	slices.SortFunc(file.Event, func (ea, eb fileEvent) int {
		aid, _ := strconv.Atoi(ea.ID[1:])
		bid, _ := strconv.Atoi(eb.ID[1:])
		return aid - bid
	})
	e0, w0 := createEventFromParsed(file.Event[0])
	test.PrintAllWarnings(w0)
	e1, w1 := createEventFromParsed(file.Event[1])
	test.PrintAllWarnings(w1)

	t.Logf("Linking events...")

	// 'e0' should have been reserved at event creation.
	test.AssertEQ(len(e1.ContinuedFrom.Get()), 1)
	test.AssertEQ(e1.ContinuedFrom.Get()[0].GetIntrinsicID(), "e0")
	test.AssertEQ(e1.ContinuedFrom.Get()[0].GetQualifiedID(), "e0")
	test.AssertEQ(e1.ContinuedFrom.Get()[0].IsUnresolved(), true)
	test.AssertEQ(e1.ContinuedFrom.Get()[0].getNumberID(), mNID_Unassigned)

	// Creating and re-reserving the same object shouldn't change anything.
	e1.ContinuedFrom.Link(e0, true)
	test.AssertEQ(len(e1.ContinuedFrom.Get()), 1)
	test.AssertEQ(len(e0.ContinuedTo.Get()), 1)
	test.AssertEQ(e1.ContinuedFrom.Has(e0), true)
	test.AssertEQ(e0.ContinuedTo.Has(e1), true)
	test.AssertEQ(e0.IsUnresolved(), false)
	e1.ContinuedFrom.Link(e0, true)
	test.AssertEQ(len(e1.ContinuedFrom.Get()), 1)
	test.AssertEQ(len(e0.ContinuedTo.Get()), 1)
	test.AssertEQ(e1.ContinuedFrom.Has(e0), true)
	test.AssertEQ(e0.ContinuedTo.Has(e1), true)
	test.AssertEQ(e0.IsUnresolved(), false)
	e1.ContinuedFrom.Reserve("e0")
	test.AssertEQ(len(e1.ContinuedFrom.Get()), 1)
	test.AssertEQ(len(e0.ContinuedTo.Get()), 1)
	test.AssertEQ(e1.ContinuedFrom.Has(e0), true)
	test.AssertEQ(e0.ContinuedTo.Has(e1), true)
	test.AssertEQ(e0.IsUnresolved(), false)
	e1.ContinuedFrom.Unlink(e0, false)
	test.AssertEQ(len(e1.ContinuedFrom.Get()), 1)
	test.AssertEQ(len(e0.ContinuedTo.Get()), 0)
	test.AssertEQ(e1.ContinuedFrom.Has(e0), false)
	test.AssertEQ(e0.ContinuedTo.Has(e1), false)
	test.AssertEQ(e0.IsUnresolved(), false)
	e1.ContinuedFrom.Unreserve("e0")
	test.AssertEQ(len(e1.ContinuedFrom.Get()), 0)
	test.AssertEQ(len(e0.ContinuedTo.Get()), 0)

	// Re-creating should also be possible. 
	e1.ContinuedFrom.Link(e0, true)
	test.AssertEQ(len(e1.ContinuedFrom.Get()), 1)
	test.AssertEQ(len(e0.ContinuedTo.Get()), 1)
	test.AssertEQ(e1.ContinuedFrom.Has(e0), true)
	test.AssertEQ(e0.ContinuedTo.Has(e1), true)
	test.AssertEQ(e0.IsUnresolved(), false)
	e1.ContinuedFrom.Unlink(e0, false)
	test.AssertEQ(len(e1.ContinuedFrom.Get()), 1)
	test.AssertEQ(len(e0.ContinuedTo.Get()), 0)
	test.AssertEQ(e1.ContinuedFrom.Has(e0), false)
	test.AssertEQ(e0.ContinuedTo.Has(e1), false)
	test.AssertEQ(e0.IsUnresolved(), false)
	e1.ContinuedFrom.Link(e0, true)
	test.AssertEQ(len(e1.ContinuedFrom.Get()), 1)
	test.AssertEQ(len(e0.ContinuedTo.Get()), 1)
	test.AssertEQ(e1.ContinuedFrom.Has(e0), true)
	test.AssertEQ(e0.ContinuedTo.Has(e1), true)
	test.AssertEQ(e0.IsUnresolved(), false)

	t.Log("End test.")
}

func TestEventEmbeddingEvent_Event(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'event_embedding_event.chr'...")
	file, wf, err := file.LoadFileFromURI(nil, "./event_embedding_event.chr", "")
	if err != nil {
		t.Fatal(err)
		return
	}
	test.PrintAllWarnings(wf)
	slices.SortFunc(file.Event, func (ea, eb fileEvent) int {
		aid, _ := strconv.Atoi(ea.ID[1:])
		bid, _ := strconv.Atoi(eb.ID[1:])
		return aid - bid
	})

	t.Logf("Loading event (all embed)...")
	e2, w2 := createEventFromParsed(file.Event[2])
	test.PrintAllWarnings(w2)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(e2.IsEventEmbedding(), true)
	test.AssertEQ(e2.GetTitle(), "Wherever")
	test.AssertEQ(e2.GetStartDate().Summary(), "1991-03-29 __:__:__.___ (UTC, Attr0)")
	test.AssertEQ(e2.GetEndDate().Summary(), "1991-04-** **:**:**.*** (UTC, Attr1)")
	test.AssertEQ(e2.GetEmbeddedEvent().GetNote().Title, "")
	test.AssertEQ(e2.GetEmbeddedEvent().GetNote().Snippets[0].Time.String(), "(unknown)")
	test.AssertEQ(e2.GetEmbeddedEvent().GetNote().Snippets[0].Text, "Some note")

	t.Logf("Loading event (partial overriding)...")
	e3, w3 := createEventFromParsed(file.Event[3])
	test.PrintAllWarnings(w3)
	e4, w4 := createEventFromParsed(file.Event[4])
	test.PrintAllWarnings(w4)
	e5, w5 := createEventFromParsed(file.Event[5])
	test.PrintAllWarnings(w5)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(e3.GetTitle(), "Overridden title")
	test.AssertEQ(e4.GetStartDate().String(), "0000-01-02")
	test.AssertEQ(e5.GetEndDate().String(), "9999-01-02")

	t.Log("End test.")
}

func TestBrokenEvent_Event(t *testing.T) {
	test.Initialize(t, "assets")
	var idx int

	t.Logf("Loading 'broken_event.chr'...")
	file, wf, err := file.LoadFileFromURI(nil, "./broken_event.chr", "")
	if err != nil {
		t.Fatal(err)
		return
	}
	test.PrintAllWarnings(wf)

	t.Logf("Investigating loaded file...")
	test.AssertWarnContains(wf, "non-standard event ID")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "Broken ID") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e0, w0 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w0)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(e0.GetAttrs("OldID")[0], "borked")
	test.AssertEQ(e0.GetIntrinsicID(), "?")
	test.AssertEQ(e0.GetQualifiedID(), "?")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "Both-embedding") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e1, w1 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w1)

	t.Logf("Investigating loaded event...")
	test.AssertWarnContains(w1, "cannot load an embedded event")
	test.AssertWarnContains(w1, "attempted to embed both")
	test.AssertEQ(e1.GetEmbedEventLink(), "/borked/path")
	test.AssertEQ(e1.GetEmbedChartLink(), "")
	test.AssertEQ(e1.IsEventEmbedding(), true)
	test.AssertEQ(e1.IsChartEmbedding(), false)

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "Swapped dates (1)") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e2, w2 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w2)

	t.Logf("Investigating loaded event...")
	test.AssertWarnContains(w2, "inverted")
	test.AssertEQ(e2.GetStartDate().String(), "0000-01-02")
	test.AssertEQ(e2.GetEndDate().String(), "9999-01-02")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "Infinite future") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e3, w3 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w3)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(e3.GetEndDate().IsInfiniteFuture(), true)
	test.AssertEQ(e3.GetEndDate().String(), "(inf)")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "Infinite past") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e4, w4 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w4)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(e4.GetStartDate().IsInfinitePast(), true)
	test.AssertEQ(e4.GetStartDate().String(), "(-inf)")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "correction (1)") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e5, w5 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w5)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(e5.GetStartDate().String(), "9999-01-__")
	test.AssertEQ(e5.GetEndDate().String(), "9999-02-**")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "correction (2)") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e6, w6 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w6)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(e6.GetStartDate().String(), "9999-01-__")
	test.AssertEQ(e6.GetEndDate().String(), "9999-01-**")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "correction (3)") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e7, w7 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w7)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(e7.GetStartDate().String(), "9998-03-__")
	test.AssertEQ(e7.GetEndDate().String(), "9999-02-**")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "Broken date (1)") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e8, w8 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w8)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(e8.GetStartDate().String(), "9999-02-00")
	test.AssertEQ(e8.GetEndDate().String(), "9999-02-**")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "Broken date (2)") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e9, w9 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w9)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(e9.GetStartDate().String(), "9999-02-00")
	test.AssertEQ(e9.GetEndDate().String(), "9999-02-08")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "Explicit inf") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e10, w10 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w10)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(e10.GetStartDate().String(), "(-inf)")
	test.AssertEQ(e10.GetEndDate().String(), "0000-01-02")
	e10.SetStartDate(InfiniteFuture)
	test.AssertEQ(e10.GetStartDate().String(), "0000-01-02")
	test.AssertEQ(e10.GetEndDate().String(), "(inf)")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "Empty 'Continued") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	_, w11 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w11)

	t.Logf("Investigating loaded event...")
	test.AssertWarnContains(w11, "'ContinuedFrom' attribute.*empty.")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "Start at inf") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e12, w12 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w12)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(e12.GetStartDate().String(), "(inf)")
	test.AssertEQ(e12.GetEndDate().String(), "(inf)")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "End at inf") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e13, w13 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w13)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(e13.GetStartDate().String(), "(-inf)")
	test.AssertEQ(e13.GetEndDate().String(), "(-inf)")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "Inverted inf") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e14, w14 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w14)

	t.Logf("Investigating loaded event...")
	test.AssertWarnContains(w14, "inverted")
	test.AssertEQ(e14.GetStartDate().String(), "(-inf)")
	test.AssertEQ(e14.GetEndDate().String(), "(inf)")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "Wrong infinite future") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e15, w15 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w15)

	t.Logf("Investigating loaded event...")
	test.AssertWarnContains(w15, "inverted")
	test.AssertEQ(e15.GetStartDate().String(), "1991-__-__")
	test.AssertEQ(e15.GetEndDate().String(), "(inf)")

	idx = slices.IndexFunc(file.Event, func(e fileEvent) bool { return e.Title != nil && strings.Contains(*e.Title, "Wrong infinite past") })
	t.Logf("Loading event '%s'...", *file.Event[idx].Title)
	e16, w16 := createEventFromParsed(file.Event[idx])
	test.PrintAllWarnings(w16)

	t.Logf("Investigating loaded event...")
	test.AssertWarnContains(w16, "inverted")
	test.AssertEQ(e16.GetStartDate().String(), "(-inf)")
	test.AssertEQ(e16.GetEndDate().String(), "1991-**-**")

	t.Log("End test.")
}

func TestExport_Event(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading events from 'single_event.chr'...")
	fs, _, _ := file.LoadFileFromURI(nil, "./single_event.chr", "")

	fse := fs.Event[0]
	cse, _ := createEventFromParsed(fse)
	ese, _ := cse.export()

	t.Logf("Investigating loaded event...")
	test.AssertEQ(fse.Equal(ese), true)

	t.Logf("Loading events from 'cont_events.chr'...")
	fc, _, _ := file.LoadFileFromURI(nil, "./cont_events.chr", "")

	fce0 := fc.Event[0]
	cce0, _ := createEventFromParsed(fce0)
	ece0, _ := cce0.export()

	fce1 := fc.Event[1]
	cce1, _ := createEventFromParsed(fce1)
	ece1, _ := cce1.export()

	t.Logf("Investigating loaded event...")
	test.AssertEQ(fce0.Equal(ece0), true)
	test.AssertEQ(fce1.Equal(ece1), true)

	t.Logf("Loading events from 'linked_objs.chr'...")
	fl, _, _ := file.LoadFileFromURI(nil, "./linked_objs.chr", "")

	fle0 := fl.Event[0]
	cle0, _ := createEventFromParsed(fle0)
	ele0, _ := cle0.export()

	fle1 := fl.Event[1]
	cle1, _ := createEventFromParsed(fle1)
	ele1, _ := cle1.export()

	t.Logf("Investigating loaded event...")
	test.AssertEQ(fle0.Equal(ele0), true)
	test.AssertEQ(fle1.Equal(ele1), true)

	t.Logf("Loading events from 'event_embedding_event.chr'...")
	fee, _, _:= file.LoadFileFromURI(nil, "./event_embedding_event.chr", "")

	feee3 := fee.Event[3]
	ceee3, _ := createEventFromParsed(feee3)
	eeee3, _ := ceee3.export()

	feee4 := fee.Event[4]
	ceee4, _ := createEventFromParsed(feee4)
	eeee4, _ := ceee4.export()

	feee5 := fee.Event[5]
	ceee5, _ := createEventFromParsed(feee5)
	eeee5, _ := ceee5.export()

	t.Logf("Investigating loaded event...")
	test.AssertEQ(feee3.Equal(eeee3), true)
	test.AssertEQ(feee4.Equal(eeee4), true)
	test.AssertEQ(feee5.Equal(eeee5), true)

	t.Logf("Loading events from 'subchart_embed_simple.chr'...")
	fce, _, _:= file.LoadFileFromURI(nil, "./subchart_embed_simple.chr", "")

	fcee2 := fce.Event[2]
	ccee2, _ := createEventFromParsed(fcee2)
	ecee2, _ := ccee2.export()

	fcee3 := fce.Event[3]
	ccee3, _ := createEventFromParsed(fcee3)
	ecee3, _ := ccee3.export()

	t.Logf("Investigating loaded event...")
	test.AssertEQ(fcee2.Equal(ecee2), true)
	test.AssertEQ(fcee3.Equal(ecee3), true)

	t.Log("End test.")
}

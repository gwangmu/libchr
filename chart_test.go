package libchr

import (
	"slices"
	"testing"
	"github.com/gwangmu/libchr/internal/file"
	"github.com/gwangmu/libchr/internal/test"
)

func TestSingleEvent_Chart(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'single_event.chr'...")
	chart, wc, _ := CreateChart("single_event.chr", "")
	test.PrintAllWarnings(wc)

	t.Logf("Investigating loaded event...")
	event := chart.GetObjectByIntrinsicID("e0").(*Event)
	test.AssertEQ(event, chart.GetObjectByQualifiedID("e0").(*Event))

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

	t.Logf("End test.")
}

func TestDuplicateIDEvents_Chart(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'dup_id_events.chr'...")
	chart, wc, _ := CreateChart("dup_id_events.chr", "")
	test.PrintAllWarnings(wc)

	t.Logf("Investigating loaded event...")
	test.AssertWarnContains(wc, "duplicate")
	test.AssertEQ(chart.GetEventsInCategory("")[0].GetTitle(), "Event0")
	test.AssertEQ(chart.GetEventsInCategory("")[0].GetIntrinsicID(), "e1")
	test.AssertEQ(chart.GetEventsInCategory("")[0].GetAttrs("OldID")[0], "e0")
	test.AssertEQ(chart.GetEventsInCategory("")[1].GetTitle(), "Event1")
	test.AssertEQ(chart.GetEventsInCategory("")[1].GetIntrinsicID(), "e2")
	test.AssertEQ(chart.GetEventsInCategory("")[1].GetAttrs("OldID")[0], "e0")
	test.AssertEQ(chart.GetEventsInCategory("")[2].GetTitle(), "Event2")
	test.AssertEQ(chart.GetEventsInCategory("")[2].GetIntrinsicID(), "e0")

	t.Logf("End test.")
}

func TestBrokenEvents_Chart(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'broken_event.chr'...")
	chart, wc, _ := CreateChart("broken_event.chr", "")
	test.PrintAllWarnings(wc)

	t.Logf("Investigating loaded event...")
	test.AssertWarnContains(wc, "Broken ID.*non-standard.*ID")
	test.AssertWarnContains(wc, "Broken ID.*OldID:borked.*corrected")
	test.AssertWarnContains(wc, "Infinite past date.*OldID:e1.*corrected")
	test.AssertWarnContains(wc, "Infinite future date.*OldID:e1.*corrected")
	test.AssertWarnContains(wc, "Explicit infinite.*OldID:e1.*corrected")
	//test.AssertWarnContains(wc, "Empty 'ContinuedFrom'.*OldID:e1.*corrected")
	test.AssertWarnContains(wc, "Swapped dates \\(1\\).*OldID:e1.*corrected")
	test.AssertWarnContains(wc, "Ambiguous.*\\(1\\).*OldID:e1.*corrected")
	test.AssertWarnContains(wc, "Ambiguous.*\\(2\\).*OldID:e1.*corrected")
	test.AssertWarnContains(wc, "Ambiguous.*\\(3\\).*OldID:e1.*corrected")
	test.AssertWarnContains(wc, "Broken date \\(2\\).*OldID:e1.*corrected")
	test.AssertEQ(chart.GetObjectByQualifiedID("e0").(*Event).IsChartEmbedding(), false)

	// Ensure no duplicate IDs.
	aevIDs := []string{}
	for _, ev := range chart.GetEventsInCategory("") {
		aevIDs = append(aevIDs, ev.GetIntrinsicID())
	}
	slices.Sort(aevIDs)
	naevIDs := slices.Compact(aevIDs)
	test.AssertEQ(len(aevIDs), len(naevIDs))

	t.Logf("End test.")
}

func TestBrokenIDAnnex_Chart(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'broken_id_annex.chr'...")
	chart, wc, _ := CreateChart("broken_id_annex.chr", "")
	test.PrintAllWarnings(wc)

	t.Logf("Investigating loaded event...")
	test.AssertWarnContains(wc, "Broken ID.*non-standard.*ID")
	test.AssertWarnContains(wc, "Broken ID.*OldID:borked.*corrected")
	test.AssertWarnContains(wc, "Wrong ID.*non-standard.*ID")
	test.AssertWarnContains(wc, "Wrong ID.*OldID:e0.*corrected")
	test.AssertWarnContains(wc, "Annex2.*OldID:a1.*corrected")
	test.AssertWarnContains(wc, "Annex3.*OldID:a1.*corrected")
	//test.AssertWarnContains(wc, "Annex4.*OldID:a1.*corrected")

	// Ensure no duplicate IDs.
	aaIDs := []string{}
	for _, a := range chart.GetAnnexs() {
		aaIDs = append(aaIDs, a.GetIntrinsicID())
	}
	slices.Sort(aaIDs)
	naaIDs := slices.Compact(aaIDs)
	test.AssertEQ(len(aaIDs), len(naaIDs))

	t.Logf("End test.")
}

func TestLinkedObjects_Chart(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'linked_objs.chr'...")
	chart, wc, _ := CreateChart("linked_objs.chr", "")
	test.PrintAllWarnings(wc)

	t.Logf("Investigating loaded event...")
	test.AssertWarnContains(wc, "Event1.*dangling 'ContinuedFrom'")
	test.AssertEQ(len(chart.GetObjectByQualifiedID("e0").(*Event).ContinuedFrom.Get()), 1)
	test.AssertEQ(chart.GetObjectByQualifiedID("e0").(*Event).ContinuedFrom.Get()[0].GetTitle(), "Event1")
	test.AssertEQ(len(chart.GetObjectByQualifiedID("e1").(*Event).ContinuedTo.Get()), 1)
	test.AssertEQ(chart.GetObjectByQualifiedID("e1").(*Event).ContinuedTo.Get()[0].GetTitle(), "Event0")
	test.AssertEQ(len(chart.GetObjectByQualifiedID("e0").(*Event).Attached.Get()), 1)
	test.AssertEQ(chart.GetObjectByQualifiedID("e0").(*Event).Attached.Get()[0].GetTitle(), "Annex0")
	test.AssertEQ(len(chart.GetObjectByQualifiedID("e0").(*Event).ExtraNote.Get()), 1)
	test.AssertEQ(chart.GetObjectByQualifiedID("e0").(*Event).ExtraNote.Get()[0].GetTitle(), "Annex1")
	test.AssertEQ(len(chart.GetObjectByQualifiedID("a0").(*Annex).AttachTo.Get()), 1)
	test.AssertEQ(chart.GetObjectByQualifiedID("a0").(*Annex).AttachTo.Get()[0].(*Event).GetTitle(), "Event0")
	test.AssertEQ(len(chart.GetObjectByQualifiedID("a1").(*Annex).ExtraNoteOf.Get()), 2)
	test.AssertEQ(chart.GetObjectByQualifiedID("a1").(*Annex).ExtraNoteOf.Get()[0].(*Event).GetTitle(), "Event0")
	test.AssertEQ(len(chart.GetObjectByQualifiedID("e1").(*Event).ContinuedFrom.Get()), 1)
	test.AssertEQ(chart.GetObjectByQualifiedID("e1").(*Event).ContinuedFrom.Get()[0].IsUnresolved(), true) 
	test.AssertEQ(chart.GetObjectByQualifiedID("e1").(*Event).ContinuedFrom.Get()[0].GetQualifiedID(), "e4") 

	// Mimic runtime chart manipulation
	// E.g., add event/annex, create/remove links, change dates, ...
	t.Logf("Mimicking runtime chart manipulation...")
	nev := CreateEmptyEvent()
	test.AssertEQ(nev.GetIntrinsicID(), "?")

	// After adding it to the chart, it should assign the ID.
	if err := chart.AddObject(nev); err != nil {
		t.Fatal(err)
		return
	}
	test.AssertEQ(nev.GetIntrinsicID(), "e2")

	// Setting a new title
	nev.SetTitle("New event")
	test.AssertEQ(nev.GetTitle(), "New event")

	// Removing and (re-)adding the event.
	chart.RemoveObject(nev)
	test.AssertEQ(nev.GetIntrinsicID(), "?")
	test.AssertEQ(nev.GetTitle(), "New event")
	if err := chart.AddObject(nev); err != nil {
		t.Fatal(err)
		return
	}
	test.AssertEQ(nev.GetIntrinsicID(), "e2")
	test.AssertEQ(nev.GetTitle(), "New event")

	// Assigning a start date.
	chart.RemoveObject(nev)
	nev.SetStartDate(TimeAt(2026, 1, 11))
	if err := chart.AddObject(nev); err != nil {
		t.Fatal(err)
		return
	}
	eidsInit := []string{"e0", "e2", "e1"}
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eidsInit[i])
	}

	// Changing a start date.
	nev.SetStartDate(TimeAt(2026, 1, 14))
	eidsC0 := []string{"e0", "e1", "e2"}
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eidsC0[i])
	}

	nev.SetStartDate(UnknownTime)
	eidsC1 := []string{"e0", "e1", "e2"}
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eidsC1[i])
	}

	nev.SetStartDate(InfiniteFuture)
	eidsC2 := []string{"e0", "e1", "e2"}
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eidsC2[i])
	}

	nev.SetEndDate(InfinitePast)
	eidsCx := []string{"e2", "e0", "e1"}
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eidsCx[i])
	}
	test.AssertEQ(nev.GetStartDate().String(), "(-inf)")
	test.AssertEQ(nev.GetEndDate().String(), "(inf)")

	nev.SetStartDate(TimeAt(2026, 1, 11))
	eidsCy := []string{"e0", "e2", "e1"}
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eidsCy[i])
	}
	test.AssertEQ(nev.GetStartDate().String(), "2026-01-11")
	test.AssertEQ(nev.GetEndDate().String(), "(inf)")

	nev.SetEndDate(TimeAt(2026, 1, 8))
	eidsCz := []string{"e2", "e0", "e1"}
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eidsCz[i])
	}
	test.AssertEQ(nev.GetStartDate().String(), "2026-01-08")
	test.AssertEQ(nev.GetEndDate().String(), "2026-01-11")

	nev.SetEndDate(TimeAt(2026, 1, 8))
	eidsCw := []string{"e2", "e0", "e1"}
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eidsCw[i])
	}
	test.AssertEQ(nev.GetStartDate().String(), "2026-01-08")
	test.AssertEQ(nev.GetEndDate().String(), "2026-01-08")
	test.AssertEQ(TimeAt(2026, 1, 8, 0, 0, 0).IsAfter(nev.GetStartDate()), true)
	test.AssertEQ(nev.GetEndDate().IsAfter(TimeAt(2026, 1, 8, 23, 59, 59)), true)

	nev.SetStartDate(InfinitePast)
	eidsC3 := []string{"e2", "e0", "e1"}
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eidsC3[i])
	}

	// Event starting from infinite future.
	nev2 := CreateEmptyEvent()
	nev2.SetStartDate(InfiniteFuture)
	if err := chart.AddObject(nev2); err != nil {
		t.Fatal(err)
		return
	}
	test.AssertEQ(nev2.GetStartDate().String(), "(inf)")
	test.AssertEQ(nev2.GetEndDate().String(), "(inf)")

	eids2 := []string{"e2", "e0", "e1", "e3"}
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eids2[i])
	}

	// Move category.
	e1 := chart.GetObjectByQualifiedID("e1").(*Event)
	e1.SetCategory("Some Category")
	eids3 := []string{"e2", "e0", "e3"}
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eids3[i])
	}
	test.AssertEQ(chart.GetEventsInCategory("Some Category")[0].GetTitle(), "Event1")

	chart.AddObject(e1)
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eids3[i])
	}
	test.AssertEQ(chart.GetEventsInCategory("Some Category")[0].GetTitle(), "Event1")

	e1.SetStartDate(TimeAt(2026, 1, 5))
	e1.SetCategory("")
	eids4 := []string{"e2", "e1", "e0", "e3"}
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eids4[i])
	}

	chart.AddObject(e1)
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eids4[i])
	}

	e1.SetCategory("Another Category")
	eids5 := []string{"e2", "e0", "e3"}
	for i, eobj := range chart.GetEventsInCategory("") {
		test.AssertEQ(eobj.GetIntrinsicID(), eids5[i])
	}

	// Create ContinuedFrom.
	nev3 := CreateEmptyEvent()
	nev3.SetTitle("New event 2")
	if err := chart.AddObject(nev3); err != nil {
		t.Fatal(err)
		return
	}
	test.AssertEQ(nev3.GetIntrinsicID(), "e4")
	test.AssertEQ(chart.GetObjectByQualifiedID("e1").(*Event).ContinuedFrom.Get()[0].GetTitle(), "New event 2")
	test.AssertEQ(nev3.ContinuedTo.Get()[0].GetTitle(), "Event1")

	e0 := chart.GetObjectByQualifiedID("e0").(*Event)
	nev3.ContinuedFrom.Link(e0, true)
	test.AssertEQ(nev3.ContinuedFrom.Get()[0].GetTitle(), "Event0")
	test.AssertEQ(e0.ContinuedTo.Get()[0].GetTitle(), "New event 2")

	e1.ContinuedFrom.Unlink(nev3, false)
	test.AssertEQ(len(e1.ContinuedFrom.Get()), 1)
	test.AssertEQ(len(nev3.ContinuedTo.Get()), 0)
	test.AssertEQ(e1.ContinuedFrom.Get()[0].IsUnresolved(), true)

	e1.ContinuedFrom.Link(e0, false)
	test.AssertEQ(len(e1.ContinuedFrom.Get()), 1)
	test.AssertEQ(len(nev3.ContinuedTo.Get()), 0)
	test.AssertEQ(e1.ContinuedFrom.Get()[0].IsUnresolved(), true)

	e1.ContinuedFrom.Link(nev3, false)
	test.AssertEQ(len(e1.ContinuedFrom.Get()), 1)
	test.AssertEQ(len(nev3.ContinuedTo.Get()), 1)
	test.AssertEQ(e1.ContinuedFrom.Get()[0].GetTitle(), "New event 2")

	e1.ContinuedFrom.Unreserve("e4")
	test.AssertEQ(len(e1.ContinuedFrom.Get()), 0)
	test.AssertEQ(len(nev3.ContinuedTo.Get()), 0)

	// Create AttachTo.
	a0 := chart.GetObjectByQualifiedID("a0").(*Annex)
	a0.AttachTo.Link(nev3, true)
	test.AssertEQ(len(a0.AttachTo.Get()), 2)
	test.AssertEQ(len(nev3.Attached.Get()), 1)
	test.AssertEQ(nev3.Attached.Get()[0].GetTitle(), "Annex0")
	test.AssertEQ(a0.AttachTo.Get()[1].(*Event).GetTitle(), "New event 2")

	a0.AttachTo.Unreserve("e0")
	test.AssertEQ(len(a0.AttachTo.Get()), 1)
	test.AssertEQ(len(e0.Attached.Get()), 0)

	// Create ExtraNoteOf.
	a1 := chart.GetObjectByQualifiedID("a1").(*Annex)
	nax1 := CreateEmptyAnnex()
	nax1.SetTitle("New annex")
	if err := chart.AddObject(nax1); err != nil {
		t.Fatal(err)
		return
	}
	test.AssertEQ(nax1.GetIntrinsicID(), "a2")
	test.AssertEQ(len(a1.ExtraNoteOf.Get()), 2)
	test.AssertEQ(e0.ExtraNote.Get()[0].GetTitle(), "Annex1")
	test.AssertEQ(a1.ExtraNoteOf.Get()[0].(*Event).GetTitle(), "Event0")
	test.AssertEQ(a1.ExtraNoteOf.Get()[1].(*Annex).GetTitle(), "New annex")
	test.AssertEQ(nax1.ExtraNote.Get()[0].GetTitle(), "Annex1")

	chart.RemoveObject(nax1)
	test.AssertEQ(a1.ExtraNoteOf.Get()[1].IsUnresolved(), true)

	t.Logf("End test.")
}

func TestSimpleSubchartEmbedding_Chart(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'subchart_embed_simple.chr'...")
	chart, wc, _ := CreateChart("subchart_embed_simple.chr", "")
	test.PrintAllWarnings(wc)

	t.Logf("Loading single_event subchart...")
	sc1, wsc1 := chart.GetObjectByQualifiedID("e2").(*Event).GetSubchart()
	test.PrintAllWarnings(wsc1)

	t.Logf("Investigating loaded subchart...")
	test.AssertEQ(sc1.GetObjectByIntrinsicID("e0").(*Event).GetTitle(), "Wherever")
	test.AssertEQ(chart.GetObjectByQualifiedID("e2/e0").(*Event).GetTitle(), "Wherever")

	e2e0 := chart.GetObjectByQualifiedID("e2/e0").(*Event)
	test.AssertEQ(e2e0.IsUnresolved(), false)
	test.AssertEQ(e2e0.GetIntrinsicID(), "e0")
	test.AssertEQ(e2e0.GetQualifiedID(), "e2/e0")
	test.AssertEQ(e2e0.GetRelQualifiedID(sc1), "e0")
	test.AssertEQ(e2e0.GetRelQualifiedID(chart), "e2/e0")

	t.Logf("Loading single_annex subchart...")
	sc2, wsc2 := chart.GetObjectByQualifiedID("e3").(*Event).GetSubchart()
	test.PrintAllWarnings(wsc2)

	t.Logf("Investigating loaded subchart...")
	test.AssertEQ(sc2.GetObjectByIntrinsicID("a0").(*Annex).GetTitle(), "Whatever")
	test.AssertEQ(chart.GetObjectByQualifiedID("e3/a0").(*Annex).GetTitle(), "Whatever")

	e3a0 := chart.GetObjectByQualifiedID("e3/a0").(*Annex)
	test.AssertEQ(e3a0.IsUnresolved(), false)
	test.AssertEQ(e3a0.GetIntrinsicID(), "a0")
	test.AssertEQ(e3a0.GetQualifiedID(), "e3/a0")
	test.AssertEQ(e3a0.GetRelQualifiedID(sc2), "a0")
	test.AssertEQ(e3a0.GetRelQualifiedID(chart), "e3/a0")

	t.Logf("End test.")
}

func TestComplexSubchartEmbedding_Chart(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'subchart_embed_complex.chr'...")
	chart, wc, _ := CreateChart("subchart_embed_complex.chr", "")
	test.PrintAllWarnings(wc)

	t.Logf("Loading subchart_embed_simple subchart...")
	sc1, wsc1 := chart.GetObjectByQualifiedID("e0").(*Event).GetSubchart()
	ssc1, wssc1 := chart.GetObjectByQualifiedID("e0/e2").(*Event).GetSubchart()
	ssc2, wssc2 := chart.GetObjectByQualifiedID("e0/e3").(*Event).GetSubchart()
	test.PrintAllWarnings(wsc1)
	test.PrintAllWarnings(wssc1)
	test.PrintAllWarnings(wssc2)

	t.Logf("Investigating loaded subchart...")
	test.AssertEQ(ssc1.GetObjectByIntrinsicID("e0").(*Event).GetTitle(), "Wherever")
	test.AssertEQ(sc1.GetObjectByQualifiedID("e2/e0").(*Event).GetTitle(), "Wherever")
	test.AssertEQ(chart.GetObjectByQualifiedID("e0/e2/e0").(*Event).GetTitle(), "Wherever")

	e0e2e0 := chart.GetObjectByQualifiedID("e0/e2/e0").(*Event)
	test.AssertEQ(e0e2e0.IsUnresolved(), false) 
	test.AssertEQ(e0e2e0.GetIntrinsicID(), "e0")
	test.AssertEQ(e0e2e0.GetQualifiedID(), "e0/e2/e0")
	test.AssertEQ(e0e2e0.GetRelQualifiedID(ssc1), "e0")
	test.AssertEQ(e0e2e0.GetRelQualifiedID(sc1), "e2/e0")
	test.AssertEQ(e0e2e0.GetRelQualifiedID(chart), "e0/e2/e0")

	test.AssertEQ(ssc2.GetObjectByIntrinsicID("a0").(*Annex).GetTitle(), "Whatever")
	test.AssertEQ(sc1.GetObjectByQualifiedID("e3/a0").(*Annex).GetTitle(), "Whatever")
	test.AssertEQ(chart.GetObjectByQualifiedID("e0/e3/a0").(*Annex).GetTitle(), "Whatever")

	e0e3a0 := chart.GetObjectByQualifiedID("e0/e3/a0").(*Annex)
	test.AssertEQ(e0e3a0.IsUnresolved(), false) 
	test.AssertEQ(e0e3a0.GetIntrinsicID(), "a0")
	test.AssertEQ(e0e3a0.GetQualifiedID(), "e0/e3/a0")
	test.AssertEQ(e0e3a0.GetRelQualifiedID(ssc2), "a0")
	test.AssertEQ(e0e3a0.GetRelQualifiedID(sc1), "e3/a0")
	test.AssertEQ(e0e3a0.GetRelQualifiedID(chart), "e0/e3/a0")

	test.AssertEQ(chart.GetObjectByIntrinsicID("a0").(*Annex).AttachTo.Get()[0].IsUnresolved(), false)
	test.AssertEQ(chart.GetObjectByIntrinsicID("a0").(*Annex).AttachTo.Get()[0].(*Event).GetTitle(), "Dummy1")
	
	t.Logf("Loading linked_objs subchart...")
	sc2, wsc2 := chart.GetObjectByQualifiedID("e1").(*Event).GetSubchart()
	test.PrintAllWarnings(wsc1)

	t.Logf("Investigating loaded subchart...")
	test.AssertWarnContains(wsc2, "Event1.*dangling 'ContinuedFrom'")
	test.AssertEQ(len(sc2.GetObjectByIntrinsicID("e0").(*Event).ContinuedFrom.Get()), 1)
	test.AssertEQ(sc2.GetObjectByIntrinsicID("e0").(*Event).ContinuedFrom.Get()[0].GetTitle(), "Event1")
	test.AssertEQ(len(sc2.GetObjectByQualifiedID("e1").(*Event).ContinuedTo.Get()), 1)
	test.AssertEQ(sc2.GetObjectByQualifiedID("e1").(*Event).ContinuedTo.Get()[0].GetTitle(), "Event0")
	test.AssertEQ(len(sc2.GetObjectByQualifiedID("e0").(*Event).Attached.Get()), 1)
	test.AssertEQ(sc2.GetObjectByQualifiedID("e0").(*Event).Attached.Get()[0].GetTitle(), "Annex0")
	test.AssertEQ(len(chart.GetObjectByQualifiedID("e1/e0").(*Event).ExtraNote.Get()), 1)
	test.AssertEQ(chart.GetObjectByQualifiedID("e1/e0").(*Event).ExtraNote.Get()[0].GetTitle(), "Annex1")
	test.AssertEQ(len(chart.GetObjectByQualifiedID("e1/a0").(*Annex).AttachTo.Get()), 1)
	test.AssertEQ(chart.GetObjectByQualifiedID("e1/a0").(*Annex).AttachTo.Get()[0].(*Event).GetTitle(), "Event0")
	test.AssertEQ(len(chart.GetObjectByQualifiedID("e1/a1").(*Annex).ExtraNoteOf.Get()), 2)
	test.AssertEQ(chart.GetObjectByQualifiedID("e1/a1").(*Annex).ExtraNoteOf.Get()[0].(*Event).GetTitle(), "Event0")
	test.AssertEQ(len(chart.GetObjectByQualifiedID("e1/e1").(*Event).ContinuedFrom.Get()), 1)
	test.AssertEQ(sc2.GetObjectByQualifiedID("e1").(*Event).ContinuedFrom.Get()[0].IsUnresolved(), true) 
	test.AssertEQ(sc2.GetObjectByQualifiedID("e1").(*Event).ContinuedFrom.Get()[0].GetQualifiedID(), "e1/e4") 

	nax1 := CreateEmptyAnnex()
	e1e1 := sc2.GetObjectByIntrinsicID("e1").(*Event)
	nax1.SetTitle("New annex")
	chart.AddObject(nax1)

	// Cross-subchart 'forward' refs should be possible.
	// NOTE: 'back' refs are not possible. (i.e., subchart objs refing the main chart objs)
	nax1.AttachTo.Link(e1e1, true)
	
	test.AssertEQ(len(nax1.AttachTo.Get()), 1)
	test.AssertEQ(nax1.AttachTo.Get()[0].(*Event).GetTitle(), "Event1")
	test.AssertEQ(len(e1e1.Attached.Get()), 1)
	test.AssertEQ(e1e1.Attached.Get()[0].GetTitle(), "New annex")

	// Unreserving an ID should erase the ref altogether. 
	nax1.AttachTo.Unreserve("e1/e1")

	test.AssertEQ(len(nax1.AttachTo.Get()), 0)
	test.AssertEQ(len(e1e1.Attached.Get()), 0)

	nax1.AttachTo.Link(e1e1, true)

	test.AssertEQ(len(nax1.AttachTo.Get()), 1)
	test.AssertEQ(len(e1e1.Attached.Get()), 1)

	// Removing an object 'unresolve' refs, not 'unreserve' them.
	chart.RemoveObject(nax1)

	test.AssertEQ(len(nax1.AttachTo.Get()), 1)
	test.AssertEQ(len(e1e1.Attached.Get()), 0)

	// Save test. Manually inspect.
	sws, _ := chart.SaveAt("out/TestComplexSubchartEmbedding.chr")
	test.PrintAllWarnings(sws)

	t.Logf("End test.")
}

func TestGetEventsBetween_Chart(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'linked_objs.chr'...")
	chart, wc, _ := CreateChart("linked_objs.chr", "")
	test.PrintAllWarnings(wc)

	t.Logf("Investigating loaded event...")
	nev := CreateEmptyEvent()

	// Setting just one date, while the other date is unknown, makes the other date
	// "floating," meaning the event has only one specific date. 
	nev.SetDate(TimeAt(2026, 1, 11))
	if err := chart.AddObject(nev); err != nil {
		t.Fatal(err)
		return
	}
	test.AssertEQ(nev.GetIntrinsicID(), "e2")

	{
		evs := chart.GetEventsInCategoryBetween("", TimeAt(2026, 1, 8), TimeAt(2026, 1, 14))
		eids := []string{"e0", "e2", "e1"}
		test.AssertEQ(len(evs), len(eids))
		for i, eobj := range evs {
			test.AssertEQ(eobj.GetIntrinsicID(), eids[i])
		}
	}

	{
		evs := chart.GetEventsInCategoryBetween("", TimeAt(2026, 1, 10), TimeAt(2026, 1, 14))
		eids := []string{"e0", "e2", "e1"}
		test.AssertEQ(len(evs), len(eids))
		for i, eobj := range evs {
			test.AssertEQ(eobj.GetIntrinsicID(), eids[i])
		}
	}

	{
		evs := chart.GetEventsInCategoryBetween("", TimeAt(2026, 1, 10), TimeAt(2026, 1, 12, 12))
		eids := []string{"e0", "e2"}
		test.AssertEQ(len(evs), len(eids))
		for i, eobj := range evs {
			test.AssertEQ(eobj.GetIntrinsicID(), eids[i])
		}
	}

	{
		evs := chart.GetEventsInCategoryBetween("", TimeAt(2026, 1, 10, 12), TimeAt(2026, 1, 12, 12))
		eids := []string{"e2"}
		test.AssertEQ(len(evs), len(eids))
		for i, eobj := range evs {
			test.AssertEQ(eobj.GetIntrinsicID(), eids[i])
		}
	}

	// This should be the same as 'UnsetLocalDate' or 'SetDate(UnknownTime)'.
	nev.SetEndDate(UnknownTime)
	test.AssertEQ(nev.GetStartDate().String(), "(unknown)")
	test.AssertEQ(nev.GetEndDate().String(), "(unknown)")

	nev.SetStartDate(TimeAt(2026, 1, 11))
	test.AssertEQ(nev.GetStartDate().String(), "2026-01-11")
	test.AssertEQ(nev.GetEndDate().String(), "(inf)")

	{
		evs := chart.GetEventsInCategoryBetween("", TimeAt(2026, 1, 10, 12), TimeAt(2026, 1, 12, 12))
		test.AssertEQ(len(evs), 0)
	}

	t.Logf("End test.")
}

func TestExport_Chart(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading chart from 'single_event.chr'...")
	fse, _, _ := file.LoadFileFromURI(nil, "./single_event.chr", "")
	cse, _ := createChartFromParsed(fse)
	ese, _ := cse.export()

	t.Logf("Investigating loaded event...")
	test.AssertEQ(fse.Equal(ese), true)

	t.Logf("loading chart from 'linked_objs.chr'...")
	flo1, _, _ := file.LoadFileFromURI(nil, "./linked_objs.chr", "")
	clo1, _ := createChartFromParsed(flo1)
	elo1, _ := clo1.export()

	t.Logf("Investigating loaded event...")
	test.AssertEQ(flo1.Equal(elo1), true)

	t.Logf("loading chart from 'linked_objs_2.chr'...")
	flo2, _, _ := file.LoadFileFromURI(nil, "./linked_objs_2.chr", "")
	clo2, _ := createChartFromParsed(flo2)
	elo2, _ := clo2.export()

	t.Logf("Investigating loaded event...")
	test.AssertEQ(flo2.Equal(elo2), true)

	t.Log("End test.")
}

func TestAssetControl_Chart(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'assets.chr'...")
	chart, wc, _ := CreateChart("assets.chr", "")
	test.PrintAllWarnings(wc)

	t.Logf("Investigating loaded event...")
	test.AssertEQ(chart.cache.IsValid(), false) 
	test.AssertSetEQ(chart.GetAssetPaths(), []string{ "binary.bin", "hello.txt", "single_annex.chr" })
	if bs, err := chart.GetAsset("hello.txt"); err != nil {
		t.Fatal(err)
	} else {
		test.AssertEQ(string(bs), "hello, world")
	}

	if bs, err := chart.GetAsset("binary.bin"); err != nil {
		t.Fatal(err)
	} else {
		test.AssertEQ(string(bs), "\x00\x31\xf8\xe4")
	}
	
	var data []byte

	data = []byte("hello, world!")
	chart.AddAsset("another_hello.txt", data, false)
	test.AssertSetEQ(chart.GetAssetPaths(), []string{ "binary.bin", "hello.txt", "another_hello.txt", "single_annex.chr" })
	if bs, err := chart.GetAsset("another_hello.txt"); err != nil {
		t.Fatal(err)
	} else {
		test.AssertEQ(string(bs), "hello, world!")
	}

	chart.RemoveAsset("hello.txt")
	test.AssertSetEQ(chart.GetAssetPaths(), []string{ "binary.bin", "another_hello.txt", "single_annex.chr" })
	{
		_, err := chart.GetAsset("hello.txt")
		test.AssertEQ(err.Error(), "Cannot find asset")
	}

	chart.RemoveAsset("hello.txt")
	t.Log(chart.GetAssetPaths())
	test.AssertSetEQ(chart.GetAssetPaths(), []string{ "binary.bin", "another_hello.txt", "single_annex.chr" })
	{
		_, err := chart.GetAsset("hello.txt")
		test.AssertEQ(err.Error(), "Cannot find asset")
	}
	
	data = []byte("I returned!")
	chart.AddAsset("hello.txt", data, false)
	test.AssertSetEQ(chart.GetAssetPaths(), []string{ "binary.bin", "hello.txt", "another_hello.txt", "single_annex.chr" })
	if bs, err := chart.GetAsset("hello.txt"); err != nil {
		t.Fatal(err)
	} else {
		test.AssertEQ(string(bs), "I returned!")
	}

	chart.RemoveAsset("another_hello.txt")
	test.AssertSetEQ(chart.GetAssetPaths(), []string{ "binary.bin", "hello.txt", "single_annex.chr" })
	{
		_, err := chart.GetAsset("another_hello.txt")
		test.AssertEQ(err.Error(), "Cannot find asset")
	}
	
	data = []byte("Me too!")
	chart.AddAsset("another_hello.txt", data, false)
	test.AssertSetEQ(chart.GetAssetPaths(), []string{ "binary.bin", "hello.txt", "another_hello.txt", "single_annex.chr" })
	if bs, err := chart.GetAsset("another_hello.txt"); err != nil {
		t.Fatal(err)
	} else {
		test.AssertEQ(string(bs), "Me too!")
	}

	chart.RemoveAsset("nonexistent")
	test.AssertSetEQ(chart.GetAssetPaths(), []string{ "binary.bin", "hello.txt", "another_hello.txt", "single_annex.chr" })

	chart.AddAssetByURI("hahaha.txt", "./hahaha.txt", false)
	test.AssertSetEQ(chart.GetAssetPaths(), []string{ "hahaha.txt", "binary.bin", "hello.txt", "another_hello.txt", "single_annex.chr" })
	if bs, err := chart.GetAsset("hahaha.txt"); err != nil {
		t.Fatal(err)
	} else {
		test.AssertEQ(string(bs), "hahaha")
	}

	data = []byte("Overwritten")
	chart.AddAsset("hahaha.txt", data, true)
	test.AssertSetEQ(chart.GetAssetPaths(), []string{ "hahaha.txt", "binary.bin", "hello.txt", "another_hello.txt", "single_annex.chr" })
	if bs, err := chart.GetAsset("hahaha.txt"); err != nil {
		t.Fatal(err)
	} else {
		test.AssertEQ(string(bs), "Overwritten")
	}

	data = []byte("Not overwritten")
	chart.AddAsset("hahaha.txt", data, false)
	test.AssertSetEQ(chart.GetAssetPaths(), []string{ "hahaha.txt", "binary.bin", "hello.txt", "another_hello.txt", "single_annex.chr" })
	if bs, err := chart.GetAsset("hahaha.txt"); err != nil {
		t.Fatal(err)
	} else {
		test.AssertEQ(string(bs), "Overwritten")
	}

	achart, awarn, aerr := file.LoadFileFromURI(chart.GetAssetOSFile, "single_annex.chr", "")
	test.PrintAllWarnings(awarn)
	if aerr != nil {
		t.Fatal(aerr)
	}
	test.AssertEQ(achart.Annex[0].Title, "Whatever")
	test.AssertEQ(achart.Annex[0].Data, "hello, world")
	test.AssertEQ(*achart.Annex[0].CreateDate.Year, 2026)

	chart.AddAssetByURI("subdir1/subdir2/hahaha.txt", "./hahaha.txt", false)
	test.AssertSetEQ(chart.GetAssetPaths(), []string{ "subdir1/subdir2/hahaha.txt", "hahaha.txt", "binary.bin", "hello.txt", "another_hello.txt", "single_annex.chr" })
	if bs, err := chart.GetAsset("subdir1/subdir2/hahaha.txt"); err != nil {
		t.Fatal(err)
	} else {
		test.AssertEQ(string(bs), "hahaha")
	}

	chart.RemoveAsset("subdir1/subdir2/hahaha.txt")
	test.AssertSetEQ(chart.GetAssetPaths(), []string{ "hahaha.txt", "binary.bin", "hello.txt", "another_hello.txt", "single_annex.chr" })
	{
		_, err := chart.GetAsset("subdir1/subdir2/hahaha.txt")
		test.AssertEQ(err.Error(), "Cannot find asset")
	}
	
	// Save test. Manually inspect.
	nev := CreateEmptyEvent()
	nev.SetEmbedChartLink("single_annex.chr")
	if err := chart.AddObject(nev); err != nil {
		t.Fatal(err)
		return
	}
	ec, scw := nev.GetSubchart()
	test.PrintAllWarnings(scw)
	ecws, _ := ec.SaveAt("out/single_annex_embedded.chr")
	test.PrintAllWarnings(ecws)

	sws, _ := chart.SaveAt("out/TestAssetControl.chr")
	test.PrintAllWarnings(sws)

	// Close chart.
	chart.Close()
	test.AssertEQ(chart.cache.IsValid(), false)

	t.Log("End test.")
}	

func TestSave_Chart(t *testing.T) {
	test.Initialize(t, "assets")

	{
		t.Logf("Loading and saving 'single_event.chr'...")
		cse, wse1, _ := CreateChart("single_event.chr", "")
		wse2, _ := cse.SaveAt("out/single_event.chr")

		test.PrintAllWarnings(wse1)
		test.PrintAllWarnings(wse2)
	}
	{
		t.Logf("Loading and saving 'single_annex.chr'...")
		cse, wse1, _ := CreateChart("single_annex.chr", "")
		wse2, _ := cse.SaveAt("out/single_annex.chr")

		test.PrintAllWarnings(wse1)
		test.PrintAllWarnings(wse2)
	}
	{
		t.Logf("Loading and saving 'single_import.chr'...")
		cse, wse1, _ := CreateChart("single_import.chr", "")
		wse2, _ := cse.SaveAt("out/single_import.chr")

		test.PrintAllWarnings(wse1)
		test.PrintAllWarnings(wse2)
	}
	{
		t.Logf("Loading and saving 'linked_objs_2.chr'...")
		cse, wse1, _ := CreateChart("linked_objs_2.chr", "")
		wse2, _ := cse.SaveAt("out/linked_objs_2.chr")

		test.PrintAllWarnings(wse1)
		test.PrintAllWarnings(wse2)
	}
	{
		t.Logf("Loading and saving 'times.chr'...")
		cse, wse1, _ := CreateChart("times.chr", "")
		wse2, _ := cse.SaveAt("out/times.chr")

		test.PrintAllWarnings(wse1)
		test.PrintAllWarnings(wse2)
	}
	{
		t.Logf("Loading and saving 'notes.chr'...")
		cse, wse1, _ := CreateChart("notes.chr", "")
		wse2, _ := cse.SaveAt("out/notes.chr")

		test.PrintAllWarnings(wse1)
		test.PrintAllWarnings(wse2)
	}

	t.Log("End test.")
}

func TestIndirectAnnexFromAsset_Chart(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'indirect_annex_2.chr'...")
	chart, wc, _ := CreateChart("indirect_annex_2.chr", "")
	test.PrintAllWarnings(wc)

	t.Log(chart.GetAssetPaths())

	t.Logf("Loading annex...")
	a0 := chart.GetObjectByQualifiedID("a0").(*Annex)

	t.Logf("Investigating loaded annex...")
	r0, e0 := a0.GetRawData()
	if e0 != nil {
		t.Fatal(e0)
		return
	}
	_ = r0

	t.Log("End test.")
}

func TestEncrypt_Chart(t *testing.T) {
	test.Initialize(t, "assets")

	// TODO: automate this test.
	{
		t.Logf("Loading 'single_event.chr'...")
		chart, _, _ := CreateChart("./single_event.chr", "")
		test.AssertEQ(chart.GetPassword(), "")

		chart.SetPassword("passwd1234")
		test.AssertEQ(chart.GetPassword(), "passwd1234")
		test.AssertEQ(chart.GetOrgPassword(), "")
		test.AssertEQ(chart.HasChangedPassword(), true)

		t.Logf("Saving...")
		ws, err := chart.SaveAt("./out/single_event.chr")
		test.PrintAllWarnings(ws)
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		t.Logf("Loading 'out/single_event.chr'...")
		chart, ws, err := CreateChart("./out/single_event.chr", "passwd1234")
		test.PrintAllWarnings(ws)
		test.AssertEQ(chart.GetPassword(), "passwd1234")

		chart.SetPassword("hackyhacker")
		test.AssertEQ(chart.GetPassword(), "hackyhacker")
		test.AssertEQ(chart.GetOrgPassword(), "passwd1234")
		test.AssertEQ(chart.HasChangedPassword(), true)

		t.Logf("Saving...")
		ws, err = chart.SaveAt("./out/single_event_p2.chr")
		test.PrintAllWarnings(ws)
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		t.Logf("Loading 'out/single_event_p2.chr' with a wrong password...")
		_, ws, err := CreateChart("./out/single_event_p2.chr", "wrong")
		test.PrintAllWarnings(ws)
		test.AssertEQ(err, ErrPassword)
	}

	t.Log("End test.")
}

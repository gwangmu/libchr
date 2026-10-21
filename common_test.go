package libltc 

import (
	"testing"
	"github.com/gwangmu/libltc/internal/file"
	"github.com/gwangmu/libltc/internal/test"
)

func TestNotes_Common(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'notes.ltc'...")
	file, _, err := file.LoadFromURI[file.File]("notes.ltc")
	if err != nil {
		t.Fatal(err)
		return
	}

	t.Logf("Loading the note '%s'...", *file.Event[0].Title)
	n0, w0 := CreateNoteFromString(file.Event[0].Note)
	test.PrintAllWarnings(w0)

	t.Log("Investigating loaded file...")
	test.AssertEQ(n0.Title, "")
	test.AssertEQ(len(n0.Snippets), 2)
	test.AssertEQ(n0.Snippets[0].Time.String(), "(unknown)")
	test.AssertEQ(n0.Snippets[0].Text, "aaa")
	test.AssertEQ(n0.Snippets[1].Time.String(), "2026-09-01 00:01:02 (UTC)")
	test.AssertEQ(n0.Snippets[1].Text, "bbb\nccc")

	t.Logf("Loading the note '%s'...", *file.Event[1].Title)
	n1, w1 := CreateNoteFromString(file.Event[1].Note)
	test.PrintAllWarnings(w1)

	t.Log("Investigating loaded file...")
	test.AssertEQ(n1.Title, "")
	test.AssertEQ(len(n1.Snippets), 2)
	test.AssertEQ(n1.Snippets[0].Time.String(), "2026-09-01 00:01:02 (UTC)")
	test.AssertEQ(n1.Snippets[0].Text, "aaa")
	test.AssertEQ(n1.Snippets[1].Time.String(), "2026-09-02 03:04:05 (UTC)")
	test.AssertEQ(n1.Snippets[1].Text, "bbb\nccc")

	t.Logf("Loading the note '%s'...", *file.Event[2].Title)
	n2, w2 := CreateNoteFromString(file.Event[2].Note)
	test.PrintAllWarnings(w2)

	t.Log("Investigating loaded file...")
	test.AssertEQ(n2.Title, "")
	test.AssertEQ(len(n2.Snippets), 2)
	test.AssertEQ(n2.Snippets[0].Time.String(), "(unknown)")
	test.AssertEQ(n2.Snippets[0].Text, "aaa")
	test.AssertEQ(n2.Snippets[1].Time.String(), "2026-09-02 11:22:33 (UTC)")
	test.AssertEQ(n2.Snippets[1].Text, "bbb\nccc")

	t.Logf("Loading the note '%s'...", *file.Event[3].Title)
	n3, w3 := CreateNoteFromString(file.Event[3].Note)
	test.PrintAllWarnings(w3)

	t.Log("Investigating loaded file...")
	test.AssertEQ(n3.Title, "")
	test.AssertEQ(len(n3.Snippets), 8)
	test.AssertEQ(n3.Snippets[0].Time.String(), "(unknown)")
	test.AssertEQ(n3.Snippets[0].Text, "aaa")
	test.AssertEQ(n3.Snippets[1].Time.String(), "2026-09-02 11:22:33 (UTC)")
	test.AssertEQ(n3.Snippets[1].Text, "bbb\nccc")
	test.AssertEQ(n3.Snippets[2].Time.String(), "2026-09-02 11:22:00")
	test.AssertEQ(n3.Snippets[2].Text, "ddd\neee")
	test.AssertEQ(n3.Snippets[3].Time.String(), "2026-09-02 (UTC)")
	test.AssertEQ(n3.Snippets[3].Text, "fff\nggg")
	test.AssertEQ(n3.Snippets[4].Time.String(), "2026-09-02")
	test.AssertEQ(n3.Snippets[4].Text, "hhh\niii")
	test.AssertEQ(n3.Snippets[5].Time.String(), "2026-09-??")
	test.AssertEQ(n3.Snippets[5].Text, "jjj\nkkk")
	test.AssertEQ(n3.Snippets[6].Time.String(), "2026-09-??")
	test.AssertEQ(n3.Snippets[6].Text, "lll\nmmm")
	test.AssertEQ(n3.Snippets[7].Time.String(), "(unknown)")
	test.AssertEQ(n3.Snippets[7].Text, "nnn\nooo")

	t.Logf("Loading the note '%s'...", *file.Event[4].Title)
	n4, w4 := CreateNoteFromString(file.Event[4].Note)
	test.PrintAllWarnings(w4)

	t.Log("Investigating loaded file...")
	test.AssertEQ(n4.Title, "whatever")
	test.AssertEQ(len(n4.Snippets), 2)
	test.AssertEQ(n4.Snippets[0].Time.String(), "2026-09-01 00:01:02 (UTC)")
	test.AssertEQ(n4.Snippets[0].Text, "aaa")
	test.AssertEQ(n4.Snippets[1].Time.String(), "2026-09-01 00:01:02 (UTC)")
	test.AssertEQ(n4.Snippets[1].Text, "bbb\nccc")

	t.Logf("Loading the note '%s'...", *file.Event[5].Title)
	n5, w5 := CreateNoteFromString(file.Event[5].Note)
	test.PrintAllWarnings(w5)

	t.Log("Investigating loaded file...")
	test.AssertEQ(n5.Title, "")
	test.AssertEQ(len(n5.Snippets), 3)
	test.AssertEQ(n5.Snippets[0].Time.String(), "2026-09-01 00:01:02 (CET)")
	test.AssertEQ(n5.Snippets[0].Text, "aaa")
	test.AssertEQ(n5.Snippets[1].Time.String(), "2026-09-01 (Asia/Seoul)")
	test.AssertEQ(n5.Snippets[1].Text, "aaa")
	test.AssertEQ(n5.Snippets[2].Time.String(), "2026-09-01 00:01:02")
	test.AssertEQ(n5.Snippets[2].Text, "bbb\nccc")

	t.Log("End test.")
}

func TestTimes_Common(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'times.ltc'...")
	file, _, err := file.LoadFromURI[file.File]("times.ltc")
	if err != nil {
		t.Fatal(err)
		return
	}

	t.Logf("Loading the note '%s'...", *file.Event[0].Title)
	t0s := createTimeFromParsed(file.Event[0].StartDate, TUK_Start)
	t0e := createTimeFromParsed(file.Event[0].EndDate, TUK_End)

	t.Log("Investigating loaded file...")
	test.AssertEQ(t0s.String(), "1991-03-29 01:02:03 (UTC)")
	test.AssertEQ(t0e.String(), "1991-03-29 01:02:03 (CET)")
	test.AssertEQ(t0s.IsUnknown(), false)
	test.AssertEQ(t0e.IsUnknown(), false)
	test.AssertEQ(t0s.IsAmbiguous(), false)
	test.AssertEQ(t0e.IsAmbiguous(), false)
	test.AssertEQ(t0e.IsAfter(t0s), true)

	t.Logf("Loading the note '%s'...", *file.Event[1].Title)
	t1s := createTimeFromParsed(file.Event[1].StartDate, TUK_Start)
	t1e := createTimeFromParsed(file.Event[1].EndDate, TUK_End)

	t.Log("Investigating loaded file...")
	test.AssertEQ(t1s.String(), "1991-03-29 01:__:__")
	test.AssertEQ(t1e.String(), "1991-03-29 01:**:**")
	test.AssertEQ(t1s.IsUnknown(), false)
	test.AssertEQ(t1e.IsUnknown(), false)
	test.AssertEQ(t1s.IsAmbiguous(), false)
	test.AssertEQ(t1e.IsAmbiguous(), false)
	test.AssertEQ(t1e.IsAfter(t1s), true)

	t.Logf("Loading the note '%s'...", *file.Event[2].Title)
	t2s := createTimeFromParsed(file.Event[2].StartDate, TUK_Start)
	t2e := createTimeFromParsed(file.Event[2].EndDate, TUK_End)

	t.Log("Investigating loaded file...")
	test.AssertEQ(t2s.String(), "1991-__-__")
	test.AssertEQ(t2e.String(), "????-??-04")
	test.AssertEQ(t2s.IsUnknown(), false)
	test.AssertEQ(t2e.IsUnknown(), false)
	test.AssertEQ(t2s.IsAmbiguous(), true)
	test.AssertEQ(t2e.IsAmbiguous(), true)

	t.Logf("Loading the note '%s'...", *file.Event[3].Title)
	t3s := createTimeFromParsed(file.Event[3].StartDate, TUK_Start)
	t3e := createTimeFromParsed(file.Event[3].EndDate, TUK_End)

	t.Log("Investigating loaded file...")
	test.AssertEQ(t3s.String(), "(unknown)")
	test.AssertEQ(t3e.String(), "1991-03-29 01:02:**")
	test.AssertEQ(t3s.IsUnknown(), true)
	test.AssertEQ(t3e.IsUnknown(), false)
	test.AssertEQ(t3s.IsAmbiguous(), true)
	test.AssertEQ(t3e.IsAmbiguous(), false)
	test.AssertEQ(t3s.IsInfinitePast(), false)
	test.AssertEQ(t3e.IsAfter(t3s), false)

	t.Logf("Loading the note '%s'...", *file.Event[4].Title)
	t4s := createTimeFromParsed(file.Event[4].StartDate, TUK_Start)
	t4e := createTimeFromParsed(file.Event[4].EndDate, TUK_End)

	t.Log("Investigating loaded file...")
	test.AssertEQ(t4s.String(), "1991-03-29 01:02:__")
	test.AssertEQ(t4e.String(), "(unknown)")
	test.AssertEQ(t4s.IsUnknown(), false)
	test.AssertEQ(t4e.IsUnknown(), true)
	test.AssertEQ(t4s.IsAmbiguous(), false)
	test.AssertEQ(t4e.IsAmbiguous(), true)
	test.AssertEQ(t4e.IsInfiniteFuture(), false)
	test.AssertEQ(t4e.IsAfter(t4s), false)

	t.Logf("Loading the note '%s'...", *file.Event[5].Title)
	t5s := createTimeFromParsed(file.Event[5].StartDate, TUK_Start)
	t5e := createTimeFromParsed(file.Event[5].EndDate, TUK_End)

	t.Log("Investigating loaded file...")
	test.AssertEQ(t5s.String(), "1991-13-40")
	test.AssertEQ(t5e.String(), "1991-12-10")
	test.AssertEQ(t5s.IsUnknown(), false)
	test.AssertEQ(t5e.IsUnknown(), false)
	test.AssertEQ(t5s.IsAmbiguous(), false)
	test.AssertEQ(t5e.IsAmbiguous(), false)
	test.AssertEQ(t5s.IsAfter(t5e), true)

	t.Log("End test.")
}

func TestTimeComparison_Common(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'times.ltc'...")
	file, _, err := file.LoadFromURI[file.File]("times.ltc")
	if err != nil {
		t.Fatal(err)
		return
	}

	t.Logf("Loading times...")
	te0s := createTimeFromParsed(file.Event[0].StartDate, TUK_Start)
	te0e := createTimeFromParsed(file.Event[0].EndDate, TUK_End)
	te1s := createTimeFromParsed(file.Event[1].StartDate, TUK_Start)
	te1e := createTimeFromParsed(file.Event[1].EndDate, TUK_End)
	te2s := createTimeFromParsed(file.Event[2].StartDate, TUK_Start)
	te2e := createTimeFromParsed(file.Event[2].EndDate, TUK_End)
	te6s := createTimeFromParsed(file.Event[6].StartDate, TUK_Start)
	te7e := createTimeFromParsed(file.Event[7].EndDate, TUK_Start)
	ta0c := createTimeFromParsed(file.Annex[0].CreateDate, TUK_General)
	ta1c := createTimeFromParsed(file.Annex[1].CreateDate, TUK_General)

	t.Log("Dumping loaded times...")
	t.Log("te0s: " + te0s.Summary())
	t.Log("te0e: " + te0e.Summary())
	t.Log("te1s: " + te1s.Summary())
	t.Log("te1e: " + te1e.Summary())
	t.Log("te2s: " + te2s.Summary())
	t.Log("te2e: " + te2e.Summary())
	t.Log("te6s: " + te6s.Summary())
	t.Log("te7e: " + te7e.Summary())
	t.Log("ta0c: " + ta0c.Summary())
	t.Log("ta1c: " + ta0c.Summary())

	t.Log("Comparing loaded times...")
	test.AssertEQ(te0s.IsAfter(te0e), false)
	test.AssertEQ(te0s.IsAfter(te1s), true)
	test.AssertEQ(te0s.IsAfter(te1e), false)
	test.AssertEQ(te0e.IsAfter(te1e), true)

	te2e.usage = TUK_Amount
	test.AssertEQ(te2s.Add(te2e).Summary(), "1991-01-05 __:__:__.___")
	test.AssertEQ(te6s.Add(te2e).Summary(), "????-03-04 04:__:__.___")
	test.AssertEQ(te1e.Add(TimeAmount(0, 15)).Summary(), "1992-06-29 01:**:**.***")
	test.AssertEQ(te1s.Add(TimeAmount(0, 2, 3)).Summary(), "1991-06-01 01:__:__.___")

	te7e.usage = TUK_Amount
	test.AssertEQ(te2e.Add(te7e).String(), "1M 3d")
	test.AssertEQ(TimeAmount(0, 0, -10).Add(TimeAmount(0, 0, 40)).String(), "1M")
	test.AssertEQ(TimeAmount(0, 0, -10).Add(TimeAmount(0, 0, -52)).String(), "-2M -2d")
	test.AssertEQ(TimeAmount(0, 0, 359).Add(TimeAmount(0, 0, 2)).String(), "12M 1d")
	test.AssertEQ(TimeAmount(0, 0, 359).Add(TimeAmount(0, 0, 5)).String(), "12M 4d")
	test.AssertEQ(TimeAmount(0, 2, 299).Add(TimeAmount(0, 0, 6)).String(), "1y")
	test.AssertEQ(te1s.Add(TimeAmount(0, 2, 28).Negate()).Summary(), "1991-01-01 01:__:__.___")
	test.AssertEQ(te1s.Add(TimeAmount(0, -3, 3)).Summary(), "1991-01-01 01:__:__.___")
	test.AssertEQ(te1s.Add(TimeAmount(0, 0, 38).Add(TimeAmount(0, 0, 50)).Negate()).Summary(), "1991-01-01 01:__:__.___")

	ta1c.usage = TUK_Amount
	test.AssertEQ(ta1c.Add(ta1c).String(), "8d")

	test.AssertEQ(te1e.Sub(te1s).String(), "1h")
	test.AssertEQ(te0e.Sub(te0e).String(), "0s")
	test.AssertEQ(te0s.Sub(te1s).String(), "2m 3s")
	test.AssertEQ(te0e.Sub(te0s).String(), "2h 0m 1s")

	t.Log("End test.")
}

func TestExportNote_Common(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'notes.ltc'...")
	file, _, err := file.LoadFromURI[file.File]("notes.ltc")
	if err != nil {
		t.Fatal(err)
		return
	}

	t.Logf("Loading the note '%s'...", *file.Event[0].Title)
	n0, w0 := CreateNoteFromString(file.Event[0].Note)
	n1, w1 := CreateNoteFromString(file.Event[1].Note)
	n2, w2 := CreateNoteFromString(file.Event[2].Note)
	n3, w3 := CreateNoteFromString(file.Event[3].Note)
	n4, w4 := CreateNoteFromString(file.Event[4].Note)
	n5, w5 := CreateNoteFromString(file.Event[5].Note)
	test.PrintAllWarnings(w0)
	test.PrintAllWarnings(w1)
	test.PrintAllWarnings(w2)
	test.PrintAllWarnings(w3)
	test.PrintAllWarnings(w4)
	test.PrintAllWarnings(w5)

	t.Log("Comparing to exports...")
	ns0 := n0.String()
	ns1 := n1.String()
	ns2 := n2.String()
	ns3 := n3.String()
	ns4 := n4.String()
	ns5 := n5.String()
	test.AssertMultilineEQ(ns0, string(file.Event[0].Note))
	test.AssertMultilineEQ(ns1, string(file.Event[1].Note))
	test.AssertNotContains(ns2, "<!-- Edit: -->")
	test.AssertContains(ns3, "<!-- Edit: 2026-09-?? -->")
	test.AssertContains(ns3, "<!-- Edit: -->")
	test.AssertMultilineEQ(ns4, string(file.Event[4].Note))
	test.AssertContains(ns5, "<!-- Edit: 2026-09-01 (Asia/Seoul) -->")
	test.AssertContains(ns5, "<!-- Edit: 2026-09-01 00:01:02 -->")

	t.Log("End test.")
}

func TestExportTime_Common(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'times.ltc'...")
	file, _, err := file.LoadFromURI[file.File]("times.ltc")
	if err != nil {
		t.Fatal(err)
		return
	}

	t.Logf("Loading (and re-exporting) times...")
	fte0s := *file.Event[0].StartDate
	ete0s, _ := createTimeFromParsed(&fte0s, TUK_Start).export()
	fte0e := *file.Event[0].EndDate
	ete0e, _ := createTimeFromParsed(&fte0e, TUK_End).export()
	fte1s := *file.Event[1].StartDate
	ete1s, _ := createTimeFromParsed(&fte1s, TUK_Start).export()
	fte1e := *file.Event[1].EndDate
	ete1e, _ := createTimeFromParsed(&fte1e, TUK_End).export()
	fte2s := *file.Event[2].StartDate
	ete2s, _ := createTimeFromParsed(&fte2s, TUK_Start).export()
	fte2e := *file.Event[2].EndDate
	ete2e, _ := createTimeFromParsed(&fte2e, TUK_End).export()
	fte3s := *file.Event[3].StartDate
	ete3s, _ := createTimeFromParsed(&fte3s, TUK_Start).export()
	fte4e := *file.Event[4].EndDate
	ete4e, _ := createTimeFromParsed(&fte4e, TUK_End).export()
	fta1c := *file.Annex[1].CreateDate
	eta1c, _ := createTimeFromParsed(&fta1c, TUK_General).export()
	fta2c := *file.Annex[2].CreateDate
	eta2c, _ := createTimeFromParsed(&fta2c, TUK_General).export()
	fta3c := *file.Annex[3].CreateDate
	eta3c, _ := createTimeFromParsed(&fta3c, TUK_General).export()

	t.Log("Comparing to exports...")
	test.AssertEQ(ete0s.Summary(), fte0s.Summary()) 
	test.AssertEQ(ete0e.Summary(), fte0e.Summary()) 
	test.AssertEQ(ete1s.Summary(), fte1s.Summary()) 
	test.AssertEQ(ete1e.Summary(), fte1e.Summary()) 
	test.AssertEQ(ete2s.Summary(), fte2s.Summary()) 
	test.AssertEQ(ete2e.Summary(), fte2e.Summary()) 
	test.AssertEQ(ete3s.Summary(), fte3s.Summary()) 
	test.AssertEQ(ete4e.Summary(), fte4e.Summary()) 
	test.AssertEQ(eta1c.Summary(), fta1c.Summary()) 
	test.AssertEQ(eta2c.Summary(), fta2c.Summary()) 
	test.AssertEQ(eta3c.Summary(), fta3c.Summary()) 

	t.Log("End test.")
}

func TestSaveSubject_Common(t *testing.T) {
	test.Initialize(t, "assets")

	{
		t.Logf("Loading 'single_event.ltc'...")
		fse, _, _ := file.LoadFromURI[file.File]("single_event.ltc")

		t.Logf("Saving...")
		sses, wses, _ := file.SaveToString(fse)
		test.PrintAllWarnings(wses)
		t.Log(sses)

		file.SaveToURI("out/single_event.ltc", fse)
	}
	{
		t.Logf("Loading 'single_annex.ltc'...")
		fse, _, _ := file.LoadFromURI[file.File]("single_annex.ltc")

		t.Logf("Saving...")
		sses, wses, _ := file.SaveToString(fse)
		test.PrintAllWarnings(wses)
		t.Log(sses)

		file.SaveToURI("out/single_annex.ltc", fse)
	}
	{
		t.Logf("Loading 'single_import.ltc'...")
		fse, _, _ := file.LoadFromURI[file.File]("single_import.ltc")

		t.Logf("Saving...")
		sses, wses, _ := file.SaveToString(fse)
		test.PrintAllWarnings(wses)
		t.Log(sses)

		file.SaveToURI("out/single_import.ltc", fse)
	}
	{
		t.Logf("Loading 'linked_objs_2.ltc'...")
		fse, _, _ := file.LoadFromURI[file.File]("linked_objs_2.ltc")

		t.Logf("Saving...")
		sses, wses, _ := file.SaveToString(fse)
		test.PrintAllWarnings(wses)
		t.Log(sses)

		file.SaveToURI("out/linked_objs_2.ltc", fse)
	}
	{
		t.Logf("Loading 'times.ltc'...")
		fse, _, _ := file.LoadFromURI[file.File]("times.ltc")

		t.Logf("Saving...")
		sses, wses, _ := file.SaveToString(fse)
		test.PrintAllWarnings(wses)
		t.Log(sses)

		file.SaveToURI("out/times.ltc", fse)
	}
	{
		t.Logf("Loading 'notes.ltc'...")
		fse, _, _ := file.LoadFromURI[file.File]("notes.ltc")

		t.Logf("Saving...")
		sses, wses, _ := file.SaveToString(fse)
		test.PrintAllWarnings(wses)
		t.Log(sses)

		file.SaveToURI("out/notes.ltc", fse)
	}

	t.Log("End test.")
}

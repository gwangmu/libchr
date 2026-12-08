package file

import (
	"os"
	"slices"
	"strconv"
	"testing"
	"github.com/gwangmu/libchr/internal/test"
)

func TestSingleEvent_File(t *testing.T) {
	test.Initialize(t, "../../assets")

	t.Log("Loading 'single_event.chr'...")
	file, warns, err := LoadFileFromURI(nil, "./single_event.chr", "")
	if err != nil {
		t.Fatal(err)
		return
	} else {
		test.PrintAllWarnings(warns)
	}

	t.Log("Investigating loaded file...")
	test.AssertEQ(file.Header.Version, "26.09.1")
	test.AssertEQ(file.Header.CalendarSystem, "Gregorian")
	test.AssertEQ(file.Subject.Name.Summary(), "Gwangmu Lee (Nickname:Lee)")

	test.AssertEQ(len(file.Event), 1)
	test.AssertEQ(file.Event[0].ID, "e0")
	test.AssertEQ(len(file.Event[0].Attrs), 5)
	test.AssertEQ(file.Event[0].Attrs[0], "Attr2")
	test.AssertEQ(*file.Event[0].StartDate.Year, 1991)
	test.AssertEQ(*file.Event[0].StartDate.Month, 3)
	test.AssertEQ(*file.Event[0].StartDate.Day, 29)
	test.AssertEQ(file.Event[0].StartDate.Attrs[0], "Attr0")
	test.AssertEQ(file.Event[0].EndDate.Attrs[0], "Attr1")
	test.AssertEQ(file.Event[0].EndDate.Day, nil)

	t.Log("End test.")
}

func TestSimpleEmbedEvent_File(t *testing.T) {
	test.Initialize(t, "../../assets")

	t.Log("Loading 'simple_embed_event.chr'...")
	file, warns, err := LoadFileFromURI(nil, "./simple_embed_event.chr", "")
	if err != nil {
		t.Fatal(err)
		return
	} else {
		test.PrintAllWarnings(warns)
	}
	slices.SortFunc(file.Event, func (ea, eb Event) int {
		aid, _ := strconv.Atoi(ea.ID[1:])
		bid, _ := strconv.Atoi(eb.ID[1:])
		return aid - bid
	})

	t.Log("Investigating loaded file...")
	test.AssertEQ(len(file.Event), 2)
	test.AssertEQ(file.Event[1].ID, "e1")
	test.AssertEQ(*file.Event[1].EmbedEvent, "./simple_embed_event.chr?id=e0")

	t.Log("Loading embedded event manually...")
	cwd, errW := os.Getwd()
	if errW != nil {
		t.Fatal(errW)
	}
	cwd += "/dummy"
	event, ewarns, eerr := LoadEventFromURI(nil, cwd, *file.Event[1].EmbedEvent)
	if eerr != nil {
		t.Fatal(eerr)
		return
	} else {
		test.PrintAllWarnings(ewarns)
	}

	t.Log("Investigating loaded file...")
	test.AssertEQ(event.ID, "e0")
	test.AssertEQ(len(event.Attrs), 1)
	test.AssertEQ(event.Attrs[0], "AmbiguousPeriod")
	test.AssertEQ(*event.StartDate.Year, 1991)
	test.AssertEQ(*event.StartDate.Month, 3)
	test.AssertEQ(*event.StartDate.Day, 29)
	test.AssertEQ(event.StartDate.Attrs[0], "Approx")
	test.AssertEQ(event.EndDate.Attrs[0], "Approx")
	test.AssertEQ(event.EndDate.Day, nil)

	t.Log("End test.")
}

func TestNestedEmbedEvent_File(t *testing.T) {
	test.Initialize(t, "../../assets")

	t.Log("Loading 'nested_embed_event.chr'...")
	file, warns, err := LoadFileFromURI(nil, "./nested_embed_event.chr", "")
	if err != nil {
		t.Fatal(err)
		return
	} else {
		test.PrintAllWarnings(warns)
	}
	slices.SortFunc(file.Event, func (ea, eb Event) int {
		aid, _ := strconv.Atoi(ea.ID[1:])
		bid, _ := strconv.Atoi(eb.ID[1:])
		return aid - bid
	})

	t.Log("Investigating loaded file...")
	test.AssertEQ(len(file.Event), 3)
	test.AssertEQ(file.Event[2].ID, "e2")
	test.AssertEQ(*file.Event[2].EmbedEvent, "./nested_embed_event.chr?id=e1")

	t.Log("Loading embedded event manually...")
	cwd, errW := os.Getwd()
	if errW != nil {
		t.Fatal(errW)
	}
	cwd += "/dummy"
	event, ewarns, eerr := LoadEventFromURI(nil, cwd, *file.Event[2].EmbedEvent)
	if eerr != nil {
		t.Fatal(eerr)
		return
	} else {
		test.PrintAllWarnings(ewarns)
	}

	t.Log("Investigating loaded file...")
	test.AssertEQ(event.ID, "e0")
	test.AssertEQ(len(event.Attrs), 1)
	test.AssertEQ(event.Attrs[0], "AmbiguousPeriod")
	test.AssertEQ(*event.StartDate.Year, 1991)
	test.AssertEQ(*event.StartDate.Month, 3)
	test.AssertEQ(*event.StartDate.Day, 29)
	test.AssertEQ(event.StartDate.Attrs[0], "Approx")
	test.AssertEQ(event.EndDate.Attrs[0], "Approx")
	test.AssertEQ(event.EndDate.Day, nil)

	t.Log("End test.")
}

func TestNonexistentEmbedEvent_File(t *testing.T) {
	test.Initialize(t, "../../assets")

	t.Log("Loading 'nonexistent_embed_event.chr'...")
	file, warns, err := LoadFileFromURI(nil, "./nonexistent_embed_event.chr", "")
	if err != nil {
		t.Fatal(err)
		return
	} else {
		test.PrintAllWarnings(warns)
	}
	slices.SortFunc(file.Event, func (ea, eb Event) int {
		aid, _ := strconv.Atoi(ea.ID[1:])
		bid, _ := strconv.Atoi(eb.ID[1:])
		return aid - bid
	})

	t.Log("Investigating loaded file...")
	test.AssertEQ(len(file.Event), 3)
	test.AssertEQ(file.Event[1].ID, "e1")
	test.AssertEQ(*file.Event[1].EmbedEvent, "nonexistent")
	test.AssertEQ(file.Event[2].ID, "e2")
	test.AssertEQ(*file.Event[2].EmbedEvent, "./nonexistent_embed_event.chr?id=e999")

	t.Log("Loading embedded event manually...")
	cwd, errW := os.Getwd()
	if errW != nil {
		t.Fatal(errW)
	}
	cwd += "/dummy"
	_, ewarns, eerr := LoadEventFromURI(nil, cwd, *file.Event[1].EmbedEvent)
	test.AssertNE(eerr, nil)
	test.AssertContains(eerr.Error(), "no such file")

	for _, warn := range ewarns {
		t.Log(" - " + warn.GetDesc())
	}

	t.Log("Loading embedded event manually...")
	_, e2warns, e2err := LoadEventFromURI(nil, cwd, *file.Event[2].EmbedEvent)
	test.AssertNE(e2err, nil)
	test.AssertContains(e2err.Error(), "non-event")

	for _, warn := range e2warns {
		t.Log(" - " + warn.GetDesc())
	}

	t.Log("End test.")
}

func TestQualIDEmbedEvent_File(t *testing.T) {
	test.Initialize(t, "../../assets")

	t.Log("Loading 'qualid_embed_event_2.chr'...")
	file, warns, err := LoadFileFromURI(nil, "./qualid_embed_event_2.chr", "")
	if err != nil {
		t.Fatal(err)
		return
	} else {
		test.PrintAllWarnings(warns)
	}

	t.Log("Loading embedded event manually...")
	cwd, errW := os.Getwd()
	if errW != nil {
		t.Fatal(errW)
	}
	cwd += "/dummy"
	event, ewarns, eerr := LoadEventFromURI(nil, cwd, *file.Event[0].EmbedEvent)
	if eerr != nil {
		t.Fatal(eerr)
		return
	} else {
		test.PrintAllWarnings(ewarns)
	}

	t.Log("Investigating loaded file...")
	test.AssertEQ(event.ID, "e0")
	test.AssertEQ(len(event.Attrs), 5)
	test.AssertEQ(event.Attrs[0], "Attr2")
	test.AssertEQ(*event.StartDate.Year, 1991)
	test.AssertEQ(*event.StartDate.Month, 3)
	test.AssertEQ(*event.StartDate.Day, 29)
	test.AssertEQ(event.StartDate.Attrs[0], "Attr0")
	test.AssertEQ(event.EndDate.Attrs[0], "Attr1")
	test.AssertEQ(event.EndDate.Day, nil)

	t.Log("End test.")
}

func TestReadFile_File(t *testing.T) {
	test.Initialize(t, "../../assets")

	t.Log("Loading 'binary.bin'...")
	bs, err := ReadRawDataFromURI(nil, "", "./binary.bin")
	if err != nil {
		t.Fatal(err)
	}

	t.Log("Investigating loaded binary...")
	test.AssertEQ(bs[0], 0x00)
	test.AssertEQ(bs[1], 0x31)
	test.AssertEQ(bs[2], 0xf8)
	test.AssertEQ(bs[3], 0xe4)

	t.Log("Loading 'hello.txt'...")
	bs2, err2 := ReadRawDataFromURI(nil, "", "./hello.txt")
	if err2 != nil {
		t.Fatal(err2)
	}

	t.Log("Investigating loaded text...")
	test.AssertEQ(string(bs2), "hello, world")

	t.Log("End test.")
}

func TestSave_File(t *testing.T) {
	test.Initialize(t, "../../assets")

	// TODO: automate this test.
	{
		t.Logf("Loading 'single_event.chr'...")
		fse, _, _ := LoadFileFromURI(nil, "./single_event.chr", "")

		t.Logf("Saving...")
		ws, err := SaveFileToURI(nil, "./out/single_event.chr", fse)
		test.PrintAllWarnings(ws)
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		t.Logf("Loading 'single_annex.chr'...")
		fse, _, _ := LoadFileFromURI(nil, "./single_annex.chr", "")

		t.Logf("Saving...")
		ws, err := SaveFileToURI(nil, "./out/single_annex.chr", fse)
		test.PrintAllWarnings(ws)
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		t.Logf("Loading 'single_import.chr'...")
		fse, _, _ := LoadFileFromURI(nil, "./single_import.chr", "")

		t.Logf("Saving...")
		ws, err := SaveFileToURI(nil, "./out/single_import.chr", fse)
		test.PrintAllWarnings(ws)
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		t.Logf("Loading 'linked_objs_2.chr'...")
		fse, _, _ := LoadFileFromURI(nil, "./linked_objs_2.chr", "")

		t.Logf("Saving...")
		ws, err := SaveFileToURI(nil, "./out/linked_objs_2.chr", fse)
		test.PrintAllWarnings(ws)
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		t.Logf("Loading 'times.chr'...")
		fse, _, _ := LoadFileFromURI(nil, "./times.chr", "")

		t.Logf("Saving...")
		ws, err := SaveFileToURI(nil, "./out/times.chr", fse)
		test.PrintAllWarnings(ws)
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		t.Logf("Loading 'notes.chr'...")
		fse, _, _ := LoadFileFromURI(nil, "./notes.chr", "")

		t.Logf("Saving...")
		ws, err := SaveFileToURI(nil, "./out/notes.chr", fse)
		test.PrintAllWarnings(ws)
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		t.Logf("Loading 'broken_event.chr'...")
		fse, _, _ := LoadFileFromURI(nil, "./broken_event.chr", "")

		t.Logf("Saving...")
		ws, err := SaveFileToURI(nil, "./out/broken_event.chr", fse)
		test.PrintAllWarnings(ws)
		if err != nil {
			t.Fatal(err)
		}
	}

	t.Log("End test.")
}

func TestEncrypt_File(t *testing.T) {
	test.Initialize(t, "../../assets")

	// TODO: automate this test.
	{
		t.Logf("Loading 'single_event.chr'...")
		fse, _, _ := LoadFileFromURI(nil, "./single_event.chr", "")

		fse.NewPasswd = "passwd1234"

		t.Logf("Saving...")
		ws, err := SaveFileToURI(nil, "./out/single_event.chr", fse)
		test.PrintAllWarnings(ws)
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		t.Logf("Loading 'out/single_event.chr'...")
		fse, ws, err := LoadFileFromURI(nil, "./out/single_event.chr", "passwd1234")
		test.PrintAllWarnings(ws)

		fse.NewPasswd = "hackyhacker"

		t.Logf("Saving...")
		ws, err = SaveFileToURI(nil, "./out/single_event_p2.chr", fse)
		test.PrintAllWarnings(ws)
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		t.Logf("Loading 'out/single_event_p2.chr' with a wrong password...")
		_, ws, err := LoadFileFromURI(nil, "./out/single_event_p2.chr", "wrong")
		test.PrintAllWarnings(ws)
		test.AssertEQ(err, ErrPassword)
	}

	t.Log("End test.")
}

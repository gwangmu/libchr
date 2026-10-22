package libltc 

import (
	"testing"
	"github.com/gwangmu/libltc/internal/file"
	"github.com/gwangmu/libltc/internal/test"
)

func TestSingleEvent_NF(t *testing.T) {
	test.Initialize(t, "garage/assets")

	t.Logf("Loading 'single_event.ltc'...")
	file, wf, err := file.LoadFileFromURI("", "single_event.ltc")
	if err != nil {
		test.PrintAllWarnings(wf)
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
	test.AssertEQ(event.GetStartDate().Summary(), "1991-03-29 __:__:__.___ (Attr0)")
	test.AssertEQ(event.GetEndDate().Summary(), "1991-04-** **:**:**.*** (Attr1)")
	test.AssertEQ(event.HasAttrKey("Attr2"), true)
	test.AssertEQ(event.GetAttrs("Attr2")[0], "")
	test.AssertEQ(event.HasAttrKey("Attr3"), true)
	test.AssertEQ(event.GetAttrs("Attr3")[0], "")
	test.AssertEQ(event.HasAttrKey("Attr4"), true)
	test.AssertEQ(event.GetAttrs("Attr4")[0], "Val")
	test.AssertEQ(event.HasAttrKey("Attr5"), true)
	test.AssertEQ(event.GetAttrs("Attr5")[0], "Val0")
	test.AssertEQ(event.GetAttrs("Attr5")[1], "Val1")
	test.AssertEQ(event.Note.Title, "")
	test.AssertEQ(event.Note.Snippets[0].Time.String(), "(unknown)")
	test.AssertEQ(event.Note.Snippets[0].Text, "Some note")

	t.Log("End test.")
}

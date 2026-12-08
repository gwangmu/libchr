package libchr 

import (
	"slices"
	"strconv"
	"testing"
	"github.com/gwangmu/libchr/internal/file"
	"github.com/gwangmu/libchr/internal/test"
)

type fileAnnex = file.Annex

func TestSingleAnnex_Annex(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'single_annex.chr'...")
	file, wf, err := file.LoadFileFromURI(nil, "./single_annex.chr", "")
	if err != nil {
		t.Fatal(err)
		return
	}
	test.PrintAllWarnings(wf)

	t.Logf("Loading annex...")
	annex, wa := createAnnexFromParsed(file.Annex[0])
	test.PrintAllWarnings(wa)

	t.Logf("Investigating loaded annex...")
	test.AssertEQ(annex.GetIntrinsicID(), "a0")
	test.AssertEQ(annex.GetTitle(), "Whatever")
	test.AssertEQ(annex.GetCreateDate().GetYear(), 2026)
	test.AssertEQ(annex.GetCreateDate().IsUnknown(), false)
	test.AssertEQ(annex.GetCreateDate().IsAmbiguous(), true)
	test.AssertEQ(annex.GetFormat(), "txt")

	rawData, derr := annex.GetRawData()
	if derr != nil {
		t.Fatal(derr)
		return
	}

	test.AssertEQ(string(rawData), "hello, world")

	t.Log("End test.")
}

func TestIndirectAnnex_Annex(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'indirect_annex.chr'...")
	file, wf, err := file.LoadFileFromURI(nil, "./indirect_annex.chr", "")
	if err != nil {
		t.Fatal(err)
		return
	}
	test.PrintAllWarnings(wf)
	slices.SortFunc(file.Annex, func (ea, eb fileAnnex) int {
		aid, _ := strconv.Atoi(ea.ID[1:])
		bid, _ := strconv.Atoi(eb.ID[1:])
		return aid - bid
	})

	t.Logf("Loading annex...")
	a0, w0 := createAnnexFromParsed(file.Annex[0])
	test.PrintAllWarnings(w0)

	t.Logf("Investigating loaded annex...")
	r0, e0 := a0.GetRawData()
	if e0 != nil {
		t.Fatal(e0)
		return
	}

	test.AssertEQ(string(r0), "hello, world")

	t.Logf("Loading annex...")
	a1, w1 := createAnnexFromParsed(file.Annex[1])
	test.PrintAllWarnings(w1)

	t.Logf("Investigating loaded annex...")
	test.AssertWarnContains(w1, "both")
	r1, e1 := a1.GetRawData()
	if e1 != nil {
		t.Fatal(e1)
		return
	}

	test.AssertEQ(string(r1), "hi, globe")

	t.Logf("Loading annex...")
	a2, w2 := createAnnexFromParsed(file.Annex[2])
	test.PrintAllWarnings(w2)

	t.Logf("Investigating loaded annex...")
	r2, e2 := a2.GetRawData()
	if e2 != nil {
		t.Fatal(e2)
		return
	}

	test.AssertEQ(r2[0], 0x00)
	test.AssertEQ(r2[1], 0x31)
	test.AssertEQ(r2[2], 0xf8)
	test.AssertEQ(r2[3], 0xe4)

	t.Log("End test.")
}

func TestEncodedAnnex_Annex(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'encoded_annex.chr'...")
	file, wf, err := file.LoadFileFromURI(nil, "./encoded_annex.chr", "")
	if err != nil {
		t.Fatal(err)
		return
	}
	test.PrintAllWarnings(wf)

	t.Logf("Loading annex...")
	a0, w0 := createAnnexFromParsed(file.Annex[0])
	test.PrintAllWarnings(w0)

	t.Logf("Investigating loaded annex...")
	r0, e0 := a0.GetRawData()
	if e0 != nil {
		t.Fatal(e0)
		return
	}

	test.AssertEQ(string(r0), "hello")

	t.Log("End test.")
}

func TestAttachedAnnex_Annex(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading 'attached_annex.chr'...")
	file, wf, err := file.LoadFileFromURI(nil, "./attached_annex.chr", "")
	if err != nil {
		t.Fatal(err)
		return
	}
	test.PrintAllWarnings(wf)
	slices.SortFunc(file.Annex, func (ea, eb fileAnnex) int {
		aid, _ := strconv.Atoi(ea.ID[1:])
		bid, _ := strconv.Atoi(eb.ID[1:])
		return aid - bid
	})

	t.Logf("Loading event/annex...")
	e0, _ := createEventFromParsed(file.Event[0])
	a0, w0 := createAnnexFromParsed(file.Annex[0])
	test.PrintAllWarnings(w0)

	t.Logf("Investigating loaded annex...")

	// 'AttachTo:e0' should have been reserved at annex creation.
	test.AssertEQ(len(a0.AttachTo.Get()), 1)
	test.AssertEQ(a0.AttachTo.Get()[0].GetIntrinsicID(), "e0")
	test.AssertEQ(a0.AttachTo.Get()[0].GetQualifiedID(), "e0")
	test.AssertEQ(a0.AttachTo.Get()[0].IsUnresolved(), true)
	test.AssertEQ(a0.AttachTo.Get()[0].getNumberID(), mNID_Unassigned)

	// Creating and re-reserving the same object shouldn't change anything.
	a0.AttachTo.Link(e0, true)
	test.AssertEQ(len(a0.AttachTo.Get()), 1)
	test.AssertEQ(len(e0.Attached.Get()), 1)
	test.AssertEQ(a0.AttachTo.Has(e0), true)
	test.AssertEQ(e0.Attached.Has(a0), true)
	test.AssertEQ(e0.IsUnresolved(), false)
	a0.AttachTo.Link(e0, true)
	test.AssertEQ(len(a0.AttachTo.Get()), 1)
	test.AssertEQ(len(e0.Attached.Get()), 1)
	test.AssertEQ(a0.AttachTo.Has(e0), true)
	test.AssertEQ(e0.Attached.Has(a0), true)
	test.AssertEQ(e0.IsUnresolved(), false)
	a0.AttachTo.Reserve("e0")
	test.AssertEQ(len(a0.AttachTo.Get()), 1)
	test.AssertEQ(len(e0.Attached.Get()), 1)
	test.AssertEQ(a0.AttachTo.Has(e0), true)
	test.AssertEQ(e0.Attached.Has(a0), true)
	test.AssertEQ(e0.IsUnresolved(), false)
	a0.AttachTo.Unlink(e0, false)
	test.AssertEQ(len(a0.AttachTo.Get()), 1)
	test.AssertEQ(len(e0.Attached.Get()), 0)
	test.AssertEQ(a0.AttachTo.Has(e0), false)
	test.AssertEQ(e0.Attached.Has(a0), false)
	test.AssertEQ(e0.IsUnresolved(), false)
	a0.AttachTo.Unreserve("e0")
	test.AssertEQ(len(a0.AttachTo.Get()), 0)
	test.AssertEQ(len(e0.Attached.Get()), 0)

	// Re-creating should also be possible. 
	a0.AttachTo.Link(e0, true)
	test.AssertEQ(len(a0.AttachTo.Get()), 1)
	test.AssertEQ(len(e0.Attached.Get()), 1)
	test.AssertEQ(a0.AttachTo.Has(e0), true)
	test.AssertEQ(e0.Attached.Has(a0), true)
	test.AssertEQ(e0.IsUnresolved(), false)
	a0.AttachTo.Unlink(e0, false)
	test.AssertEQ(len(a0.AttachTo.Get()), 1)
	test.AssertEQ(len(e0.Attached.Get()), 0)
	test.AssertEQ(a0.AttachTo.Has(e0), false)
	test.AssertEQ(e0.Attached.Has(a0), false)
	test.AssertEQ(e0.IsUnresolved(), false)
	a0.AttachTo.Link(e0, true)
	test.AssertEQ(len(a0.AttachTo.Get()), 1)
	test.AssertEQ(len(e0.Attached.Get()), 1)
	test.AssertEQ(a0.AttachTo.Has(e0), true)
	test.AssertEQ(e0.Attached.Has(a0), true)
	test.AssertEQ(e0.IsUnresolved(), false)

	t.Logf("Loading event/annex...")
	a1, w1 := createAnnexFromParsed(file.Annex[1])
	test.PrintAllWarnings(w1)

	t.Logf("Investigating loaded annex...")

	// 'ExtraNoteOf:e0' should have been reserved at annex creation.
	test.AssertEQ(len(a1.ExtraNoteOf.Get()), 1)
	test.AssertEQ(a1.ExtraNoteOf.Get()[0].GetIntrinsicID(), "e0")
	test.AssertEQ(a1.ExtraNoteOf.Get()[0].GetQualifiedID(), "e0")
	test.AssertEQ(a1.ExtraNoteOf.Get()[0].IsUnresolved(), true)
	test.AssertEQ(a1.ExtraNoteOf.Get()[0].getNumberID(), mNID_Unassigned)

	// Creating and re-reserving the same object shouldn't change anything.
	a1.ExtraNoteOf.Link(e0, true)
	test.AssertEQ(len(a1.ExtraNoteOf.Get()), 1)
	test.AssertEQ(len(e0.ExtraNote.Get()), 1)
	test.AssertEQ(a1.ExtraNoteOf.Has(e0), true)
	test.AssertEQ(e0.ExtraNote.Has(a1), true)
	test.AssertEQ(e0.IsUnresolved(), false)
	a1.ExtraNoteOf.Link(e0, true)
	test.AssertEQ(len(a1.ExtraNoteOf.Get()), 1)
	test.AssertEQ(len(e0.ExtraNote.Get()), 1)
	test.AssertEQ(a1.ExtraNoteOf.Has(e0), true)
	test.AssertEQ(e0.ExtraNote.Has(a1), true)
	test.AssertEQ(e0.IsUnresolved(), false)
	test.AssertEQ(e0.ExtraNote.Get()[0].GetNote().String(), "Something")
	a1.ExtraNoteOf.Reserve("e0")
	test.AssertEQ(len(a1.ExtraNoteOf.Get()), 1)
	test.AssertEQ(len(e0.ExtraNote.Get()), 1)
	test.AssertEQ(a1.ExtraNoteOf.Has(e0), true)
	test.AssertEQ(e0.ExtraNote.Has(a1), true)
	test.AssertEQ(e0.IsUnresolved(), false)
	test.AssertEQ(e0.ExtraNote.Get()[0].GetNote().String(), "Something")
	a1.ExtraNoteOf.Unlink(e0, false)
	test.AssertEQ(len(a1.ExtraNoteOf.Get()), 1)
	test.AssertEQ(len(e0.ExtraNote.Get()), 0)
	test.AssertEQ(a1.ExtraNoteOf.Has(e0), false)
	test.AssertEQ(e0.ExtraNote.Has(a1), false)
	test.AssertEQ(e0.IsUnresolved(), false)
	a1.ExtraNoteOf.Unreserve("e0")
	test.AssertEQ(len(a1.ExtraNoteOf.Get()), 0)
	test.AssertEQ(len(e0.ExtraNote.Get()), 0)

	// Re-creating should also be possible. 
	a1.ExtraNoteOf.Link(e0, true)
	test.AssertEQ(len(a1.ExtraNoteOf.Get()), 1)
	test.AssertEQ(len(e0.ExtraNote.Get()), 1)
	test.AssertEQ(a1.ExtraNoteOf.Has(e0), true)
	test.AssertEQ(e0.ExtraNote.Has(a1), true)
	test.AssertEQ(e0.IsUnresolved(), false)
	test.AssertEQ(e0.ExtraNote.Get()[0].GetNote().String(), "Something")
	a1.ExtraNoteOf.Unlink(e0, false)
	test.AssertEQ(len(a1.ExtraNoteOf.Get()), 1)
	test.AssertEQ(len(e0.ExtraNote.Get()), 0)
	test.AssertEQ(a1.ExtraNoteOf.Has(e0), false)
	test.AssertEQ(e0.ExtraNote.Has(a1), false)
	test.AssertEQ(e0.IsUnresolved(), false)
	a1.ExtraNoteOf.Link(e0, true)
	test.AssertEQ(len(a1.ExtraNoteOf.Get()), 1)
	test.AssertEQ(len(e0.ExtraNote.Get()), 1)
	test.AssertEQ(a1.ExtraNoteOf.Has(e0), true)
	test.AssertEQ(e0.ExtraNote.Has(a1), true)
	test.AssertEQ(e0.IsUnresolved(), false)
	test.AssertEQ(e0.ExtraNote.Get()[0].GetNote().String(), "Something")

	t.Log("End test.")
}

func TestExport_Annex(t *testing.T) {
	test.Initialize(t, "assets")

	t.Logf("Loading annexs from 'single_annex.chr'...")
	fs, _, _ := file.LoadFileFromURI(nil, "./single_annex.chr", "")

	fsa := fs.Annex[0]
	csa, _ := createAnnexFromParsed(fsa)
	esa, _ := csa.export()

	t.Logf("Investigating loaded event...")
	test.AssertEQ(fsa.Equal(esa), true)

	t.Logf("Loading annexs from 'indirect_annex.chr'...")
	fi, _, _ := file.LoadFileFromURI(nil, "./indirect_annex.chr", "")

	fia0 := fi.Annex[0]
	cia0, _ := createAnnexFromParsed(fia0)
	eia0, _ := cia0.export()

	t.Logf("Investigating loaded event...")
	test.AssertEQ(fia0.Equal(eia0), true)

	t.Logf("Loading annexs from 'encoded_annex.chr'...")
	fe, _, _ := file.LoadFileFromURI(nil, "./encoded_annex.chr", "")

	fea0 := fe.Annex[0]
	cea0, _ := createAnnexFromParsed(fea0)
	eea0, _ := cea0.export()

	t.Logf("Investigating loaded event...")
	test.AssertEQ(fea0.Equal(eea0), true)

	t.Logf("Loading annexs from 'attached_annex.chr'...")
	fa, _, _ := file.LoadFileFromURI(nil, "./attached_annex.chr", "")

	faa0 := fa.Annex[0]
	caa0, _ := createAnnexFromParsed(faa0)
	eaa0, _ := caa0.export()

	faa1 := fa.Annex[1]
	caa1, _ := createAnnexFromParsed(faa1)
	eaa1, _ := caa1.export()

	t.Logf("Investigating loaded event...")
	t.Log(eaa0)
	t.Log(faa0)
	test.AssertEQ(faa0.Equal(eaa0), true)
	test.AssertEQ(faa1.Equal(eaa1), true)

	t.Log("End test.")
}

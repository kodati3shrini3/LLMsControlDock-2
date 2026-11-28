package main

// The imports this test file needs.
import (
	// bytes reads the file in memory.
	"bytes"
	// compress/zlib unpacks the logo's pixels.
	"compress/zlib"
	// fmt builds the expected text.
	"fmt"
	// io reads everything the unpacker gives.
	"io"
	// regexp finds the picture object and the drawing instruction.
	"regexp"
	// strconv turns numbers read from the file into numbers.
	"strconv"
	// testing is Go's test framework.
	"testing"
	// time gives the document a fixed time.
	"time"
)

// TestPDFHasTheLogoOnTheFirstPageOnly checks the picture object, its pixels, and that only the first page draws it.
func TestPDFHasTheLogoOnTheFirstPageOnly(t *testing.T) {
	// A document that fills three pages, with a fixed time.
	d := newPDF("Title", "Subject", "Notice words.", "Program line", time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC))
	// Many paragraphs, so there are several pages.
	for i := 0; i < 150; i++ {
		// One paragraph.
		d.text(fmt.Sprintf("Line number %d of the long document, written to fill the pages.", i), 10, false, 0)
	} // end of the loop
	// The file.
	data := d.bytes()
	// The structure test also runs: the table, the offsets and the object count must agree.
	pdfCheck(t, data)
	// The picture object: its size and the length of its packed pixels.
	m := regexp.MustCompile(`(?s)<< /Type /XObject /Subtype /Image /Width (\d+) /Height (\d+) /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode /Length (\d+) >>\nstream\n(.*)\nendstream`).FindSubmatch(data)
	// It must exist.
	if m == nil {
		// Stop the test.
		t.Fatalf("no logo picture in the PDF")
	} // end of the picture check
	// The numbers.
	w, _ := strconv.Atoi(string(m[1]))
	// The height.
	h, _ := strconv.Atoi(string(m[2]))
	// The declared length.
	n, _ := strconv.Atoi(string(m[3]))
	// The size of the embedded logo.
	if w != 908 || h != 96 {
		// Report the problem.
		t.Errorf("logo picture is %dx%d, want 908x96", w, h)
	} // end of the size check
	// The declared length must equal the real length of the packed pixels.
	if n != len(m[4]) {
		// Report the problem.
		t.Errorf("declared length %d, real %d", n, len(m[4]))
	} // end of the length check
	// Unpack the pixels.
	zr, err := zlib.NewReader(bytes.NewReader(m[4]))
	// A damaged stream fails here.
	if err != nil {
		// Stop the test.
		t.Fatalf("the packed pixels cannot be opened: %v", err)
	} // end of the open check
	// Read all of them.
	pix, err := io.ReadAll(zr)
	// A damaged stream fails here too.
	if err != nil {
		// Stop the test.
		t.Fatalf("the packed pixels cannot be read: %v", err)
	} // end of the read check
	// Three bytes for each pixel.
	if len(pix) != w*h*3 {
		// Report the problem.
		t.Errorf("%d pixel bytes, want %d", len(pix), w*h*3)
	} // end of the pixel count check
	// The corner of the picture is transparent in the original, so on white paper it must be white.
	if pix[0] != 255 || pix[1] != 255 || pix[2] != 255 {
		// Report the problem.
		t.Errorf("the corner pixel is %v, want white", pix[:3])
	} // end of the corner check
	// Not all white: the letters must be there.
	if bytes.Count(pix, []byte{255}) == len(pix) {
		// Report the problem.
		t.Errorf("the picture is entirely white")
	} // end of the content check
	// The drawing instruction appears once in the whole file: on the first page only.
	if c := bytes.Count(data, []byte("/Logo Do")); c != 1 {
		// Report the problem.
		t.Errorf("the logo is drawn %d times, want once", c)
	} // end of the draw count check
	// The first page content holds it, in the first content object (object 7).
	first := bytes.Index(data, []byte("7 0 obj\n"))
	// The second page content starts at object 9.
	second := bytes.Index(data, []byte("9 0 obj\n"))
	// The drawing instruction lies between them.
	if at := bytes.Index(data, []byte("/Logo Do")); first < 0 || second < 0 || at < first || at > second {
		// Report the problem.
		t.Errorf("the logo is not drawn on the first page")
	} // end of the place check
} // end of TestPDFHasTheLogoOnTheFirstPageOnly

// TestPDFFirstLineIsUnderTheLogo checks the text starts under the logo, not on top of it, and still inside the page.
func TestPDFFirstLineIsUnderTheLogo(t *testing.T) {
	// A document with one heading.
	d := newPDF("Title", "Subject", "Notice.", "Program line", time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC))
	// The height at which the logo ends: top margin minus the logo's height.
	logoBottom := pdfPageH - pdfMargin - pdfLogoWidth*96/908
	// The next line must be written below the logo.
	d.text("Heading", 18, true, 0)
	// Read the page back.
	bodies, _ := pdfCheck(t, d.bytes())
	// The first line's baseline.
	y := bodies[0][0].Y
	// Its top (about the font size above the baseline) must stay under the logo.
	if y+18 > logoBottom {
		// Report the problem.
		t.Errorf("the first line at %.1f touches the logo, which ends at %.1f", y, logoBottom)
	} // end of the overlap check
} // end of TestPDFFirstLineIsUnderTheLogo

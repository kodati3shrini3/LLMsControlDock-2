#!/usr/bin/env bash
# Script 142 (the logo on the PDF report): the model comparison PDF now shows the logo at the top of its first page (150 points wide, about 5.3 cm, on white paper; the picture is the one embedded in the program, packed with zlib, no new package). The text starts under it. The structure test of the PDF counted the objects exactly, so it now expects one more (the picture); two new tests check the picture, its pixels and its place. Changed: pdf.go, pdf_test.go. New: pdflogo_test.go. Only the comparison report is a PDF (the System check has none). The version stays 0.34.0.
# Run it on the branch of scripts 139 to 141: cd ~/LLMsControlDock-2 && bash scripts/142-step104-pdf-logo.sh
#
# Stop at the first error, on an unset variable, or on a failed step inside a pipe.
set -euo pipefail
# One fixed sort order on every computer.
export LC_ALL=C

# Count of passed checks.
PASS=0
# pass prints one PASS line and counts it.
pass() { echo "PASS  $1"; PASS=$((PASS + 1)); }
# fail prints one FAIL line and stops the script at once.
fail() { echo "FAIL  $1"; echo "Result: $PASS passed, 1 failed"; exit 1; }
# sha prints the sha256 of one file.
sha() { sha256sum "$1" | cut -d' ' -f1; }

# The two files to change and their sha256 BEFORE.
declare -A BEFORE=(
  [pdf.go]="fa983390734f2f35eab94a976c9d071a9292e55f3985e6607ac435504f5fd97c"
  [pdf_test.go]="f54893f58e039e2b836582537ec76347c17ca3e979fd845409a7eda8bfc60815"
)
# The three files and their sha256 AFTER (the new test file included).
declare -A AFTER=(
  [pdf.go]="240d8d7094645a6caf2170cbdcf644d490dad600abc0ae57403fa9c1f587dc7e"
  [pdf_test.go]="974bd727673d5daf6f2532b29560306569e5810bd791bf69977c3cd179194823"
  [pdflogo_test.go]="ee0d1356df3efda3795bc5579ba8da416f07d91607bdd56bfa1a30349fd58dce"
)

# Go to the top folder of the git project this script was started in.
cd "$(git rev-parse --show-toplevel)"
# The project must be the right one.
[ -f main.go ] && [ -f go.mod ] || fail "this is not the project folder (main.go or go.mod missing)"
# Say where we are.
echo "Project folder: $(pwd)"

# The branch we are on.
BRANCH="$(git rev-parse --abbrev-ref HEAD)"
# Never change main directly.
[ "$BRANCH" != "main" ] || fail "you are on main; switch to feature/app-logo"
# Report the branch.
pass "on branch $BRANCH (not main)"

# Script 139 must be applied first: this script uses the embedded logo.
[ -f web/logo.png ] || fail "script 139 is not applied on this branch"
# Report it.
pass "script 139 is applied"
# Refuse to run twice: the new test file is the sign.
[ ! -e pdflogo_test.go ] || fail "pdflogo_test.go already exists: this script was already applied"
# Report it.
pass "this change is not applied yet"

# Both files must be exactly the version the patch was made against.
for f in "${!BEFORE[@]}"; do [ "$(sha "$f")" = "${BEFORE[$f]}" ] || fail "$f is not the expected version (sha256 differs); tell Claude which state you are in"; done
# Report it.
pass "pdf.go and pdf_test.go are the expected versions"

# The temporary file for the patch.
PATCH_FILE="$(mktemp)"
# Remove the temporary file at the end, whatever happens.
trap 'rm -f "$PATCH_FILE"' EXIT
# Write the embedded patch into the temporary file; the quoted marker stops the shell from changing anything inside.
cat > "$PATCH_FILE" <<'OCC_PATCH_142_END'
diff --git a/pdf.go b/pdf.go
index c3eccfa..6053d0d 100644
--- a/pdf.go
+++ b/pdf.go
@@ -4,8 +4,12 @@ package main
 import ( // import lists the standard-library packages this file uses.
 	// bytes builds the file in memory.
 	"bytes"
+	// compress/zlib packs the logo's pixels, as the PDF image format expects.
+	"compress/zlib"
 	// fmt formats numbers and text.
 	"fmt"
+	// image/png reads the embedded logo picture.
+	"image/png"
 	// strings splits and joins text.
 	"strings"
 	// time stamps the file.
@@ -24,6 +28,8 @@ const (
 	pdfBottom = 78.0
 	// pdfLeading is the line height as a multiple of the font size.
 	pdfLeading = 1.3
+	// pdfLogoWidth is the width of the logo at the top of the first page, in points (about 5.3 cm); the height follows the picture's shape.
+	pdfLogoWidth = 150.0
 ) // end of the page constants
 
 // pdfWinAnsi maps the few characters beyond plain ASCII and Latin-1 that this program writes to their code in the WinAnsi encoding of the built-in PDF fonts.
@@ -191,6 +197,10 @@ type pdfDoc struct {
 	pages []*bytes.Buffer
 	// y is the height of the next line on the current page.
 	y float64
+	// logoData holds the logo's pixels (red, green, blue, 8 bits each, on white) packed with zlib; it is empty when the logo could not be read.
+	logoData []byte
+	// logoW and logoH are the logo's size in pixels.
+	logoW, logoH int
 } // end of pdfDoc
 
 // newPDF starts a document with its first page.
@@ -199,10 +209,58 @@ func newPDF(title, subject, footerNotice, footerLine string, created time.Time)
 	d := &pdfDoc{title: title, subject: subject, footerNotice: footerNotice, footerLine: footerLine, created: created.UTC()}
 	// The first page.
 	d.newPage()
+	// The logo at the top of the first page.
+	d.addLogo()
 	// Hand it back.
 	return d
 } // end of newPDF
 
+// addLogo prepares the logo picture and draws it at the top of the first page; when the picture cannot be read the report simply has no logo.
+func (d *pdfDoc) addLogo() {
+	// Read the embedded picture.
+	img, err := png.Decode(bytes.NewReader(appLogo))
+	// A damaged picture: no logo, but a complete report.
+	if err != nil {
+		// Nothing to draw.
+		return
+	} // end of the read check
+	// The size in pixels.
+	b := img.Bounds()
+	// The pixels, three bytes each.
+	rgb := make([]byte, 0, b.Dx()*b.Dy()*3)
+	// Row by row, from the top.
+	for y := b.Min.Y; y < b.Max.Y; y++ {
+		// Pixel by pixel.
+		for x := b.Min.X; x < b.Max.X; x++ {
+			// The colour and the transparency, each 0 to 65535, colour already multiplied by the transparency.
+			r, g, bl, a := img.At(x, y).RGBA()
+			// Lay the pixel on white paper: add the white that shows through, then keep the top 8 bits.
+			rgb = append(rgb, byte((r+0xffff-a)>>8), byte((g+0xffff-a)>>8), byte((bl+0xffff-a)>>8))
+		} // end of the column loop
+	} // end of the row loop
+	// The packed pixels.
+	var packed bytes.Buffer
+	// The packer.
+	zw, err := zlib.NewWriterLevel(&packed, zlib.BestCompression)
+	// The level is valid, so this cannot fail; stay safe anyway.
+	if err != nil {
+		// No logo.
+		return
+	} // end of the packer check
+	// Pack.
+	zw.Write(rgb)
+	// Finish the packing.
+	zw.Close()
+	// Keep the result and the size.
+	d.logoData, d.logoW, d.logoH = packed.Bytes(), b.Dx(), b.Dy()
+	// The height on the page keeps the picture's shape.
+	h := pdfLogoWidth * float64(d.logoH) / float64(d.logoW)
+	// The drawing instruction: save the state, scale and move the unit square to the picture's place, draw the picture, restore the state.
+	fmt.Fprintf(d.pages[0], "q %.2f 0 0 %.2f %.2f %.2f cm /Logo Do Q\n", pdfLogoWidth, h, pdfMargin, d.y-h)
+	// Move the first line of text under the logo, with a little space.
+	d.y -= h + 10
+} // end of addLogo
+
 // newPage starts a new page.
 func (d *pdfDoc) newPage() {
 	// A fresh list of instructions.
@@ -335,15 +393,27 @@ func (d *pdfDoc) bytes() []byte {
 	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
 	// Object 5: the document information.
 	obj(fmt.Sprintf("<< /Title (%s) /Subject (%s) /Producer (LLMsControlDock %s) /Creator (LLMsControlDock) /CreationDate (D:%s) >>", pdfEscape(d.title), pdfEscape(d.subject), appVersion, d.created.Format("20060102150405Z0700")))
+	// The resources of every page: the two fonts, and the logo when there is one (its object comes after all pages and their contents).
+	res := "/Font << /F1 3 0 R /F2 4 0 R >>"
+	// With a logo.
+	if d.logoData != nil {
+		// The logo is the object after the last page content: pages and contents are objects 6 to 5+2n.
+		res += fmt.Sprintf(" /XObject << /Logo %d 0 R >>", 6+2*n)
+	} // end of the logo check
 	// Each page and its content.
 	for i, page := range d.pages {
 		// The footer on this page.
 		d.footer(page, i+1, n)
 		// The page object: size, fonts and the content.
-		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>", pdfPageW, pdfPageH, 7+2*i))
+		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << %s >> /Contents %d 0 R >>", pdfPageW, pdfPageH, res, 7+2*i))
 		// The content stream object.
 		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", page.Len(), page.String()))
 	} // end of the page loop
+	// The logo picture: raw red-green-blue pixels, packed with zlib.
+	if d.logoData != nil {
+		// The picture object, with its size and the packed pixels.
+		obj(fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode /Length %d >>\nstream\n%s\nendstream", d.logoW, d.logoH, len(d.logoData), d.logoData))
+	} // end of the logo object
 	// Where the cross-reference table starts.
 	xref := out.Len()
 	// The table: one entry of exactly 20 bytes for each object, and the free entry 0.
diff --git a/pdf_test.go b/pdf_test.go
index 59e2076..a09deea 100644
--- a/pdf_test.go
+++ b/pdf_test.go
@@ -157,8 +157,8 @@ func pdfCheck(t *testing.T, data []byte) (bodies [][]pdfTextLine, footers [][]pd
 		// Stop the test.
 		t.Fatalf("page count %d does not match /Count", pages)
 	} // end of the count check
-	// Every object is one of the 5 fixed ones plus a page and a content object for each page.
-	if count != 1+5+2*pages {
+	// Every object is one of the 5 fixed ones, a page and a content object for each page, and the logo picture.
+	if count != 1+5+2*pages+1 {
 		// Stop the test.
 		t.Fatalf("%d entries for %d pages", count, pages)
 	} // end of the object count check
diff --git a/pdflogo_test.go b/pdflogo_test.go
new file mode 100644
index 0000000..214707c
--- /dev/null
+++ b/pdflogo_test.go
@@ -0,0 +1,121 @@
+package main
+
+// The imports this test file needs.
+import (
+	// bytes reads the file in memory.
+	"bytes"
+	// compress/zlib unpacks the logo's pixels.
+	"compress/zlib"
+	// fmt builds the expected text.
+	"fmt"
+	// io reads everything the unpacker gives.
+	"io"
+	// regexp finds the picture object and the drawing instruction.
+	"regexp"
+	// strconv turns numbers read from the file into numbers.
+	"strconv"
+	// testing is Go's test framework.
+	"testing"
+	// time gives the document a fixed time.
+	"time"
+)
+
+// TestPDFHasTheLogoOnTheFirstPageOnly checks the picture object, its pixels, and that only the first page draws it.
+func TestPDFHasTheLogoOnTheFirstPageOnly(t *testing.T) {
+	// A document that fills three pages, with a fixed time.
+	d := newPDF("Title", "Subject", "Notice words.", "Program line", time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC))
+	// Many paragraphs, so there are several pages.
+	for i := 0; i < 150; i++ {
+		// One paragraph.
+		d.text(fmt.Sprintf("Line number %d of the long document, written to fill the pages.", i), 10, false, 0)
+	} // end of the loop
+	// The file.
+	data := d.bytes()
+	// The structure test also runs: the table, the offsets and the object count must agree.
+	pdfCheck(t, data)
+	// The picture object: its size and the length of its packed pixels.
+	m := regexp.MustCompile(`(?s)<< /Type /XObject /Subtype /Image /Width (\d+) /Height (\d+) /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode /Length (\d+) >>\nstream\n(.*)\nendstream`).FindSubmatch(data)
+	// It must exist.
+	if m == nil {
+		// Stop the test.
+		t.Fatalf("no logo picture in the PDF")
+	} // end of the picture check
+	// The numbers.
+	w, _ := strconv.Atoi(string(m[1]))
+	// The height.
+	h, _ := strconv.Atoi(string(m[2]))
+	// The declared length.
+	n, _ := strconv.Atoi(string(m[3]))
+	// The size of the embedded logo.
+	if w != 908 || h != 96 {
+		// Report the problem.
+		t.Errorf("logo picture is %dx%d, want 908x96", w, h)
+	} // end of the size check
+	// The declared length must equal the real length of the packed pixels.
+	if n != len(m[4]) {
+		// Report the problem.
+		t.Errorf("declared length %d, real %d", n, len(m[4]))
+	} // end of the length check
+	// Unpack the pixels.
+	zr, err := zlib.NewReader(bytes.NewReader(m[4]))
+	// A damaged stream fails here.
+	if err != nil {
+		// Stop the test.
+		t.Fatalf("the packed pixels cannot be opened: %v", err)
+	} // end of the open check
+	// Read all of them.
+	pix, err := io.ReadAll(zr)
+	// A damaged stream fails here too.
+	if err != nil {
+		// Stop the test.
+		t.Fatalf("the packed pixels cannot be read: %v", err)
+	} // end of the read check
+	// Three bytes for each pixel.
+	if len(pix) != w*h*3 {
+		// Report the problem.
+		t.Errorf("%d pixel bytes, want %d", len(pix), w*h*3)
+	} // end of the pixel count check
+	// The corner of the picture is transparent in the original, so on white paper it must be white.
+	if pix[0] != 255 || pix[1] != 255 || pix[2] != 255 {
+		// Report the problem.
+		t.Errorf("the corner pixel is %v, want white", pix[:3])
+	} // end of the corner check
+	// Not all white: the letters must be there.
+	if bytes.Count(pix, []byte{255}) == len(pix) {
+		// Report the problem.
+		t.Errorf("the picture is entirely white")
+	} // end of the content check
+	// The drawing instruction appears once in the whole file: on the first page only.
+	if c := bytes.Count(data, []byte("/Logo Do")); c != 1 {
+		// Report the problem.
+		t.Errorf("the logo is drawn %d times, want once", c)
+	} // end of the draw count check
+	// The first page content holds it, in the first content object (object 7).
+	first := bytes.Index(data, []byte("7 0 obj\n"))
+	// The second page content starts at object 9.
+	second := bytes.Index(data, []byte("9 0 obj\n"))
+	// The drawing instruction lies between them.
+	if at := bytes.Index(data, []byte("/Logo Do")); first < 0 || second < 0 || at < first || at > second {
+		// Report the problem.
+		t.Errorf("the logo is not drawn on the first page")
+	} // end of the place check
+} // end of TestPDFHasTheLogoOnTheFirstPageOnly
+
+// TestPDFFirstLineIsUnderTheLogo checks the text starts under the logo, not on top of it, and still inside the page.
+func TestPDFFirstLineIsUnderTheLogo(t *testing.T) {
+	// A document with one heading.
+	d := newPDF("Title", "Subject", "Notice.", "Program line", time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC))
+	// The height at which the logo ends: top margin minus the logo's height.
+	logoBottom := pdfPageH - pdfMargin - pdfLogoWidth*96/908
+	// The next line must be written below the logo.
+	d.text("Heading", 18, true, 0)
+	// Read the page back.
+	bodies, _ := pdfCheck(t, d.bytes())
+	// The first line's baseline.
+	y := bodies[0][0].Y
+	// Its top (about the font size above the baseline) must stay under the logo.
+	if y+18 > logoBottom {
+		// Report the problem.
+		t.Errorf("the first line at %.1f touches the logo, which ends at %.1f", y, logoBottom)
+	} // end of the overlap check
+} // end of TestPDFFirstLineIsUnderTheLogo
OCC_PATCH_142_END
# First only CHECK that the patch fits; nothing is changed yet.
git apply --check "$PATCH_FILE" || fail "git apply --check refused the patch; nothing was changed"
# Report it.
pass "git apply --check: the patch fits"
# Now apply it for real.
git apply "$PATCH_FILE" || fail "git apply failed"
# Report it.
pass "patch applied"

# Every file must now be exactly what was checked in the sandbox.
for f in "${!AFTER[@]}"; do [ "$(sha "$f")" = "${AFTER[$f]}" ] || fail "$f has an unexpected sha256 after the change"; done
# Report it.
pass "all ${#AFTER[@]} files have the expected sha256"

# The word the owner does not want in documents must not be in the new files.
if grep -q 'KISS' pdf.go pdflogo_test.go; then fail "the forbidden word is in a changed file"; fi
# Report it.
pass "no forbidden word"

# The code must be formatted the Go way.
[ -z "$(gofmt -l .)" ] || fail "gofmt finds unformatted files: $(gofmt -l . | tr '\n' ' ')"
# Report it.
pass "gofmt is clean"
# Go's own checks of the code.
go vet ./... > /dev/null 2>&1 || fail "go vet failed; run: go vet ./..."
# Report it.
pass "go vet is clean"
# All PDF and comparison tests.
go test -count=1 -run 'PDF|Compare|Report' ./... > /dev/null 2>&1 || fail "the PDF tests failed; run: go test -run 'PDF|Compare|Report' ./..."
# Report it.
pass "the PDF and comparison tests pass"

# The summary.
echo "Result: $PASS passed, 0 failed"
# What to do next.
echo "NEXT  look at a real report: open the comparison page, press the PDF download, and open the file. Then the full test run."
# Show what changed in the project folder.
git status --short

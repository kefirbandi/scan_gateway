package main

import (
	"bytes"
	"fmt"
)

type dummyBackend struct {
	text string
}

func newDummy(options map[string]any) (Backend, error) {
	text := "Dummy Scan"
	if v, ok := options["text"].(string); ok {
		text = v
	}
	return &dummyBackend{text: text}, nil
}

func (d *dummyBackend) Scan() ([]byte, error) {
	return makeMinimalPDF(d.text), nil
}

func makeMinimalPDF(text string) []byte {
	stream := []byte(fmt.Sprintf("BT /F1 24 Tf 72 720 Td (%s) Tj ET", text))

	objects := [][]byte{
		[]byte("<< /Type /Catalog /Pages 2 0 R >>"),
		[]byte("<< /Type /Pages /Kids [3 0 R] /Count 1 >>"),
		[]byte("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] " +
			"/Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>"),
		append(append([]byte(fmt.Sprintf("<< /Length %d >>\nstream\n", len(stream))), stream...), []byte("\nendstream")...),
		[]byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>"),
	}

	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")

	offsets := make([]int, 0, len(objects))
	for i, obj := range objects {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n", i+1)
		out.Write(obj)
		out.WriteString("\nendobj\n")
	}

	xrefPos := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n", len(objects)+1)
	out.WriteString("0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n",
		len(objects)+1, xrefPos)

	return out.Bytes()
}

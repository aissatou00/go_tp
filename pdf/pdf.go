package pdf

import (
	"path/filepath"

	"github.com/jung-kurt/gofpdf"
	"my_generator_prime/pirate"
)

type PdfSaver struct {
	OutputDir string
}

func New(outputDir string) (*PdfSaver, error) {
	return &PdfSaver{OutputDir: outputDir}, nil
}

func (p *PdfSaver) Save(pr *pirate.Pirate) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	
	pdf.ImageOptions(
		"assets/wanted.jpg",
		0, 0,
		210, 297,
		false,
		gofpdf.ImageOptions{ImageType: "JPG", ReadDpi: true},
		0, "",
	)

	pdf.ImageOptions(
		pr.Img,
		33, 65,  
		150, 120, 
		false,
		gofpdf.ImageOptions{ImageType: "JPG", ReadDpi: true},
		0, "",
	)
	
	pdf.SetFont("Times", "B", 28)
	pdf.SetTextColor(60, 40, 30)
	pdf.SetY(215)
	pdf.WriteAligned(0, 12, pr.Name, "C")

	
	pdf.SetFont("Helvetica", "B", 22)
	pdf.SetY(240) 
	pdf.WriteAligned(0, 12, "Bounty: "+pr.Prime+" Berries", "C")

	filename := filepath.Join(p.OutputDir, pr.Name+".pdf")
	return pdf.OutputFileAndClose(filename)
}

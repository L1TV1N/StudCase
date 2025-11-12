package handlers

import (
    "fmt"
    "os"
    "path/filepath"
    "time"

    "github.com/jung-kurt/gofpdf"
    "studcase_backend_complete/internal/models"
)

func GenerateSimplePDF(rq models.Request, cfg Config) (string, error) {
    pdf := gofpdf.New("P","mm","A4","")
    pdf.AddPage()
    pdf.SetFont("Arial","B",16)
    pdf.Cell(40,10, fmt.Sprintf("Заявка #%d", rq.ID))
    pdf.Ln(12)
    pdf.SetFont("Arial","",12)
    pdf.MultiCell(0,7, fmt.Sprintf("Тип: %s

%s", rq.Type, rq.Text), "", "", false)
    fname := fmt.Sprintf("request_%d_%d.pdf", rq.ID, time.Now().Unix())
    tmp := filepath.Join(os.TempDir(), fname)
    if err := pdf.OutputFileAndClose(tmp); err != nil { return "", err }
    return tmp, nil
}

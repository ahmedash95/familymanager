package actions

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/color"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const pageOCRTimeout = 5 * time.Minute

func ocrLanguages() string {
	if langs := strings.TrimSpace(os.Getenv("OCR_LANGUAGES")); langs != "" {
		return langs
	}
	return "eng"
}

// BuildSearchablePDF combines JPEG pages into one PDF at dest and returns their text.
// Where OCR isn't possible the page goes in as a plain image, so no page is ever lost.
func BuildSearchablePDF(ctx context.Context, pages []string, dest string, onPage func(page int) error) (string, error) {
	if len(pages) == 0 {
		return "", errors.New("scan has no pages")
	}
	work, err := os.MkdirTemp(filepath.Dir(dest), "ocr-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)

	var texts, parts []string
	for i, page := range pages {
		if err := onPage(i + 1); err != nil {
			return "", err
		}
		base := filepath.Join(work, fmt.Sprintf("page-%03d", i+1))
		if text := ocrPage(ctx, page, base); text != "" {
			texts = append(texts, text)
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if info, err := os.Stat(base + ".pdf"); err != nil || info.Size() == 0 {
			if err := writeImagePDF([]string{page}, base+".pdf"); err != nil {
				return "", err
			}
		}
		parts = append(parts, base+".pdf")
	}

	if err := unitePDFs(ctx, parts, dest); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if err := writeImagePDF(pages, dest); err != nil {
			return "", err
		}
	}
	return strings.Join(texts, "\n\n"), nil
}

func ocrPage(ctx context.Context, page, base string) string {
	bin, err := exec.LookPath("tesseract")
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, pageOCRTimeout)
	defer cancel()
	if err := exec.CommandContext(ctx, bin, page, base, "-l", ocrLanguages(), "pdf", "txt").Run(); err != nil {
		_ = os.Remove(base + ".pdf")
		return ""
	}
	text, err := os.ReadFile(base + ".txt")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(strings.ToValidUTF8(strings.ReplaceAll(string(text), "\f", ""), ""))
}

func unitePDFs(ctx context.Context, parts []string, dest string) error {
	if len(parts) == 1 {
		return os.Rename(parts[0], dest)
	}
	bin, err := exec.LookPath("pdfunite")
	if err != nil {
		return err
	}
	return exec.CommandContext(ctx, bin, append(append([]string{}, parts...), dest)...).Run()
}

// writeImagePDF embeds the JPEG files unchanged, one per page.
func writeImagePDF(pages []string, dest string) error {
	var out bytes.Buffer
	var offsets []int
	object := func(body string, stream []byte) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s", len(offsets), body)
		if stream != nil {
			out.WriteString("\nstream\n")
			out.Write(stream)
			out.WriteString("\nendstream")
		}
		out.WriteString("\nendobj\n")
	}

	out.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")
	object("<< /Type /Catalog /Pages 2 0 R >>", nil)

	var kids strings.Builder
	for i := range pages {
		fmt.Fprintf(&kids, "%d 0 R ", 3+i*3)
	}
	object(fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", len(pages), kids.String()), nil)

	for i, page := range pages {
		data, err := os.ReadFile(page)
		if err != nil {
			return err
		}
		config, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("read scanned page: %w", err)
		}
		colorSpace := "/DeviceRGB"
		if config.ColorModel == color.GrayModel {
			colorSpace = "/DeviceGray"
		}
		// Scans are A4 wide, whatever their resolution.
		width := 595.0
		height := width * float64(config.Height) / float64(config.Width)
		content := fmt.Sprintf("q %.2f 0 0 %.2f 0 0 cm /Im Do Q", width, height)

		first := 3 + i*3
		object(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Contents %d 0 R /Resources << /XObject << /Im %d 0 R >> >> >>",
			width, height, first+1, first+2), nil)
		object(fmt.Sprintf("<< /Length %d >>", len(content)), []byte(content))
		object(fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace %s /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>",
			config.Width, config.Height, colorSpace, len(data)), data)
	}

	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return os.WriteFile(dest, out.Bytes(), 0o600)
}

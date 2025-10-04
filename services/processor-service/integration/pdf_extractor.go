package integration

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
)

// ExtractTextFromPDF menggunakan command `pdftotext` untuk mengekstrak teks.
func ExtractTextFromPDF(ctx context.Context, filePath string) (string, error) {
	// pdftotext [options] <PDF-file> <text-file>
	// Menggunakan "-" untuk output ke stdout
	cmd := exec.CommandContext(ctx, "pdftotext", filePath, "-")

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("error running pdftotext: %w, stderr: %s", err, stderr.String())
	}

	return out.String(), nil
}

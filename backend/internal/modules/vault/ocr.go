package vault

import (
	"errors"
	"fmt"
)

// OCRProcessor defines the interface for extracting text from documents.
// Implementations may use Tesseract, cloud OCR APIs, or other engines.
type OCRProcessor interface {
	// ProcessDocument extracts text content from a document file.
	// filePath is the local filesystem path to the downloaded document.
	// Returns the extracted text or an error if processing fails.
	ProcessDocument(filePath string) (string, error)
}

// Sentinel errors for OCR processing.
var (
	ErrOCRUnsupportedFormat = errors.New("ocr: unsupported file format")
	ErrOCRProcessingFailed  = errors.New("ocr: processing failed")
	ErrOCREngineUnavailable = errors.New("ocr: engine unavailable")
)

// StubOCRProcessor is a placeholder OCR implementation that returns
// an empty result. Replace with a real Tesseract or cloud-based
// implementation when the OCR infrastructure is ready.
type StubOCRProcessor struct{}

// NewStubOCRProcessor creates a new stub OCR processor.
func NewStubOCRProcessor() *StubOCRProcessor {
	return &StubOCRProcessor{}
}

// ProcessDocument is a no-op stub that returns an indication that OCR
// is not yet configured. This satisfies the OCRProcessor interface so
// the rest of the vault module can be developed and tested independently.
func (p *StubOCRProcessor) ProcessDocument(filePath string) (string, error) {
	if filePath == "" {
		return "", fmt.Errorf("%w: empty file path", ErrOCRProcessingFailed)
	}
	// Stub: return empty text with no error to indicate "no OCR available yet"
	return "", nil
}

// SupportedOCRMimeTypes lists the MIME types that the OCR engine can process.
var SupportedOCRMimeTypes = map[string]bool{
	"application/pdf": true,
	"image/png":       true,
	"image/jpeg":      true,
	"image/tiff":      true,
	"image/bmp":       true,
}

// IsOCRSupported checks whether a given MIME type can be processed by OCR.
func IsOCRSupported(mimeType string) bool {
	return SupportedOCRMimeTypes[mimeType]
}

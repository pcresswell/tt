package cli

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetVersion(t *testing.T) {
	// Save original values
	origVersion := version
	origCommit := commit
	origDate := date
	defer func() {
		version = origVersion
		commit = origCommit
		date = origDate
	}()

	SetVersion("1.0.0", "abc123", "2024-01-01")

	if version != "1.0.0" {
		t.Errorf("expected version '1.0.0', got '%s'", version)
	}
	if commit != "abc123" {
		t.Errorf("expected commit 'abc123', got '%s'", commit)
	}
	if date != "2024-01-01" {
		t.Errorf("expected date '2024-01-01', got '%s'", date)
	}
}

func TestRescaleIfNeeded_NoRescaleNeeded(t *testing.T) {
	// Create a small image that doesn't need rescaling
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))

	result := rescaleIfNeeded(img)

	// Should return the same image
	if result.Bounds().Dx() != 100 || result.Bounds().Dy() != 100 {
		t.Errorf("expected 100x100, got %dx%d", result.Bounds().Dx(), result.Bounds().Dy())
	}
}

func TestRescaleIfNeeded_RescaleWidth(t *testing.T) {
	// Create image that exceeds max dimension in width
	img := image.NewRGBA(image.Rect(0, 0, 3000, 1000))

	result := rescaleIfNeeded(img)

	// Should be scaled down
	if result.Bounds().Dx() > maxImageDimension {
		t.Errorf("width %d exceeds max %d", result.Bounds().Dx(), maxImageDimension)
	}
	// Aspect ratio should be preserved (allow small rounding differences)
	scale := float64(maxImageDimension) / float64(3000)
	expectedHeight := int(float64(1000) * scale)
	if result.Bounds().Dy() != expectedHeight {
		t.Errorf("expected height %d, got %d", expectedHeight, result.Bounds().Dy())
	}
}

func TestRescaleIfNeeded_RescaleHeight(t *testing.T) {
	// Create image that exceeds max dimension in height
	img := image.NewRGBA(image.Rect(0, 0, 1000, 3000))

	result := rescaleIfNeeded(img)

	// Should be scaled down
	if result.Bounds().Dy() > maxImageDimension {
		t.Errorf("height %d exceeds max %d", result.Bounds().Dy(), maxImageDimension)
	}
	// Aspect ratio should be preserved (allow small rounding differences)
	scale := float64(maxImageDimension) / float64(3000)
	expectedWidth := int(float64(1000) * scale)
	if result.Bounds().Dx() != expectedWidth {
		t.Errorf("expected width %d, got %d", expectedWidth, result.Bounds().Dx())
	}
}

func TestRescaleIfNeeded_RescaleBothDimensions(t *testing.T) {
	// Create image that exceeds max dimension in both dimensions
	img := image.NewRGBA(image.Rect(0, 0, 3000, 2000))

	result := rescaleIfNeeded(img)

	// Both dimensions should be within max
	if result.Bounds().Dx() > maxImageDimension {
		t.Errorf("width %d exceeds max %d", result.Bounds().Dx(), maxImageDimension)
	}
	if result.Bounds().Dy() > maxImageDimension {
		t.Errorf("height %d exceeds max %d", result.Bounds().Dy(), maxImageDimension)
	}
}

func TestRescaleIfNeeded_PreservesContent(t *testing.T) {
	// Create a simple image with known content
	img := image.NewRGBA(image.Rect(0, 0, 2000, 2000))
	// Fill with red
	for y := 0; y < 2000; y++ {
		for x := 0; x < 2000; x++ {
			img.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
		}
	}

	result := rescaleIfNeeded(img)

	// Check that center pixel is still reddish (interpolation may slightly alter colors)
	cx := result.Bounds().Dx() / 2
	cy := result.Bounds().Dy() / 2
	r, g, b, _ := result.At(cx, cy).RGBA()
	// RGBA returns 16-bit values, so compare accordingly
	if r>>8 < 200 || g>>8 > 50 || b>>8 > 50 {
		t.Errorf("expected reddish color at center, got R=%d G=%d B=%d", r>>8, g>>8, b>>8)
	}
}

func TestRunGenerate_ValidInput(t *testing.T) {
	// Create a temporary directory for test files
	tmpDir, err := os.MkdirTemp("", "cli_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a valid input file
	inputFile := filepath.Join(tmpDir, "test.tt")
	content := `stream-aligned "Team A"
platform "Platform"
"Team A" -> "Platform" : x-as-a-service`
	if err := os.WriteFile(inputFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write input file: %v", err)
	}

	// Set output file
	outputFile = filepath.Join(tmpDir, "output.png")

	// Run generate
	err = runGenerate(nil, []string{inputFile})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Check output file exists
	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		t.Error("output file was not created")
	}
}

func TestRunGenerate_InvalidInputFile(t *testing.T) {
	err := runGenerate(nil, []string{"/nonexistent/file.tt"})
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
	if !strings.Contains(err.Error(), "failed to read input file") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestRunGenerate_ParseError(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create invalid input file
	inputFile := filepath.Join(tmpDir, "invalid.tt")
	content := `invalid syntax here @#$%`
	if err := os.WriteFile(inputFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write input file: %v", err)
	}

	outputFile = filepath.Join(tmpDir, "output.png")

	// Capture stderr
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	err = runGenerate(nil, []string{inputFile})

	w.Close()
	os.Stderr = oldStderr

	var buf bytes.Buffer
	buf.ReadFrom(r)

	if err == nil {
		t.Error("expected error for invalid syntax")
	}
	if !strings.Contains(err.Error(), "failed to parse") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestRunGenerate_EmptyDiagram(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create empty input file (comments only)
	inputFile := filepath.Join(tmpDir, "empty.tt")
	content := `# Just a comment`
	if err := os.WriteFile(inputFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write input file: %v", err)
	}

	outputFile = filepath.Join(tmpDir, "output.png")

	err = runGenerate(nil, []string{inputFile})
	if err == nil {
		t.Error("expected error for empty diagram")
	}
	if !strings.Contains(err.Error(), "no teams defined") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestRunGenerate_ValidationError(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create input with validation error (unknown team reference)
	inputFile := filepath.Join(tmpDir, "invalid.tt")
	content := `stream-aligned "Team A"
"Team A" -> "Unknown Team" : collaboration`
	if err := os.WriteFile(inputFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write input file: %v", err)
	}

	outputFile = filepath.Join(tmpDir, "output.png")

	// Capture stderr
	oldStderr := os.Stderr
	_, w, _ := os.Pipe()
	os.Stderr = w

	err = runGenerate(nil, []string{inputFile})

	w.Close()
	os.Stderr = oldStderr

	if err == nil {
		t.Error("expected error for validation failure")
	}
	if !strings.Contains(err.Error(), "validation failed") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestRunGenerate_JPEGOutput(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a valid input file
	inputFile := filepath.Join(tmpDir, "test.tt")
	content := `stream-aligned "Team A"`
	if err := os.WriteFile(inputFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write input file: %v", err)
	}

	// Set output file with .jpg extension
	outputFile = filepath.Join(tmpDir, "output.jpg")

	err = runGenerate(nil, []string{inputFile})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Check output file exists
	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		t.Error("output file was not created")
	}
}

func TestRunGenerate_UnsupportedFormat(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a valid input file
	inputFile := filepath.Join(tmpDir, "test.tt")
	content := `stream-aligned "Team A"`
	if err := os.WriteFile(inputFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write input file: %v", err)
	}

	// Set output file with unsupported extension
	outputFile = filepath.Join(tmpDir, "output.gif")

	err = runGenerate(nil, []string{inputFile})
	if err == nil {
		t.Error("expected error for unsupported format")
	}
	if !strings.Contains(err.Error(), "unsupported output format") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestRunGenerate_NoExtension(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cli_test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a valid input file
	inputFile := filepath.Join(tmpDir, "test.tt")
	content := `stream-aligned "Team A"`
	if err := os.WriteFile(inputFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write input file: %v", err)
	}

	// Set output file without extension
	outputFile = filepath.Join(tmpDir, "output")
	expectedOutput := outputFile + ".png" // The code appends .png

	err = runGenerate(nil, []string{inputFile})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Check that .png was added (outputFile is modified in place by runGenerate)
	if _, err := os.Stat(expectedOutput); os.IsNotExist(err) {
		t.Error("output file with .png extension was not created")
	}
}

func TestMaxImageDimension(t *testing.T) {
	// Verify the constant is set to a reasonable value
	if maxImageDimension != 1568 {
		t.Errorf("expected maxImageDimension to be 1568, got %d", maxImageDimension)
	}
}

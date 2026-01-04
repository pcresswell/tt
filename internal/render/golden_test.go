package render

import (
	"flag"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"topo/internal/layout"
	"topo/internal/parser"
)

// TestGoldenImages compares generated images against golden reference images.
// This ensures the layout and rendering engine produces consistent, pixel-perfect output.
//
// To update golden images after intentional changes:
//
//	go test ./internal/render/... -args -update-golden
//
// Or set UPDATE_GOLDEN=1 environment variable:
//
//	UPDATE_GOLDEN=1 go test ./internal/render/...
var updateGolden = flag.Bool("update-golden", false, "update golden images")

func shouldUpdateGolden() bool {
	if *updateGolden {
		return true
	}
	return os.Getenv("UPDATE_GOLDEN") == "1"
}

func TestGoldenImages(t *testing.T) {
	goldenDir := "testdata/golden"

	// Find all .tt files in the golden directory
	ttFiles, err := filepath.Glob(filepath.Join(goldenDir, "*.tt"))
	if err != nil {
		t.Fatalf("failed to glob .tt files: %v", err)
	}

	if len(ttFiles) == 0 {
		t.Skip("no .tt files found in testdata/golden")
	}

	for _, ttFile := range ttFiles {
		baseName := strings.TrimSuffix(filepath.Base(ttFile), ".tt")
		t.Run(baseName, func(t *testing.T) {
			// Read and parse the .tt file
			content, err := os.ReadFile(ttFile)
			if err != nil {
				t.Fatalf("failed to read %s: %v", ttFile, err)
			}

			diagram, parseErrs := parser.Parse(string(content))
			if len(parseErrs) > 0 {
				t.Fatalf("failed to parse %s: %v", ttFile, parseErrs)
			}

			// Generate layout and render
			diagramLayout := layout.Layout(diagram)
			renderer := New(diagramLayout)
			generatedImg, err := renderer.Render()
			if err != nil {
				t.Fatalf("failed to render %s: %v", ttFile, err)
			}

			// Path to golden image
			goldenPath := filepath.Join(goldenDir, baseName+".png")

			// If updating golden images, save and skip comparison
			if shouldUpdateGolden() {
				if err := saveImage(goldenPath, generatedImg); err != nil {
					t.Fatalf("failed to save golden image: %v", err)
				}
				t.Logf("updated golden image: %s", goldenPath)
				return
			}

			// Load golden image
			goldenImg, err := loadImage(goldenPath)
			if err != nil {
				t.Fatalf("failed to load golden image %s: %v\nRun with -update-golden to create it", goldenPath, err)
			}

			// Compare images
			if err := compareImages(generatedImg, goldenImg); err != nil {
				t.Errorf("image mismatch for %s: %v\nRun with -update-golden to update golden images", baseName, err)
			}
		})
	}
}

func loadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}

	return img, nil
}

func saveImage(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return png.Encode(f, img)
}

func compareImages(generated, golden image.Image) error {
	genBounds := generated.Bounds()
	goldBounds := golden.Bounds()

	// Check dimensions
	if genBounds.Dx() != goldBounds.Dx() || genBounds.Dy() != goldBounds.Dy() {
		return &imageDiffError{
			message:    "dimension mismatch",
			genWidth:   genBounds.Dx(),
			genHeight:  genBounds.Dy(),
			goldWidth:  goldBounds.Dx(),
			goldHeight: goldBounds.Dy(),
		}
	}

	// Compare pixel by pixel
	diffCount := 0
	firstDiffX, firstDiffY := -1, -1

	for y := genBounds.Min.Y; y < genBounds.Max.Y; y++ {
		for x := genBounds.Min.X; x < genBounds.Max.X; x++ {
			genR, genG, genB, genA := generated.At(x, y).RGBA()
			goldR, goldG, goldB, goldA := golden.At(x, y).RGBA()

			if genR != goldR || genG != goldG || genB != goldB || genA != goldA {
				diffCount++
				if firstDiffX == -1 {
					firstDiffX, firstDiffY = x, y
				}
			}
		}
	}

	if diffCount > 0 {
		totalPixels := genBounds.Dx() * genBounds.Dy()
		return &imageDiffError{
			message:     "pixel mismatch",
			diffCount:   diffCount,
			totalPixels: totalPixels,
			firstDiffX:  firstDiffX,
			firstDiffY:  firstDiffY,
		}
	}

	return nil
}

type imageDiffError struct {
	message     string
	genWidth    int
	genHeight   int
	goldWidth   int
	goldHeight  int
	diffCount   int
	totalPixels int
	firstDiffX  int
	firstDiffY  int
}

func (e *imageDiffError) Error() string {
	if e.message == "dimension mismatch" {
		return "dimension mismatch: generated " +
			itoa(e.genWidth) + "x" + itoa(e.genHeight) +
			", golden " + itoa(e.goldWidth) + "x" + itoa(e.goldHeight)
	}
	return "pixel mismatch: " + itoa(e.diffCount) + " of " + itoa(e.totalPixels) +
		" pixels differ (first at " + itoa(e.firstDiffX) + "," + itoa(e.firstDiffY) + ")"
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	if i < 0 {
		return "-" + itoa(-i)
	}
	s := ""
	for i > 0 {
		s = string(rune('0'+i%10)) + s
		i /= 10
	}
	return s
}

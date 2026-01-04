package cli

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/image/draw"

	"topo/internal/layout"
	"topo/internal/parser"
	"topo/internal/render"
)

const maxImageDimension = 1568 // Max pixels for Claude API without auto-scaling

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// SetVersion sets the version information
func SetVersion(v, c, d string) {
	version = v
	commit = c
	date = d
}

var outputFile string

var rootCmd = &cobra.Command{
	Use:   "topo [input.tt]",
	Short: "Generate team topology diagrams from text",
	Long: `topo generates visual team topology diagrams from a simple text-based DSL.

Team Types:
  stream-aligned        Teams aligned to a flow of work from a segment of the business domain
  platform              Teams that enable stream-aligned teams to deliver work with substantial autonomy
  enabling              Teams that help other teams overcome obstacles and adopt new capabilities
  complicated-subsystem Teams responsible for a subsystem requiring specialist knowledge

Interaction Modes:
  collaboration         Two teams working closely together
  x-as-a-service        One team consuming a service provided by another
  facilitating          One team helping another team learn or adopt new capabilities

Example:
  topo example.tt -o diagram.png
  topo topology.tt -o topology.jpg`,
	Args: cobra.ExactArgs(1),
	RunE: runGenerate,
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("topo %s\n", version)
		fmt.Printf("  commit: %s\n", commit)
		fmt.Printf("  built:  %s\n", date)
	},
}

func init() {
	rootCmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output file (png or jpg)")
	rootCmd.MarkFlagRequired("output")
	rootCmd.AddCommand(versionCmd)
}

// Execute runs the CLI
func Execute() error {
	return rootCmd.Execute()
}

func runGenerate(cmd *cobra.Command, args []string) error {
	inputFile := args[0]

	// Read input file
	content, err := os.ReadFile(inputFile)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

	// Parse the DSL
	diagram, parseErrors := parser.Parse(string(content))
	if len(parseErrors) > 0 {
		fmt.Fprintf(os.Stderr, "Parse errors in %s:\n", inputFile)
		for _, e := range parseErrors {
			fmt.Fprintf(os.Stderr, "  %s\n", e.Error())
		}
		return fmt.Errorf("failed to parse input file")
	}

	// Validate the diagram
	validationErrors := parser.Validate(diagram)
	if len(validationErrors) > 0 {
		fmt.Fprintf(os.Stderr, "Validation errors:\n")
		for _, e := range validationErrors {
			fmt.Fprintf(os.Stderr, "  %s\n", e.Message)
		}
		return fmt.Errorf("diagram validation failed")
	}

	// Check for empty diagram
	if len(diagram.Teams) == 0 {
		return fmt.Errorf("no teams defined in %s", inputFile)
	}

	// Calculate layout
	diagramLayout := layout.Layout(diagram)

	// Render
	renderer := render.New(diagramLayout)
	img, err := renderer.Render()
	if err != nil {
		return fmt.Errorf("failed to render diagram: %w", err)
	}

	// Rescale if image exceeds max dimension
	img = rescaleIfNeeded(img)

	// Determine output format from extension
	ext := strings.ToLower(filepath.Ext(outputFile))
	if ext == "" {
		ext = ".png" // Default to PNG
		outputFile += ext
	}

	// Create output file
	outFile, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	// Encode based on format
	switch ext {
	case ".png":
		err = png.Encode(outFile, img)
	case ".jpg", ".jpeg":
		err = jpeg.Encode(outFile, img, &jpeg.Options{Quality: 95})
	default:
		return fmt.Errorf("unsupported output format: %s (use .png or .jpg)", ext)
	}

	if err != nil {
		return fmt.Errorf("failed to encode image: %w", err)
	}

	fmt.Printf("Generated %s (%d teams, %d interactions, %d dependencies)\n",
		outputFile, len(diagram.Teams), len(diagram.Interactions), len(diagram.Dependencies))

	return nil
}

// rescaleIfNeeded scales down the image if either dimension exceeds maxImageDimension
func rescaleIfNeeded(img image.Image) image.Image {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Check if rescaling is needed
	if width <= maxImageDimension && height <= maxImageDimension {
		return img
	}

	// Calculate scale factor to fit within maxImageDimension
	scale := float64(maxImageDimension) / float64(width)
	if float64(height)*scale > float64(maxImageDimension) {
		scale = float64(maxImageDimension) / float64(height)
	}

	newWidth := int(float64(width) * scale)
	newHeight := int(float64(height) * scale)

	// Create scaled image using high-quality CatmullRom interpolation
	dst := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, bounds, draw.Over, nil)

	return dst
}

package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/egorbanin/speka/speka"
	"github.com/egorbanin/speka/speka/html"
	"github.com/hjson/hjson-go/v4"
	"github.com/spf13/cobra"
)

var htmlRecursive string

func init() {
	rootCmd.AddCommand(htmlCmd)
	htmlCmd.Flags().StringVarP(&htmlRecursive, "recursive", "r", "", "directory for recursive HTML generation")
}

var htmlCmd = &cobra.Command{
	Use: "html",
	RunE: func(cmd *cobra.Command, args []string) error {
		g, err := html.CreateGenerator()
		if err != nil {
			return fmt.Errorf("html.CreateGenerator: %w", err)
		}

		if htmlRecursive != "" {
			if path == "" {
				return fmt.Errorf("recursive HTML generation requires --file")
			}
			if err := g.HtmlDir(path, htmlRecursive); err != nil {
				return fmt.Errorf("g.HtmlDir: %w", err)
			}
			return nil
		}

		var b []byte
		if path != "" {
			b, err = os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("os.ReadFile %s: %w", path, err)
			}
		} else {
			b, err = io.ReadAll(os.Stdin)
			if err != nil {
				return fmt.Errorf("io.ReadAll: %w", err)
			}
		}

		var s speka.Speka
		if err := hjson.Unmarshal(b, &s); err != nil {
			return fmt.Errorf("hjson.Unmarshal: %w", err)
		}

		if err := g.Html(s, os.Stdout); err != nil {
			return fmt.Errorf("g.Html: %w", err)
		}

		return nil
	},
}

package html

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/egorbanin/speka/speka"
	"github.com/hjson/hjson-go/v4"
)

func (g *Generator) HtmlDir(specPath, outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("os.MkdirAll %s: %w", outDir, err)
	}

	rootAbs, err := filepath.Abs(specPath)
	if err != nil {
		return fmt.Errorf("filepath.Abs %s: %w", specPath, err)
	}

	type job struct {
		path   string
		html   string
		prefix string
	}

	htmlByPath := map[string]string{rootAbs: "index.html"}
	pathByHTML := map[string]string{"index.html": rootAbs}
	queue := []job{{path: rootAbs, html: "index.html"}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		s, err := loadSpeka(cur.path)
		if err != nil {
			return err
		}

		prefixes := make([]string, 0, len(s.Services))
		for prefix := range s.Services {
			prefixes = append(prefixes, prefix)
		}
		sort.Strings(prefixes)

		links := make([]serviceView, 0, len(prefixes))
		for _, prefix := range prefixes {
			childPath := resolveSpecPath(cur.path, s.Services[prefix])
			childAbs, err := filepath.Abs(childPath)
			if err != nil {
				return fmt.Errorf("filepath.Abs %s: %w", childPath, err)
			}

			childPrefix := joinURL(cur.prefix, prefix)
			htmlName, seen := htmlByPath[childAbs]
			if !seen {
				htmlName = htmlFileName(childAbs)
				if other, exists := pathByHTML[htmlName]; exists {
					return fmt.Errorf("html name collision %s: %s and %s", htmlName, other, childAbs)
				}
				htmlByPath[childAbs] = htmlName
				pathByHTML[htmlName] = childAbs
				queue = append(queue, job{path: childAbs, html: htmlName, prefix: childPrefix})
			}

			links = append(links, serviceView{
				Prefix: childPrefix,
				Href:   htmlName,
			})
		}

		outPath := filepath.Join(outDir, cur.html)
		f, err := os.Create(outPath)
		if err != nil {
			return fmt.Errorf("os.Create %s: %w", outPath, err)
		}

		err = g.html(s, f, links, cur.prefix)
		closeErr := f.Close()
		if err != nil {
			return fmt.Errorf("html %s: %w", cur.path, err)
		}
		if closeErr != nil {
			return fmt.Errorf("close %s: %w", outPath, closeErr)
		}
	}

	return nil
}

func loadSpeka(path string) (speka.Speka, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return speka.Speka{}, fmt.Errorf("os.ReadFile %s: %w", path, err)
	}

	var s speka.Speka
	if err := hjson.Unmarshal(b, &s); err != nil {
		return speka.Speka{}, fmt.Errorf("hjson.Unmarshal %s: %w", path, err)
	}

	return s, nil
}

func resolveSpecPath(fromSpec, rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}
	return filepath.Join(filepath.Dir(fromSpec), rel)
}

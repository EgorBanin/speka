package html

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/egorbanin/speka/speka"
	"github.com/hjson/hjson-go/v4"
)

//go:embed tpl/*.html
var tplFS embed.FS

type Generator struct {
	tpl *template.Template
}

func NewGenerator(tpl *template.Template) *Generator {
	return &Generator{tpl: tpl}
}

func CreateGenerator() (*Generator, error) {
	t, err := template.ParseFS(tplFS, "tpl/*.html")
	if err != nil {
		return nil, err
	}

	return NewGenerator(t), nil
}

func (g *Generator) Html(s speka.Speka, w io.Writer) error {
	return g.html(s, w, defaultServiceLinks(s.Services), "")
}

func (g *Generator) html(s speka.Speka, w io.Writer, services []serviceView, prefix string) error {
	names := make([]string, 0, len(s.Methods))
	for name := range s.Methods {
		names = append(names, name)
	}
	sort.Strings(names)

	methods := make([]methodView, 0, len(names))
	menu := make(menu, 0, len(services)+len(names))
	for _, svc := range services {
		menu = append(menu, menuItem{
			Text: svc.Prefix,
			Href: svc.Href,
		})
	}
	for _, name := range names {
		m := s.Methods[name]
		displayName := joinURL(prefix, name)
		id := methodID(displayName)

		params, err := nodeFields(displayName, "rq", m.Rq)
		if err != nil {
			return err
		}
		response, err := nodeFields(displayName, "rs", m.Rs)
		if err != nil {
			return err
		}

		methods = append(methods, methodView{
			ID:       id,
			Name:     displayName,
			Desc:     m.Desc,
			Params:   params,
			Response: response,
			Errors:   m.Errors,
		})
		menu = append(menu, menuItem{
			Text: displayName,
			Href: "#" + id,
		})
	}

	return g.tpl.ExecuteTemplate(w, "layout.html", layout{
		Name:     s.Name,
		Desc:     s.Desc,
		Menu:     menu,
		Services: services,
		Methods:  methods,
	})
}

func defaultServiceLinks(services map[string]string) []serviceView {
	prefixes := make([]string, 0, len(services))
	for prefix := range services {
		prefixes = append(prefixes, prefix)
	}
	sort.Strings(prefixes)

	links := make([]serviceView, 0, len(prefixes))
	for _, prefix := range prefixes {
		links = append(links, serviceView{
			Prefix: prefix,
			Href:   htmlFileName(services[prefix]),
		})
	}
	return links
}

func joinURL(prefix, path string) string {
	if prefix == "" {
		return path
	}

	joined := prefix
	if path != "" {
		joined = strings.TrimRight(prefix, "/") + "/" + strings.TrimLeft(path, "/")
	}
	if joined != "" && !strings.HasPrefix(joined, "/") {
		return "/" + joined
	}
	return joined
}

func htmlFileName(specPath string) string {
	base := filepath.Base(specPath)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	if name == "" {
		name = "spec"
	}
	return name + ".html"
}

func nodeFields(name, part string, node *hjson.Node) ([]*speka.Property, error) {
	if node == nil {
		return nil, nil
	}

	p, err := speka.ParseProperty(part, node)
	if err != nil {
		return nil, fmt.Errorf("speka.ParseProperty %s %s: %w", name, part, err)
	}

	if p.Kind == speka.KindObject {
		return p.Properties, nil
	}

	return []*speka.Property{p}, nil
}

var (
	nonID      = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)
	trimDashes = regexp.MustCompile(`^-+|-+$`)
)

func methodID(name string) string {
	id := trimDashes.ReplaceAllString(nonID.ReplaceAllString(name, "-"), "")
	if id == "" {
		return "method"
	}
	if id[0] >= '0' && id[0] <= '9' {
		return "m-" + id
	}
	return id
}

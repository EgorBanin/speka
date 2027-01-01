package html

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHtmlDir(t *testing.T) {
	dir := t.TempDir()
	specDir := filepath.Join(dir, "specs")
	require.NoError(t, os.Mkdir(specDir, 0o755))

	require.NoError(t, os.WriteFile(filepath.Join(specDir, "api.json5"), []byte(`{
    name: "api",
    services: {
        "/subapi": "subapi.json5"
    }
}`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(specDir, "subapi.json5"), []byte(`{
    name: "subapi",
    methods: {
        "/method1": {
            rq: { "id": "1" },
            rs: { "ok": true }
        }
    }
}`), 0o644))

	g, err := CreateGenerator()
	require.NoError(t, err)

	outDir := filepath.Join(dir, "api")
	require.NoError(t, g.HtmlDir(filepath.Join(specDir, "api.json5"), outDir))

	index, err := os.ReadFile(filepath.Join(outDir, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(index), `href="subapi.html"`)
	assert.Contains(t, string(index), `/subapi`)

	subapi, err := os.ReadFile(filepath.Join(outDir, "subapi.html"))
	require.NoError(t, err)
	assert.Contains(t, string(subapi), `/subapi/method1`)
	assert.False(t, strings.Contains(string(subapi), `href="subapi.html"`))
}

func TestHtmlDirNestedServices(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "api.json5"), []byte(`{
    services: {
        "/subapi": "nested/subapi.json5"
    }
}`), 0o644))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "nested"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "nested", "subapi.json5"), []byte(`{
    services: {
        "/inner": "inner.json5"
    }
}`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "nested", "inner.json5"), []byte(`{
    methods: {
        "/ping": { rs: "pong" }
    }
}`), 0o644))

	g, err := CreateGenerator()
	require.NoError(t, err)

	outDir := filepath.Join(dir, "out")
	require.NoError(t, g.HtmlDir(filepath.Join(dir, "api.json5"), outDir))

	index, err := os.ReadFile(filepath.Join(outDir, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(index), `href="subapi.html"`)

	subapi, err := os.ReadFile(filepath.Join(outDir, "subapi.html"))
	require.NoError(t, err)
	assert.Contains(t, string(subapi), `href="inner.html"`)
	assert.Contains(t, string(subapi), `/subapi/inner`)

	inner, err := os.ReadFile(filepath.Join(outDir, "inner.html"))
	require.NoError(t, err)
	assert.Contains(t, string(inner), `/subapi/inner/ping`)
}

func TestHtmlDirServiceMethodPrefix(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "api.json5"), []byte(`{
    services: {
        "/mod1": "mod1.json5"
    }
}`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "mod1.json5"), []byte(`{
    methods: {
        "/a": {
            rq: { "foo": true },
            rs: { "bar": 123 }
        }
    }
}`), 0o644))

	g, err := CreateGenerator()
	require.NoError(t, err)

	outDir := filepath.Join(dir, "out")
	require.NoError(t, g.HtmlDir(filepath.Join(dir, "api.json5"), outDir))

	mod1, err := os.ReadFile(filepath.Join(outDir, "mod1.html"))
	require.NoError(t, err)
	assert.Contains(t, string(mod1), `<h2>/mod1/a</h2>`)
	assert.Contains(t, string(mod1), `href="#mod1-a"`)
}

func TestHtmlDirServicePrefixWithoutLeadingSlash(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "api.json5"), []byte(`{
    services: {
        "mod1": "mod1.json5"
    }
}`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "mod1.json5"), []byte(`{
    methods: {
        "/a": {
            rq: { "foo": true },
            rs: { "bar": 123 }
        }
    }
}`), 0o644))

	g, err := CreateGenerator()
	require.NoError(t, err)

	outDir := filepath.Join(dir, "out")
	require.NoError(t, g.HtmlDir(filepath.Join(dir, "api.json5"), outDir))

	mod1, err := os.ReadFile(filepath.Join(outDir, "mod1.html"))
	require.NoError(t, err)
	assert.Contains(t, string(mod1), `<h2>/mod1/a</h2>`)
	assert.Contains(t, string(mod1), `href="#mod1-a"`)
	assert.False(t, strings.Contains(string(mod1), `<h2>mod1/a</h2>`))
}

package generator

import (
	"archive/zip"
	"bytes"
	"embed"
	"encoding/json/v2"
	"net/http"
	"text/template"
)

//go:embed templates/*.tmpl
var templates embed.FS

type GeneratorHandler struct {
	templates *template.Template
}

type Request struct {
	DirName    string `json:"dirName"`
	ModuleName string `json:"moduleName"`
	Version    string `json:"version"`
}

func NewGeneratorHandler() (*GeneratorHandler, error) {
	tmpl, err := template.ParseFS(templates, "templates/*.tmpl")
	if err != nil {
		return nil, err
	}

	return &GeneratorHandler{
		templates: tmpl,
	}, nil
}

func (h *GeneratorHandler) GenerateProject(w http.ResponseWriter, r *http.Request) error {
	var request Request
	if err := json.UnmarshalRead(r.Body, &request); err != nil {
		return err
	}

	var buf bytes.Buffer
	zipWriter := zip.NewWriter(&buf)

	mainFile, err := zipWriter.Create("main.go")
	if err != nil {
		return err
	}

	if err := h.templates.ExecuteTemplate(mainFile, "main.go.tmpl", &request); err != nil {
		return err
	}

	modFile, err := zipWriter.Create("go.mod")
	if err != nil {
		return err
	}

	if err := h.templates.ExecuteTemplate(modFile, "go.mod.tmpl", &request); err != nil {
		return err
	}

	if err := zipWriter.Close(); err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="generated.zip"`)

	w.Write(buf.Bytes())

	return nil
}

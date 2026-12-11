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

	if err := h.createFileInZip("main.go", "main.go.tmpl", zipWriter, request); err != nil {
		return err
	}

	if err := h.createFileInZip("go.mod", "go.mod.tmpl", zipWriter, request); err != nil {
		return err
	}

	if err := h.createFileInZip("/config/config.go", "config.go.tmpl", zipWriter, request); err != nil {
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

func (h *GeneratorHandler) createFileInZip(fileName, templateName string, zipWriter *zip.Writer, request Request) error {
	file, err := zipWriter.Create(fileName)
	if err != nil {
		return err
	}

	if err := h.templates.ExecuteTemplate(file, templateName, &request); err != nil {
		return err
	}

	return nil
}

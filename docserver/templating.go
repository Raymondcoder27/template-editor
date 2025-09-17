package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/SebastiaanKlippert/go-wkhtmltopdf"
)

type TemplateRequest struct {
	HTML     string         `json:"html"`
	Model    map[string]any `json:"model"`
	Output   string         `json:"output"`
	Settings map[string]any `json:"settings"`
}

type StylesRequest struct {
	Styles string `json:"styles"`
}

// Directories (cross-platform safe)
var (
	templatesDir = "templates"
	stylesDir    = "styles"
)

func (r TemplateRequest) Validate() error {
	if r.HTML == "" {
		return errors.New("html is required")
	}
	if r.Model == nil {
		return errors.New("data is required")
	}
	return nil
}

func HandleTemplate(w http.ResponseWriter, r *http.Request) error {
	var request TemplateRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		return err
	}

	err = request.Validate()
	if err != nil {
		return err
	}

	output := request.Output
	if output == "" {
		output = "html"
	}

	funcMap := template.FuncMap{
		"repeat": strings.Repeat,
		"upper":  strings.ToUpper,
		"lower":  strings.ToLower,
		"add":    func(a, b int) int { return a + b },
		"len": func(i interface{}) int {
			if i == nil {
				fmt.Println("nil")
				return 0
			}
			if s, ok := i.(string); ok {
				return len(s)
			}
			if s, ok := i.([]interface{}); ok {
				return len(s)
			}
			return 0
		},
	}

	tmpl, err := template.New("test").Funcs(funcMap).Parse(request.HTML)
	if err != nil {
		return err
	}

	data := request.Model

	if output == "html" {
		err = tmpl.Execute(w, data)
		if err != nil {
			return err
		}
		return nil
	}

	var tpl bytes.Buffer
	if err := tmpl.Execute(&tpl, data); err != nil {
		return err
	}

	html := tpl.String()
	page := wkhtmltopdf.NewPageReader(strings.NewReader(html))

	pdfGenerator, err := wkhtmltopdf.NewPDFGenerator()
	if err != nil {
		return err
	}

	settings := request.Settings

	orientation := wkhtmltopdf.OrientationPortrait
	if settings["orientation"] == "landscape" {
		orientation = wkhtmltopdf.OrientationLandscape
	}

	pageSize := wkhtmltopdf.PageSizeA4
	if settingsPageSize, ok := settings["pageSize"].(string); ok {
		pageSize = settingsPageSize
	}
	pdfGenerator.PageSize.Set(pageSize)

	marginLeft, ok := settings["marginLeft"].(float64)
	if !ok {
		marginLeft = 15
	}
	marginRight, ok := settings["marginRight"].(float64)
	if !ok {
		marginRight = 15
	}
	marginTop, ok := settings["marginTop"].(float64)
	if !ok {
		marginTop = 15
	}
	marginBottom, ok := settings["marginBottom"].(float64)
	if !ok {
		marginBottom = 15
	}

	pdfGenerator.MarginTop.Set(uint(marginTop))
	pdfGenerator.MarginBottom.Set(uint(marginBottom))
	pdfGenerator.MarginRight.Set(uint(marginRight))
	pdfGenerator.MarginLeft.Set(uint(marginLeft))

	pdfGenerator.Orientation.Set(orientation)
	pdfGenerator.AddPage(page)

	err = pdfGenerator.Create()
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Write(pdfGenerator.Bytes())

	return nil
}

func HandleSaveTemplate(w http.ResponseWriter, r *http.Request) error {
	name := r.PathValue("name")
	if name == "" {
		return errors.New("name is required")
	}

	file, err := os.Create(filepath.Join(templatesDir, name+".json"))
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, r.Body)
	if err != nil {
		http.Error(w, "Failed to write request body to file", http.StatusInternalServerError)
		return nil
	}

	response := map[string]string{"message": "saved"}
	marshaled, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "Failed to marshal response", http.StatusInternalServerError)
		return nil
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(marshaled)

	return nil
}

func HandleGetTemplate(w http.ResponseWriter, r *http.Request) error {
	name := r.PathValue("name")
	if name == "" {
		return errors.New("name is required")
	}

	file, err := os.Open(filepath.Join(templatesDir, name+".json"))
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	var request map[string]any
	err = decoder.Decode(&request)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(request)

	return nil
}

func HandleListTemplates(w http.ResponseWriter, r *http.Request) error {
	files, err := os.ReadDir(templatesDir)
	if err != nil {
		return err
	}

	var names []string
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		if strings.HasSuffix(file.Name(), ".json") {
			names = append(names, file.Name()[:len(file.Name())-5])
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(names)

	return nil
}

func HandleGetStyles(w http.ResponseWriter, r *http.Request) error {
	name := r.PathValue("name")
	if name == "" {
		return errors.New("name is required")
	}

	path := filepath.Join(stylesDir, name+".css")
	stat, err := os.Stat(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	if os.IsNotExist(err) {
		file, err := os.Create(path)
		if err != nil {
			return err
		}
		defer file.Close()
		file.WriteString("")
		w.Header().Set("Content-Type", "text/css")
		w.Write([]byte(""))
		return nil
	}

	if stat.IsDir() {
		return errors.New("name is not a file")
	}

	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	var buf bytes.Buffer
	_, err = io.Copy(&buf, file)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "text/css")
	w.Write(buf.Bytes())

	return nil
}

func HandleAddStyles(w http.ResponseWriter, r *http.Request) error {
	name := r.PathValue("name")
	if name == "" {
		return errors.New("name is required")
	}

	var request StylesRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		return err
	}

	if request.Styles == "" {
		return errors.New("styles is required")
	}

	path := filepath.Join(stylesDir, name+".css")
	file, err := os.Create(path) // os.Create truncates automatically
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(request.Styles)
	if err != nil {
		return err
	}

	response := map[string]string{"message": "saved"}
	marshaled, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "Failed to marshal response", http.StatusInternalServerError)
		return nil
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(marshaled)

	return nil
}

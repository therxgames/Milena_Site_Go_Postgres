package utils

import (
	"bytes"
	"html/template"
	"log"
)

func RenderTemplate(fileUrl string, dataItems any) ([]byte, error) {
	var buf bytes.Buffer
	tmpl, err := template.ParseFiles(fileUrl)

	if err != nil {
		log.Printf("Ошибка парсинга шаблона %s: %v", fileUrl, err)
		return nil, err
	}

	if err := tmpl.Execute(&buf, dataItems); err != nil {
		log.Printf("Ошибка рендеринга шаблона: %v", err)
		return nil, err
	}

	return buf.Bytes(), nil
}

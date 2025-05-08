package entities

import "html/template"

type PageData struct {
	PageModel interface{}
	CSRFField template.HTML
}

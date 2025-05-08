package controllers

import (
	"errors"
	"fmt"
	"github.com/DaeMon87/coretoolkit/src/logger"
	"github.com/DaeMon87/ntz/src/config"
	"github.com/DaeMon87/ntz/src/constants"
	"github.com/DaeMon87/ntz/src/entities"
	"github.com/NYTimes/gziphandler"
	"github.com/gorilla/mux"
	"html/template"
	"net/http"
	"reflect"
	"strings"
	"time"
)

type HandleFunction func(http.ResponseWriter, *http.Request)

type SiteController struct {
	config    config.NtzConfig
	logger    logger.Logger
	templates *template.Template
	router    *mux.Router
}

func Init(config config.NtzConfig, logger logger.Logger) (*SiteController, error) {

	// Parse all templates and create function allowing maps to be passed as models
	templates := template.Must(template.New("").Funcs(template.FuncMap{
		"Now": func() string { return fmt.Sprintf("%d", time.Now().Unix()) },
		"dict": func(values ...interface{}) (map[string]interface{}, error) {
			if len(values) == 0 {
				return nil, errors.New("invalid dict call")
			}

			dict := make(map[string]interface{})

			for i := 0; i < len(values); i++ {
				key, isset := values[i].(string)
				if !isset {
					if reflect.TypeOf(values[i]).Kind() == reflect.Map {
						m := values[i].(map[string]interface{})
						for i, v := range m {
							dict[i] = v
						}
					} else {
						return nil, errors.New("dict values must be maps")
					}
				} else {
					i++
					if i == len(values) {
						return nil, errors.New("specify the key for non array values")
					}
					dict[key] = values[i]
				}

			}
			return dict, nil
		},
		"Capitalise": func(s string) string { return strings.ToUpper(s[:1]) + s[1:] },
	}).ParseGlob(constants.RouterPathTemplates))

	return &SiteController{
		config:    config,
		logger:    logger,
		templates: templates,
	}, nil
}

func (sc *SiteController) Start() {
	sc.logger.Info("Listening on Web port ", sc.config.Core.ListeningPort)
	address := fmt.Sprintf("0.0.0.0:%s", sc.config.Core.ListeningPort)

	sc.createWebsiteRouter()

	http.Handle("/", sc.router)
	_ = http.ListenAndServe(address, nil)
}

func (sc *SiteController) createWebsiteRouter() {
	sc.router = mux.NewRouter()

	sc.router.Handle("/", sc.webHandlers(sc.homeHandler))
	handleFilePath(sc.router, constants.RouterPathURLAssets, constants.RouterPathFileAssets)
}

func (sc *SiteController) webHandlers(h HandleFunction) http.Handler {
	return gziphandler.GzipHandler(sc.logHandler(h))
}

func handleFilePath(r *mux.Router, prefix string, directory string) {
	r.PathPrefix(prefix).Handler(gziphandler.GzipHandler(http.StripPrefix(prefix, neuterDirectoryBrowsing(http.FileServer(http.Dir(directory))))))
}

func neuterDirectoryBrowsing(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.Path) == 0 || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}

		//addHeaderSecurityItems(w, r)
		next.ServeHTTP(w, r)
	})
}

func (sc *SiteController) logHandler(h HandleFunction) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sc.logger.Info(logger.INFO, r.RequestURI, nil)
		h(w, r)
	}
}

func (sc *SiteController) renderTemplate(w http.ResponseWriter, r *http.Request, tmpl string, data interface{}) {
	//addHeaderSecurityItems(w, r)
	p := &entities.PageData{}
	p.PageModel = data

	err := sc.templates.ExecuteTemplate(w, tmpl, p)
	if err != nil {
		sc.logger.Error("Error occurred loading page template", err)
	}
}

func (sc *SiteController) homeHandler(w http.ResponseWriter, r *http.Request) {

	template := constants.RouterTemplateHome

	var p config.NtzConfig

	sc.renderTemplate(w, r, template, p)
}

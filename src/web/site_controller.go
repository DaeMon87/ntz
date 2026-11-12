package web

import (
	"github.com/DaeMon87/coretoolkit/logger"
	"github.com/DaeMon87/ntz/src/config"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/gofiber/template/html/v3"
)

type SiteController struct {
	config config.NtzConfig
	logger logger.Logger
	engine *html.Engine
	app    *fiber.App
}

func InitSiteController(config config.NtzConfig, logger logger.Logger) (*SiteController, error) {

	return &SiteController{
		config: config,
		logger: logger,
	}, nil
}

func (sc *SiteController) Start() {
	sc.logger.Info("Listening on Web port ", sc.config.Core.ListeningPort)

	sc.engine = html.New(RouterEngineDirectory, RouterEngineExtension)

	// Create app
	sc.app = fiber.New(fiber.Config{
		Views: sc.engine,
	})

	sc.createWebsiteRouter()

	// Start app
	err := sc.app.Listen(":" + sc.config.Core.ListeningPort)
	if err != nil {
		return
	}
}

func (sc *SiteController) createWebsiteRouter() {

	// Configure app
	// v2: sc.app.Static("/", "./public")
	sc.app.Use("/", static.New("./public"))

	// TODO: Routing REST
	//app.Get("/api/tasks", controllers.FetchTasks)
	//app.Post("/api/tasks", controllers.CreateTask)
	//app.Get("/api/tasks/:id", controllers.FetchTask)
	//app.Delete("/api/tasks/:id", controllers.DeleteTask)

	frontendRoutes := []string{
		"/",
		"/tracks",
		"/tracks/:id",
		"/albums",
		"/albums/:id",
		"/artists",
		"/artists/:id",
		"/genres",
		"/grab",
		"/statistics",
		"/settings",
		"/about",
		"/library",
	}

	for _, route := range frontendRoutes {
		sc.app.Get(route, sc.ViewHome)
	}
}

// ViewHome React Application Root Page
func (sc *SiteController) ViewHome(c fiber.Ctx) error {
	return c.Render("index", fiber.Map{})
}

package main

import (
	"flag"
	"fmt"
	"github.com/DaeMon87/coretoolkit/src/logger"
	cfg "github.com/DaeMon87/ntz/src/config"
	"github.com/DaeMon87/ntz/src/controllers"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"log"
	"os"
)

func main() {

	prefix := flag.String("config", "", "Config Override File")
	flag.Parse()

	config, err := cfg.LoadConfig(os.Args[0], *prefix)
	if err != nil {
		log.Fatal("Configuration error:", err)
	}

	logLevel := cfg.GetLogLevel()

	sLogger := logger.NewStdLogger(logLevel)
	sLogger.Info(fmt.Sprintf("%s Starting up...", config.Core.ApplicationName))

	//controller, err := controllers.Init(config, sLogger)
	//if err != nil {
	//	sLogger.Error("Controller Startup Error:", err)
	//}
	//
	//controller.Start()

	engine := html.New("./views", ".tmpl")

	// Create app
	app := fiber.New(fiber.Config{
		Views: engine,
	})

	// Configure app
	app.Static("/", "./public")

	// TODO: Routing REST
	//app.Get("/api/tasks", controllers.FetchTasks)
	//app.Post("/api/tasks", controllers.CreateTask)
	//app.Get("/api/tasks/:id", controllers.FetchTask)
	//app.Delete("/api/tasks/:id", controllers.DeleteTask)

	frontendRoutes := []string{
		"/",
		"/about",
	}

	for _, route := range frontendRoutes {
		app.Get(route, controllers.Home)
	}

	// Start app
	err = app.Listen(":" + config.Core.ListeningPort)
	if err != nil {
		return
	}
}

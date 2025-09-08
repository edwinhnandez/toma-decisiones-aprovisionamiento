package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"toma-decisiones-aprovisionamiento/internal/config"
	"toma-decisiones-aprovisionamiento/internal/database"
	"toma-decisiones-aprovisionamiento/internal/repository"
	"toma-decisiones-aprovisionamiento/internal/router"
	"toma-decisiones-aprovisionamiento/internal/service"
)

func main() {
	// Cargar configuración
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Error al cargar configuración: %v", err)
	}

	// Conectar a la base de datos
	if err := database.Connect(cfg); err != nil {
		log.Fatalf("Error al conectar a la base de datos: %v", err)
	}
	defer database.Close()

	// Inicializar repositorios
	criterioDecisionRepo := repository.NewCriterioDecisionRepository(database.GetDB())
	tomaDecisionesRepo := repository.NewTomaDecisionesRepository(database.GetDB())

	// Inicializar servicios
	criterioDecisionService := service.NewCriterioDecisionService(criterioDecisionRepo)
	eventService := service.NewEventService(cfg.EventService.URL)
	tomaDecisionesService := service.NewTomaDecisionesService(tomaDecisionesRepo, eventService)

	// Configurar rutas
	appRouter := router.NewRouter(criterioDecisionService, tomaDecisionesService)
	router := appRouter.SetupRoutes()

	// Configurar servidor
	serverAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)

	log.Printf("Iniciando servidor en %s", serverAddr)
	log.Printf("Entorno: %s", cfg.Env)
	log.Printf("Base de datos: %s:%d/%s", cfg.Database.Host, cfg.Database.Port, cfg.Database.Name)

	// Canal para manejar señales del sistema
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Iniciar servidor en una goroutine
	go func() {
		if err := router.Run(serverAddr); err != nil {
			log.Fatalf("Error al iniciar servidor: %v", err)
		}
	}()

	// Esperar señal de terminación
	<-sigChan
	log.Println("Recibida señal de terminación, cerrando servidor...")
}

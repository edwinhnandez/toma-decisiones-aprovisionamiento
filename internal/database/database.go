package database

import (
	"database/sql"
	"fmt"
	"log"

	"toma-decisiones-aprovisionamiento/internal/config"

	_ "github.com/lib/pq"
)

// DB es la instancia global de la base de datos
var DB *sql.DB

// Connect establece la conexión con la base de datos
func Connect(cfg *config.Config) error {
	dbURL := cfg.GetDatabaseURL()

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return fmt.Errorf("error al abrir la conexión a la base de datos: %w", err)
	}

	// Verificar la conexión
	if err := db.Ping(); err != nil {
		return fmt.Errorf("error al hacer ping a la base de datos: %w", err)
	}

	// Configurar pool de conexiones
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	DB = db
	log.Println("Conexión a la base de datos establecida exitosamente")
	return nil
}

// Close cierra la conexión con la base de datos
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// GetDB retorna la instancia de la base de datos
func GetDB() *sql.DB {
	return DB
}

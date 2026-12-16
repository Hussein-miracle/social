package main

import (
	"log"

	"github.com/social/internal/db"
	"github.com/social/internal/env"
	"github.com/social/internal/store"
)

func main() {
	cfg := config{
		addr: ":" + env.GetString("PORT","8080"),
		db: databaseConfig{
			addr: env.GetString("DB_URL",""),
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNECTIONS",30),
			maxIdleConns: env.GetInt("DB_MAX_IDLE_CONNECTIONS",30),
			maxIdleTime: env.GetString("DB_MAX_IDLE_TIME","15m"),
		},
	}

	db,err  :=  db.New(cfg.db.addr,cfg.db.maxOpenConns,cfg.db.maxIdleConns,cfg.db.maxIdleTime)

	if err != nil {
		log.Panic(err)
	}

	defer db.Close()

	log.Printf("Database connection successful")


	store := store.NewPostgresStorage(db)
	app := application{
		config: cfg,
		storage:store,
	}


	mux := app.mount()

	if err := app.run(mux); err != nil {
		log.Fatal(err)
	}
}
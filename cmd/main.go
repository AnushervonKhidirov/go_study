package main

import (
	"context"
	"fmt"
	"log"
	"task_tracker/internal/config"
	"task_tracker/internal/db"
)

func main() {
	ctx := context.Background()
	cfg := config.InitConfig()

	conn, err := db.Connect(&ctx, cfg)

	if err != nil {
		log.Fatalln(err)
	}

	query := db.NewQuery(conn)

	task, err := query.GetTasks(&ctx, 2)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(task)
	}

	// repos := repository.NewRepository(db)
	// services := service.NewService(repos)
	// handlers := handler.NewHandler(services)

	// r := routes.InitRoutes(handlers)
	// err = http.ListenAndServe(cfg.Address, chi.NewRouter())

	// if err != nil {
	// 	fmt.Println(err)
	// }
}

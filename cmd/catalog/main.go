package main

import (
	"context"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
)

type service struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func main() {
	// create postgresSQL connection pool
	pool, err := pgxpool.New(context.Background(), "postgres://homefix:homefix@localhost:5435/homefix?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()

	// check if postgres is reachable
	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal(err)
	}

	app := fiber.New()

	app.Get("/services", func(c fiber.Ctx) error {
		rows, err := pool.Query(context.Background(), "SELECT id, name FROM services ORDER BY id")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
		}

		defer rows.Close() // release query resources when its finished

		list := []service{}

		for rows.Next() {
			var s service

			if err := rows.Scan(&s.ID, &s.Name); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
			}

			list = append(list, s)
		}

		// check if any error is there while we read the rows

		if err := rows.Err(); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "database error"})
		}

		return c.JSON(list)

	})

	// start our http server on one particular port: 3002
	log.Fatal(app.Listen(":3002"))
}

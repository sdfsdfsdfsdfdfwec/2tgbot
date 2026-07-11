package main

import (
	"log"
	"net/http"
	"os"

	"funtime-telegram-bot/internal/api"
	"funtime-telegram-bot/internal/bot"

	"github.com/gofiber/fiber/v2"
)

func main() {
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if botToken == "" {
		botToken = "8861606089:AAGLNm7jr9Tc2qSowp2T0_l4Ls4yC7t53ow"
	}

	backendURL := os.Getenv("BACKEND_URL")
	if backendURL == "" {
		backendURL = "http://localhost:3000"
	}

	apiClient := api.NewClient(backendURL)

	tgBot, err := bot.New(botToken, apiClient)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}

	go tgBot.Start()

	app := fiber.New()

	app.Post("/internal/notify", func(c *fiber.Ctx) error {
		type Notification struct {
			UserID  int64  `json:"user_id"`
			Message string `json:"message"`
		}

		var notif Notification
		if err := c.BodyParser(&notif); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
		}

		tgBot.SendNotification(notif.UserID, notif.Message)
		return c.JSON(fiber.Map{"success": true})
	})

	app.Get("/internal/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	go func() {
		log.Printf("Internal API starting on port %s", port)
		if err := app.Listen(":" + port); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Internal API error: %v", err)
		}
	}()

	select {}
}

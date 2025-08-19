package main

import (
	"os"

	"github.com/crisp-im/go-crisp-api/crisp/v3"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	consoleWriter := zerolog.ConsoleWriter{Out: os.Stdout}
	log.Logger = zerolog.New(consoleWriter).With().Timestamp().Logger()

	err := godotenv.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Error loading .env file")
	}

	//log.Info().Str("IDENTIFIER", os.Getenv("CRISP_IDENTIFIER")).Str("KEY", os.Getenv("CRISP_KEY")).Msg("Auth")

	client := crisp.New()
	client.AuthenticateTier("plugin", os.Getenv("CRISP_IDENTIFIER"), os.Getenv("CRISP_KEY"))

	// ::TODO:: pagination support
	websites, _, err := client.Plugin.ListAllConnectWebsites(1, false)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to list websites")
	}

	for _, w := range *websites {
		backuper := &Website{ID: *w.WebsiteID, client: client}
		backuper.backup()
	}

	log.Info().Msg("Done")
}

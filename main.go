package nlpbot

import (
	"fmt"
	"os"
	"context"
	"log"

	// godotenv loads environment variables from a .env file into the process
	"github.com/joho/godotenv"

	// slacker is a Go library for building Slack bots easily
	"github.com/shomali11/slacker"
)

// printCommandEvents listens for command-related events and logs them to the console
// It runs in a separate goroutine to track analytics of how users interact with the bot
func printCommandEvents(analyticsChannel <-chan *slacker.CommandEvent) {
	for event := range analyticsChannel {
		fmt.Println("Command Events")
		fmt.Println(event.Timestamp) // Time of the event
		fmt.Println(event.Command)    // Command that was triggered
		fmt.Println("event.Event") // Event details (string literal; likely a bug, should be event.Event)
		fmt.Println()
	}
}
func main() {
	// Load environment variables from .env file
	// Expected variables: SLACK_BOT_TOKEN and SLACK_APP_TOKEN
	godotenv.Load(".env")

	// Initialize a new Slack bot client with tokens from the environment
	bot := slacker.NewClient(
		os.Getenv("SLACK_BOT_TOKEN"), // Bot User OAuth Token
		 os.Getenv("SLACK_APP_TOKEN"),  // App-Level Token
	)

	// Start a background goroutine to print command events (for debugging/analytics)
	go printCommandEvents(bot.CommandEvents())


	// Define a new Slack command:
	// Example: "query for bot - Who is the president of Nigeria"
	bot.Command("query for bot - <message>", &slacker.CommandDefinition{
		Description: "Send any question to wolfram", // What the command does
		Example: "Who is the president of india",
		Handler: func(botCtx slacker.BotContext, request slacker.Request, response slacker.ResponseWriter) {
			// Extract the user message after the "query for bot -" part
			query := request.Param("message")
		}
	})

	// Create a context to manage bot lifecycle and allow graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start the bot and listen for incoming messages/commands on Slack
	err := bot.Listen(ctx)
	if err != nil {
		log.Fatal(err) // Log fatal error if bot fails to start
	}
}
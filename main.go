package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/Edw590/go-wolfram"
	"github.com/tidwall/gjson"
	// godotenv loads environment variables from a .env file into the process
	"github.com/joho/godotenv"

	// slacker is a Go library for building Slack bots easily
	"github.com/shomali11/slacker"

	witai "github.com/wit-ai/wit-go/v2"
)

var wolframClient *wolfram.Client // Global variable to hold Wolfram client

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

	// Initialize the Wit.ai and Wolfram Alpha clients with their respective tokens
	client := witai.NewClient(os.Getenv("WIT_AI_TOKEN"))
	wolframClient = &wolfram.Client{AppID: os.Getenv("WOLFRAM_APP_ID")}

	// Start a background goroutine to print command events (for debugging/analytics)
	go printCommandEvents(bot.CommandEvents())


	// Define a new Slack command:
	// Example: "query for bot - Who is the president of Nigeria"
	bot.Command("query for bot - <message>", &slacker.CommandDefinition{
		Description: "Send any question to wolfram", // What the command does
		Examples: []string{"Who is the president of Nigeria"},
		Handler: func(botCtx slacker.BotContext, request slacker.Request, response slacker.ResponseWriter) {
			// Extract the user message after the "query for bot -" part
			query := request.Param("message")
			// Send the query to Wit.ai for processing
			msg, _ := client.Parse(&witai.MessageRequest{
				Query: query,
			})

			// Convert the Wit.ai response to formatted JSON for easier debugging
			data, _ := json.MarshalIndent(msg, "", "    ")
			rough := string(data[:])

			// Try to extract the Wolfram search entity from Wit.ai’s response using gjson
			// NOTE: This will only work if Wit.ai was trained to return this entity
			value := gjson.Get(rough, "entities.wit$wolfram_search_query:wolfram_search_query.0.value")
			answer := value.String()

			// If Wit.ai didn’t return any entity, fall back to the original user query
			if answer == "" {
				answer = query
			}

			// Send the extracted (or fallback) query to Wolfram Alpha
			res, err := wolframClient.GetSpokentAnswerQuery(answer, wolfram.Metric, 1000)
			if err != nil {
				// Print error to console but avoid crashing the bot
				fmt.Println("Error querying Wolfram:", err)
				response.Reply("I couldn’t get an answer right now. Please try again.")
				return
			}

			// Log what Wit.ai returned for debugging purposes
			fmt.Println("Wit.ai Extracted Value:", value)

			// Send Wolfram Alpha’s spoken answer back to the Slack channel
			response.Reply(res)
		},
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
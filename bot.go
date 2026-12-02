package main

import (
	"ClotheScrape/db"
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)
// Activate discord bot to receive flagged postings that fall below the median 
func runBot(ctx context.Context, q *db.Queries, currentJob db.ScrapingQueueRow) error {
	
	//Loads env to read keys
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, falling back to system environment")
	}
	token := os.Getenv("DISCORD_KEY")
	channelId := os.Getenv("DISCORD_CHANNEL_ID")

	//Call to initalize the discord bot to send request
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		return err
	}

	//get all the values needed from the most recent process
	var FlaggedPostings []db.GetFlaggedItemRow
	FlaggedPostings, err = q.GetFlaggedItem(ctx, db.GetFlaggedItemParams{
		Brand:    currentJob.DesignerNames,
		Category: currentJob.Category,
	})
	if err != nil {
		return err
	}

	//Transform the flagged Posting that sends 
	amountFlagged := len(FlaggedPostings)
	for i, fp := range FlaggedPostings {
		messages := makeMessage(fp)
		dg.ChannelMessageSendEmbed(channelId, &messages)
		fmt.Println(i, "/", amountFlagged)
		time.Sleep(15 * time.Second)
	}

	return nil
}

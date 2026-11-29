package main

import (
	"ClotheScrape/db"
	"ClotheScrape/models"
	"database/sql"
	"encoding/json"
	"log"
	"strconv"

	"github.com/bwmarrin/discordgo"
)


func makeMessage(flaggedPosting db.GetFlaggedItemRow)(discordgo.MessageEmbed){
	return  discordgo.MessageEmbed{
			URL:         flaggedPosting.PostingUrl,
			Title:       flaggedPosting.Title + " (" + flaggedPosting.Category + ")",
			Description: "$" + strconv.Itoa(flaggedPosting.Price),
			Image: &discordgo.MessageEmbedImage{
				URL: flaggedPosting.ImageUrl,
			},
		}
}


func makePostings(h models.Hits)(db.GrailedPostingsDb){

	//Turn price drop into json string to properly place it in the database
		pd, err := json.Marshal(h.PriceDrop)
		if err != nil {
			log.Fatal(err)
		}

	posting := db.GrailedPostingsDb{
			ID:            h.ID,
			Title:         h.Title,
			DesignerNames: h.DesignerNames,
			Department:    h.Department,
			Category:      h.Category,
			CategoryPath:  h.CategoryPath,
			Sold:          strconv.FormatBool(h.Sold), //Sqlite doesnt take bool values so it must be converted to text in order to store it properly
			Price:         h.Price,
			PriceDrop:     sql.NullString{String: string(pd), Valid: len(h.PriceDrop) > 0},
			ImageUrl:      h.CoverPhoto.ImageUrl,
			PostingUrl:    "https://www.grailed.com/listings/" + strconv.Itoa(h.ID),
			Flagged:       strconv.FormatBool(false),
		}
		return posting
}
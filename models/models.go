package models


/*
	Type Results:
	Results []Results A slice that stores all the data in Results (Access at index 0)
*/

type Root struct {
	Results []Results `json:"results,omitempty"`
}

/*
	Type Results:

	Hits    []Hits Slice of all the postings collected per page
	Page    int    Current page number
	NbPages int    Max ammount of pages
	NbHits  int    Max amount of postings
	FacetStats struct {Price_i struct {Max int} } Holds the max value for the category scraped

	Facets struct {
		DesignerNames map[string]int Used to get all the brand names
		CategoryPath  map[string]int used to get all the Categorypath 
	} 

*/

type Results struct {
	Hits    []Hits `json:"hits,omitempty"`
	Page    int    `json:"page"`
	NbPages int    `json:"nbPages"`
	NbHits  int    `json:"nbHits"`

	FacetStats struct {
		Price_i struct {
			Max int `json:"max"`
		} `json:"price_i"`
	} `json:"facets_stats"`

	Facets struct {
		DesignerNames map[string]int `json:"designers.name"`
		CategoryPath  map[string]int `json:"category_path"`
	} `json:"facets"`
}


/*
	Type Hits

	ID            int     Post ID
	Title         string  Title of the post
	DesignerNames string  Brand of the piece of clothing
	Department    string  Mensware or Womensware
	Category      string  Type of clothing i.e Shirt, Hoodies ect
	CategoryPath  string  specific detail to the type of clothing i.e long sleeve, shorts sleeve 
	Sold          bool    Bool value checking if the item is sold
	Price         int     Price of clothing on the post
	PriceDrop     []int   History of price drop
	PostingUrl    string  Url to the post 
	Notified_at   string  No use yet but kept just incase
	Flagged       bool    Bool value that is set to true if the piece of clothing is a steal
*/

type Hits struct {
	ID            int    `json:"id"`
	Title         string `json:"title"`
	DesignerNames string `json:"designer_names"`
	Department    string `json:"department"`
	Category      string `json:"category"`
	CategoryPath  string `json:"category_path"`
	Sold          bool   `json:"sold"`
	Price         int    `json:"price"`
	PriceDrop     []int  `json:"price_drop"`
	PostingUrl    string
	Notified_at   string
	Flagged       bool

	CoverPhoto struct {
		ImageUrl string `json:"image_url"`
	} `json:"cover_photo"`
}


/*
	Type DiscordMessage
	Url		   string 	Holds Url to a posting
	Title	   string 	Title of a posting 
	PriceDesc  int      List the price
	Image	   *MessageEmbedImage Data neccessary for the image to render in discord 

*/



type DiscordMessage struct {
	Url		   string
	Title	   string
	PriceDesc  int
	Image	   *MessageEmbedImage 
	

}

/*
	Type MessagEmbedImage
	URL       string Image Url
	ProxyURL  string N/A
	Width     int    N/A
	Height    int    N/A

*/

type MessageEmbedImage struct {
	URL       string `json:"url"`
	ProxyURL  string `json:"proxy_url,omitempty"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
}
# Project Name

GoodGrailed is a webscraper that is able to scrape the clothing platform Grailed.com
it calculates the median of the type of clothing you are looking for and send alert
users through a discord bot:
https://discord.gg/5TKEppUcF

I was excited about making this because as a a person inn there 20s in there career
the last thing I wanna pay for is full price for clothes. So I created this AI generated free
(not to mean AI was not of use at all) as a way to check my understanding of Go and create a way to
find good quality clothes at a lower price

## Installation

1. Clone the repository:
```bash
   git clone https://github.com/JDiaz7953/GoFindThatBrand.git
   cd GoFindThatBrand
```
2. Install dependencies:
 ```bash
   # Go dependencies
   go mod tidy

   # Python dependencies (inside a venv)
   pip install playwright seleniumbase
   playwright install

   # Only if you change SQL queries (This program is using SQLite as a driver)
   go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
   sqlc generate
 ```
3. Configure environment variables:

```bash
   # Discord
   DISCORD_TOKEN=your-bot-token-here
   DISCORD_CHANNEL_ID=channel-id-for-alerts
```

## Usage

Run the main application:

```bash
go run .
```

### Example Output / Code Snippet
![discord_snippet](discord_example.png)


## Contributing

Contributions are welcome. Please open an issue first to discuss what you would like to change, or submit a pull request directly.

## License

Distributed under the [MIT](LICENSE) License.

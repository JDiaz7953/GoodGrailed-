# Project Name

GoodGrailed is a webscraper that is able to scrape the clothing platform Grailed.com
calculate the median of the type of clothing you are looking for and send alert
users through a discord bot:
https://discord.gg/5TKEppUcF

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
   ```
  ```bash
 # Python dependencies (inside a venv)
 python -m venv .venv
 .venv\Scripts\Activate.ps1
 pip install -r requirements.txt
 playwright install
   ```

 ```bash
  # Only if you change SQL queries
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



## Contributing

Contributions are welcome. Please open an issue first to discuss what you would like to change, or submit a pull request directly.

## License

Distributed under the [MIT](LICENSE) License.

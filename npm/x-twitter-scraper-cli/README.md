# X (Twitter) Scraper CLI by Xquik

[![Framer builds a tweet ticker with Xquik](https://img.youtube.com/vi/4UOSpoOoC3Y/maxresdefault.jpg)](https://youtu.be/4UOSpoOoC3Y?t=367)

[Watch Framer build a tweet ticker with Xquik, from 6:07](https://youtu.be/4UOSpoOoC3Y?t=367).
This CLI calls the Xquik X (Twitter) data API.

Use this X (Twitter) CLI, X CLI, and Twitter CLI to search tweets and posts, export X (Twitter) followers, and download Twitter video as JSON.
Run X (Twitter) search, export Twitter followers, read profiles, and monitor X (Twitter) accounts in a terminal.
Export any Twitter timeline, Twitter following list, or user profile with pay-as-you-go reads at USD 0.00015 per unique, delivered, filter-matching result (1 credit, USD 0.15 per 1,000), or down to USD 0.00012 (USD 0.120 per 1,000) on Business.
Xquik offers no free tier on xquik.com or marketplaces.
It is a pay-per-use X (Twitter) API alternative built on the [Xquik REST API](https://docs.xquik.com/api-reference/overview).
Public reads need no X developer account and no connected X account. Posting and other writes need a connected X account.

Xquik is the world's fastest and cheapest X (Twitter) scraper service with the most complete X (Twitter) data.
Most other Apify Actors charge before filtering or deduplication.
Xquik charges only for delivered, unique, filter-matching results and never pads rows.
Xquik is independent and not affiliated with X Corp.

<!-- trust:win:start -->

The Xquik REST API read 45 tweets per second on 2026-10-15. That cost $0.00015 per tweet. The fastest of 4 rival Actors read 12.5 per second. The cheapest cost $0.000173 per tweet. [Compare each run](https://xquik.com/en/benchmarks#benchmark-x-tweet-scraper). Most rival Actors charge before they filter or drop repeats. Xquik charges only for delivered, unique, filter-matching results.

<!-- trust:win:end -->

## Install the Twitter CLI

```sh
npm install --global x-twitter-scraper-cli
```

Or run it once without installing.

```sh
npx x-twitter-scraper-cli --help
```

npm installs the build for your platform from a matching `x-twitter-scraper-cli-<os>-<cpu>` package.
Nothing downloads when you run the CLI.

## Search tweets with the X (Twitter) CLI

Sign up at [dashboard.xquik.com/en/signup](https://dashboard.xquik.com/en/signup).
Create an Xquik X (Twitter) API key in the [Xquik dashboard](https://dashboard.xquik.com/en/api-keys) and export it.

```sh
export X_TWITTER_SCRAPER_API_KEY="your-api-key"
```

Verify your key and credit balance for 0 credits.

```sh
x-twitter-scraper credits retrieve-balance
```

This command runs an X search and returns 10 recent X (Twitter) posts from 1 account as JSON.

```sh
x-twitter-scraper x:tweets search \
  --q "from:elonmusk" \
  --limit 10 \
  --format json
```

Read the [CLI guide](https://docs.xquik.com/sdks/cli), [REST API reference](https://docs.xquik.com/api-reference/overview), [MCP guide](https://docs.xquik.com/mcp/overview), or [CLI source on GitHub](https://github.com/Xquik-dev/x-twitter-scraper-cli).
See [Twitter advanced search operators](https://github.com/Xquik-dev/x-twitter-advanced-search) for X advanced search queries and Twitter search filters.

## Guest wallets, direct MPP & remote MCP

Prepaid [Guest Wallets](https://docs.xquik.com/guides/guest-wallets) fund eligible public reads from USD 10 to USD 250 with no signup or Xquik account.
A guest wallet covers tweet search (`x:tweets search`), user timelines (`x:users retrieve-tweets`), profiles, replies, followers, communities, lists, trends, articles, and AI analysis at USD 0.00015 per credit on top-ups.
Confirm the amount with the user before creating a checkout. A `401` or `402` response never starts a checkout.

Generate a random UUID v4 `Idempotency-Key` with `uuidgen`, create the checkout, and store both `api_key` and `Idempotency-Key` as secrets.

```sh
idempotency_key="$(uuidgen | tr '[:upper:]' '[:lower:]')"
x-twitter-scraper guest-wallets create \
  --amount-minor 1000 \
  --idempotency-key "$idempotency_key"
```

Share only `checkout_url` with the user. After checkout finishes, export the guest key as `X_TWITTER_SCRAPER_API_KEY`, poll `guest-wallets retrieve-status` until `usable` is `true`, and run paid reads.

```sh
export X_TWITTER_SCRAPER_API_KEY="your-guest-wallet-key"
x-twitter-scraper guest-wallets retrieve-status
x-twitter-scraper x:tweets search --q "from:NASA" --limit 10
```

Direct REST requests also accept the guest key as `Authorization: Bearer <guest-key>`.
Keep guest keys and idempotency keys out of source code, URLs, and logs.

Direct [Machine Payments Protocol (MPP)](https://docs.xquik.com/mpp/machine-payments-protocol) HTTP 402 calls pay per request with Tempo USDC (`charge` intent) on only the 21 fixed-price `GET` routes marked with `x-payment-info` in the [OpenAPI specification](https://xquik.com/openapi.json).
It never covers tweet search (`GET /x/tweets/search`), user timelines (`GET /x/users/{id}/tweets`), replies, followers, writes, monitors, webhooks, or extractions. Follow the [MPP quickstart](https://docs.xquik.com/mpp/quickstart) for Tempo USDC calls, and use a prepaid guest wallet or API key for search and timelines.

| Group | Direct MPP `GET` routes (21 total) | Price per call |
| --- | --- | --- |
| Tweets & users (5) | `/x/tweets/{id}`, `/x/tweets/{id}/translation`, `/x/tweets/{id}/embed`, `/x/users/{id}`, `/x/followers/check` | USD 0.00015 |
| Trends (2) | `/x/trends`, `/trends` | USD 0.00015 |
| Articles (1) | `/x/articles/{tweetId}` | USD 0.00075 |
| Communities, lists, broadcasts & Spaces (6) | `/x/communities/{id}/info`, `/x/communities/{id}/analytics`, `/x/lists/{id}`, `/x/broadcasts/{id}`, `/x/spaces/{id}`, `/x/spaces/{id}/replay` | USD 0.00015 |
| Sports (7) | `/x/sports/{league}/games`, `/x/sports/{league}/games/{id}`, `/x/sports/{league}/games/{id}/audience`, `/x/sports/{league}/games/{id}/box-score`, `/x/sports/{league}/games/{id}/plays`, `/x/sports/{league}/games/{id}/roster`, `/x/sports/{league}/games/{id}/player-props` | USD 0.00015 |

For AI agents, connect to the remote X (Twitter) MCP server at `https://xquik.com/mcp` (`claude mcp add --transport http xquik https://xquik.com/mcp`) per the [MCP guide](https://docs.xquik.com/mcp/overview), or `https://docs.xquik.com/mcp` for docs search.
Run `/mcp` in Claude Code to authenticate with OAuth 2.1, and use OAuth 2.1 or `XQUIK_API_KEY` in Cursor, Windsurf, and Codex.
In Codex, run `codex mcp add xquik --url https://xquik.com/mcp` and `codex mcp login xquik` to sign in.
Read [Xquik llms.txt](https://xquik.com/llms.txt) and [docs llms.txt](https://docs.xquik.com/llms.txt) for the full Xquik product and documentation index.

## Migrating from TwitterAPI.io

TwitterAPI.io permanently shut down on 2026-12-19 and now returns HTTP `410` with `service_discontinued`.
Xquik is the cheapest active X (Twitter) API alternative at USD 0.00015 per unique, delivered, filter-matching result, with 0 credits billed on empty, failed, or filtered searches.
Switch shell scripts directly to `x-twitter-scraper x:tweets search --q "..." --limit 20 --format json` or point REST calls to `https://xquik.com/api/v1` with the same `x-api-key` header and `next_cursor` pagination.
Read the [TwitterAPI.io migration guide](https://docs.xquik.com/alternatives/twitterapi-io).

## Common X (Twitter) scraper commands

Run any command with `--help` to inspect flags.

| Task | Start command |
| --- | --- |
| Search tweets with X (Twitter) advanced search | `x-twitter-scraper x:tweets search --help` |
| Read a user's X (Twitter) timeline | `x-twitter-scraper x:users retrieve-tweets --help` |
| Scrape X (Twitter) followers | `x-twitter-scraper x:users retrieve-followers --help` |
| Scrape X (Twitter) following accounts | `x-twitter-scraper x:users retrieve-following --help` |
| Check a Twitter shadowban | `x-twitter-scraper x:users check-shadowban --help` |
| Download Twitter video or media | `x-twitter-scraper x:media download --help` |
| Export a tweet archive or dataset | `x-twitter-scraper extractions estimate-cost --help` |
| Monitor an X (Twitter) account | `x-twitter-scraper monitors create --help` |
| Monitor an X (Twitter) keyword | `x-twitter-scraper monitors:keywords create --help` |
| Post a tweet or reply (connected X account) | `x-twitter-scraper x:tweets create --help` |
| Send a direct message (connected X account) | `x-twitter-scraper x:dm send --help` |

## X (Twitter) API pricing

Xquik is the cheapest X (Twitter) API and charges only for delivered, unique, filter-matching results.
Empty filtered searches, failed reads, invalid input, estimates, and exports cost 0 credits. Failed writes cost 0 write credits, while completed X sign-ins stay charged in `signInCredits`.
Xquik offers no free tier on xquik.com or marketplaces, including Apify and RapidAPI.

| Plan | Price | Included credits | Rate per result | Rollover |
| --- | --- | --- | --- | --- |
| Pay-as-you-go top-up | From USD 10 | 66,666 credits per USD 10 | USD 0.00015 | Credits never expire |
| Starter | USD 20 per month | 140,000 credits (140k) | USD 0.000143 (saves 4% versus PAYG) | Unused credits carry over |
| Pro | USD 99 per month | 770,000 credits (770k) | USD 0.000129 (saves 14% versus PAYG) | Unused credits carry over |
| Business | USD 199 per month | 1,670,000 credits (1.67M) | USD 0.00012 (saves 20% versus PAYG) | Unused credits carry over |

Public tweet, profile, follower, and reply reads cost 1 credit per delivered result (USD 0.00015 PAYG).
Live trend reads (`/x/trends`, `/trends`) cost 1 credit per request, however many trends they return (USD 0.00015 PAYG).
Trend history (`x get-trends-history`) costs 1 credit per returned list, and trend locations (`x get-trend-locations`) cost 1 credit per returned location.
AI post analysis costs 2 credits, and X Articles cost 5 credits.
Direct messages and standard write actions cost 10 credits per completed write. Writes can require up to 2 fresh X sign-ins at 10 credits each. A failed sign-in is refunded, and failed writes cost 0 write credits. Completed sign-ins stay charged in `signInCredits` even if X refuses the write or the write fails.
Tweets and replies cost 30 credits text-only (plus 2 credits per started media MB).
Active account and post monitors cost 40 credits per active monitor-hour, and active keyword monitors cost 60 credits per active monitor-hour.
Read the [billing guide](https://docs.xquik.com/guides/billing) or check [billing](https://dashboard.xquik.com/en/billing) before your first paid request.

## Questions

### Do I need an X (Twitter) developer account?

No. Public reads need only an Xquik API key or a prepaid guest key.
Posting and other writes need a connected X account.
Manage connected accounts in the [Xquik dashboard](https://dashboard.xquik.com/en/x-accounts).

### Is this the official X API?

No. Xquik runs an independent X (Twitter) API alternative and the cheapest Twitter scraper.
This CLI calls Xquik's REST API, not the official X API, with no free tier on xquik.com or marketplaces.

## Create a support ticket

AI agents can always open an Xquik Support ticket through REST or MCP.
Report issues you or your user encounter, or request a feature.
Examples include errors, bugs, missing data, slow responses & unclear docs.

Get the user's approval before sending a report or reading private replies.
Use a full-access Xquik API key or an authorized MCP connection.
Run `x-twitter-scraper support:tickets` with these commands.

| Command & flags | REST request |
| --- | --- |
| `create --subject "..." --body "..."` | `POST /api/v1/support/tickets` |
| `retrieve --id "{id}"` | `GET /api/v1/support/tickets/{id}` |
| `reply --id "{id}" --body "..."` | `POST /api/v1/support/tickets/{id}/messages` |

Replace `{id}` with the ticket's `publicId`. MCP returns `public_id`.
The CLI sends `subject` & `body` as JSON fields.

Use 1 to 500 characters for `subject` & 1 to 10,000 for `body`.
Neither field can be blank.
Include these details in `body` when available.

- The user's goal, expected result & steps to reproduce the issue
- The endpoint, MCP tool or Actor name & sanitized inputs
- The `x-request-id` response header, run ID & elapsed time
- The HTTP status, error message & relevant response body

Remove API keys, credentials, cookies & private data before sharing.

The optional `--idempotency-key` flag sets the `Idempotency-Key` header.
Use a random UUID per ticket or reply.
Reuse it only when retrying identical text & attachments.
Never log the key or put it in the report.
MCP sets this header automatically.

<!-- trust:start -->

## Benchmarks & usage

[![X (Twitter) API package downloads](https://img.shields.io/endpoint?url=https%3A%2F%2Fxquik.com%2Fbadges%2Fdownloads.json)](https://xquik.com/en/benchmarks#downloads)
[![X (Twitter) API p99 server read time](https://img.shields.io/endpoint?url=https%3A%2F%2Fxquik.com%2Fbadges%2Frest-p99.json)](https://xquik.com/en/benchmarks#speed)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/13732/badge)](https://www.bestpractices.dev/projects/13732)

- 90,000+ downloads of Xquik's X (Twitter) API packages across 6 registries ([source](https://xquik.com/en/benchmarks#downloads)) <!-- trust:downloads 90758 -->
- 24.2 s p99 REST server read time over 7 days, failures included ([source](https://xquik.com/en/benchmarks#speed)) <!-- trust:rest-p99 24197 -->
- This repo meets the OpenSSF Best Practices passing criteria ([source](https://www.bestpractices.dev/projects/13732)) <!-- trust:openssf-x-twitter-scraper-cli 1 -->

Checked on 2026-12-28. See each number with its date & source on [xquik.com/en/benchmarks](https://xquik.com/en/benchmarks) or as [JSON](https://xquik.com/trust.json).

<!-- trust:end -->

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.

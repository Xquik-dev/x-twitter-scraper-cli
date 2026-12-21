# X (Twitter) Scraper CLI by Xquik

[![Framer builds a tweet ticker with Xquik](https://img.youtube.com/vi/4UOSpoOoC3Y/maxresdefault.jpg)](https://youtu.be/4UOSpoOoC3Y?t=367)

[Watch Framer build a tweet ticker with Xquik, from 6:07](https://youtu.be/4UOSpoOoC3Y?t=367).
This CLI calls the Xquik X (Twitter) data API.

Use this X (Twitter) CLI to search tweets & export X (Twitter) followers as JSON.
Run X (Twitter) search, read profiles & monitor X (Twitter) accounts in a terminal.
Pay-as-you-go reads cost $0.00015 per result.
It's a pay-per-use X (Twitter) API alternative built on the [Xquik REST API](https://docs.xquik.com/api-reference/overview).
Public reads need no X (Twitter) developer account or connected X account.

Xquik is the world's fastest and cheapest X (Twitter) scraper service with the most complete X (Twitter) data.
Most other Apify Actors charge before filtering or deduplication.
Xquik charges only for delivered, unique, filter-matching results and never pads rows.
Xquik is independent and not affiliated with X Corp.

<!-- trust:win:start -->

The Xquik REST API read 45 tweets per second on 2026-10-15. That cost $0.15 per 1,000. The fastest of 4 rival Actors read 12.5 per second. The cheapest cost $0.173 per 1,000. [Compare each run](https://xquik.com/en/benchmarks#benchmark-x-tweet-scraper). Most rival Actors charge before they filter or drop repeats. Xquik charges only for delivered, unique, filter-matching results.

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
Create an X (Twitter) API key in the [Xquik dashboard](https://dashboard.xquik.com/en/api-keys) and export it.

```sh
export X_TWITTER_SCRAPER_API_KEY="your-api-key"
```

This command returns 10 recent X (Twitter) posts from 1 account.

```sh
x-twitter-scraper x:tweets search \
  --q from:elonmusk \
  --limit 10
```

Read the [CLI guide](https://docs.xquik.com/sdks/cli), [REST API reference](https://docs.xquik.com/api-reference/overview), [MCP guide](https://docs.xquik.com/mcp/overview), [search operators](https://github.com/Xquik-dev/x-twitter-advanced-search) or [CLI source on GitHub](https://github.com/Xquik-dev/x-twitter-scraper-cli).

## Guest wallet & MPP accountless access

Prepaid [Guest Wallets](https://docs.xquik.com/guides/guest-wallets) start at $10 with no signup.
Eligible public reads cost $0.00015 per result through the Bearer flow.
Export the guest key as `X_TWITTER_SCRAPER_BEARER_TOKEN`, then check wallet status or top up.

```sh
export X_TWITTER_SCRAPER_BEARER_TOKEN="your-guest-wallet-key"
x-twitter-scraper guest-wallets retrieve-status
```

Keep guest keys out of source code, URLs, and logs.
For per-call HTTP 402 reads with Tempo USDC, follow the [MPP quickstart](https://docs.xquik.com/mpp/quickstart).
For agent clients, add `https://xquik.com/mcp` and follow the [MCP guide](https://docs.xquik.com/mcp/overview).
Read [Xquik llms.txt](https://xquik.com/llms.txt) and [docs llms.txt](https://docs.xquik.com/llms.txt) for the full Xquik product and documentation index.

## Common X (Twitter) scraper commands

Run any command with `--help` to inspect flags.

| Task | Start command |
| --- | --- |
| Search tweets with X (Twitter) advanced search | `x-twitter-scraper x:tweets search --help` |
| Read an X (Twitter) timeline | `x-twitter-scraper x:users retrieve-tweets --help` |
| Scrape X (Twitter) followers | `x-twitter-scraper x:users retrieve-followers --help` |
| Scrape X (Twitter) following | `x-twitter-scraper x:users retrieve-following --help` |
| Export a tweet archive or dataset | `x-twitter-scraper extractions estimate-cost --help` |
| Monitor an X (Twitter) account | `x-twitter-scraper monitors create --help` |
| Post a tweet or reply | `x-twitter-scraper x:tweets create --help` |

## X (Twitter) API pricing

Compare X (Twitter) API pricing & cost with pay-per-use Xquik credits.
Pay-as-you-go credits start at $10 & never expire.
Reads cost $0.00015 per returned tweet, profile, or follower.
Monthly plans start at $20 & empty filtered searches cost nothing.
Read the [billing guide](https://docs.xquik.com/guides/billing) or check [billing](https://dashboard.xquik.com/en/billing) before your first paid request.

## Questions

### Do I need an X (Twitter) developer account?

No. Public reads need only an Xquik API key and no connected X account.
Connect an X account only for write actions & private endpoints, never public reads.
Manage connected accounts in the [Xquik dashboard](https://dashboard.xquik.com/en/x-accounts).

### Is this the official X API?

No. Xquik runs an independent X (Twitter) API alternative.
This CLI calls Xquik's REST API, not the official X API.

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

- 84,000+ downloads of Xquik's X (Twitter) API packages across 6 registries ([source](https://xquik.com/en/benchmarks#downloads)) <!-- trust:downloads 84739 -->
- 24.2 s p99 REST server read time over 7 days, failures included ([source](https://xquik.com/en/benchmarks#speed)) <!-- trust:rest-p99 24197 -->
- This repo meets the OpenSSF Best Practices passing criteria ([source](https://www.bestpractices.dev/projects/13732)) <!-- trust:openssf-x-twitter-scraper-cli 1 -->

Checked on 2026-12-21. See each number with its date & source on [xquik.com/en/benchmarks](https://xquik.com/en/benchmarks) or as [JSON](https://xquik.com/trust.json).

<!-- trust:end -->

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.

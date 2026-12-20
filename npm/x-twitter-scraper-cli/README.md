# X (Twitter) Scraper CLI by Xquik

[![Framer builds a tweet ticker with Xquik](https://img.youtube.com/vi/4UOSpoOoC3Y/maxresdefault.jpg)](https://youtu.be/4UOSpoOoC3Y?t=367)\
[Watch Framer build a tweet ticker with Xquik, from 6:07](https://youtu.be/4UOSpoOoC3Y?t=367).
This CLI calls the Xquik API.

Use this Twitter CLI by Xquik to search tweets & export followers as JSON.
It runs on the [Xquik REST API](https://docs.xquik.com/api-reference/overview). Public reads need no X (Twitter) developer account.

Xquik is the world's fastest and cheapest X (Twitter) scraper service with the most complete X (Twitter) data.
Most other Apify Actors charge before filtering or deduplication.
Xquik charges only for delivered, unique, filter-matching results and never pads rows.
Xquik is independent and not affiliated with X Corp.

<!-- trust:win:start -->

The Xquik REST API read 45 tweets per second on 2026-10-15. That cost $0.15 per 1,000. The fastest of 4 rival Actors read 12.5 per second. The cheapest cost $0.173 per 1,000. [Compare each run](https://xquik.com/en/benchmarks#benchmark-x-tweet-scraper). Most rival Actors charge before they filter or drop repeats. Xquik charges only for delivered, unique, filter-matching results.

<!-- trust:win:end -->

## Install

```sh
npm install --global x-twitter-scraper-cli
```

Or run it once without installing.

```sh
npx x-twitter-scraper-cli --help
```

npm installs the build for your platform from a matching `x-twitter-scraper-cli-<os>-<cpu>` package.
Nothing downloads when you run the CLI.

## Use it

Set your API key from the [Xquik dashboard](https://dashboard.xquik.com/en/api-keys).

```sh
export X_TWITTER_SCRAPER_API_KEY="your-api-key"
```

This command returns 10 recent X (Twitter) posts from 1 account.

```sh
x-twitter-scraper x:tweets search \
  --q from:elonmusk \
  --limit 10
```

Next, read the [CLI guide](https://docs.xquik.com/sdks/cli) or the [CLI source on GitHub](https://github.com/Xquik-dev/x-twitter-scraper-cli) for every command.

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

- 80,000+ downloads of Xquik's X (Twitter) API packages across 6 registries ([source](https://xquik.com/en/benchmarks#downloads)) <!-- trust:downloads 80457 -->
- 24.2 s p99 REST server read time over 7 days, failures included ([source](https://xquik.com/en/benchmarks#speed)) <!-- trust:rest-p99 24197 -->
- This repo meets the OpenSSF Best Practices passing criteria ([source](https://www.bestpractices.dev/projects/13732)) <!-- trust:openssf-x-twitter-scraper-cli 1 -->

Checked on 2026-12-14. See each number with its date & source on [xquik.com/en/benchmarks](https://xquik.com/en/benchmarks) or as [JSON](https://xquik.com/trust.json).

<!-- trust:end -->

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.

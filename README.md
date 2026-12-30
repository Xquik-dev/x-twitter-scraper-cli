# X (Twitter) Scraper CLI by Xquik

[![Framer builds a tweet ticker with Xquik](https://img.youtube.com/vi/4UOSpoOoC3Y/maxresdefault.jpg)](https://youtu.be/4UOSpoOoC3Y?t=367)\
[Watch Framer build a tweet ticker with Xquik, from 6:07](https://youtu.be/4UOSpoOoC3Y?t=367).
This CLI calls the Xquik X (Twitter) data API.

Use this X CLI and Twitter CLI by Xquik to search tweets and posts, export Twitter followers, download Twitter video, and monitor accounts as JSON.
It runs in a terminal, shell script, or CI pipeline.
Pay-as-you-go reads cost USD 0.00015 per unique, delivered, filter-matching result, and Business plans drop that rate to USD 0.00012.
Empty searches, failed requests, and filtered-out rows cost 0 credits, and Xquik offers no free tier on xquik.com or marketplaces.
Public reads run on Xquik's own infrastructure and need no X (Twitter) developer account or connected X account.
Connected X accounts serve only posting and write actions.

Xquik is the world's fastest and cheapest X (Twitter) scraper service with the most complete X (Twitter) data.
Most other Apify Actors charge before filtering or deduplication.
Xquik charges only for delivered, unique, filter-matching results and never pads rows.
Xquik is independent and not affiliated with X Corp.

<!-- trust:win:start -->

The Xquik REST API read 45 tweets per second on 2026-10-15. That cost $0.00015 per tweet. The fastest of 4 rival Actors read 12.5 per second. The cheapest cost $0.000173 per tweet. [Compare each run](https://xquik.com/en/benchmarks#benchmark-x-tweet-scraper). Most rival Actors charge before they filter or drop repeats. Xquik charges only for delivered, unique, filter-matching results.

<!-- trust:win:end -->

## Install the Twitter CLI

Install [Node.js](https://nodejs.org) 18 or later, then install the [npm package](https://www.npmjs.com/package/x-twitter-scraper-cli).

```sh
npm install --global x-twitter-scraper-cli
```

Or run the CLI once without installing it.

```sh
npx x-twitter-scraper-cli --help
```

npm installs only the build for your platform. Nothing downloads when the CLI runs.

## Scrape tweets from the X (Twitter) CLI

Sign up at [dashboard.xquik.com/en/signup](https://dashboard.xquik.com/en/signup).
Create an Xquik X (Twitter) API key in the [Xquik dashboard](https://dashboard.xquik.com/en/api-keys) and export it.

```sh
export X_TWITTER_SCRAPER_API_KEY="your-api-key"
```

Verify your key and credit balance for 0 credits.

```sh
x-twitter-scraper credits retrieve-balance
```

This command returns 10 recent X (Twitter) posts from 1 account as JSON.

```sh
x-twitter-scraper x:tweets search \
  --q "from:elonmusk" \
  --limit 10 \
  --format json
```

Next, read the [CLI guide](https://docs.xquik.com/sdks/cli), [REST API reference](https://docs.xquik.com/api-reference/overview), [MCP guide](https://docs.xquik.com/mcp/overview), or [Twitter advanced search operators](https://github.com/Xquik-dev/x-twitter-advanced-search).

## Guest wallets, direct MPP & remote MCP

### Prepaid guest wallets

Prepaid [Guest Wallets](https://docs.xquik.com/guides/guest-wallets) fund eligible public reads from USD 10 to USD 250 with no signup or Xquik account.
A guest wallet covers tweet search (`x:tweets search`, `GET /x/tweets/search`), user timelines (`x:users retrieve-tweets`, `GET /x/users/{id}/tweets`), profiles, replies, followers, communities, lists, trends, articles, and AI analysis at USD 0.00015 per credit on top-ups.
Confirm the amount with the user before creating a checkout. A `401` or `402` response never starts a checkout.

Generate a random UUID v4 `Idempotency-Key` with `uuidgen` before calling `guest-wallets create` (`POST /api/v1/guest-wallets`).

```sh
idempotency_key="$(uuidgen | tr '[:upper:]' '[:lower:]')"
x-twitter-scraper guest-wallets create \
  --amount-minor 1000 \
  --idempotency-key "$idempotency_key"
```

Store both the returned `api_key` and `Idempotency-Key` in a secret manager, and share only `checkout_url` with the user.
After the user finishes checkout, export the guest key as `X_TWITTER_SCRAPER_API_KEY` (or pass `--api-key`), poll `guest-wallets retrieve-status` until `usable` is `true`, and run paid reads.

```sh
export X_TWITTER_SCRAPER_API_KEY="your-guest-wallet-key"
x-twitter-scraper guest-wallets retrieve-status
x-twitter-scraper x:tweets search --q "from:NASA" --limit 10
```

Add funds later with `x-twitter-scraper guest-wallets topup --amount-minor 1000 --idempotency-key "$(uuidgen | tr '[:upper:]' '[:lower:]')"`.
Direct REST requests also accept the guest key as `Authorization: Bearer <guest-key>`.
Keep guest keys and idempotency keys out of source code, URLs, and logs.
No email recovery exists, and an exact replay with the same `Idempotency-Key` is the only way to recover the initial key.

### Direct MPP HTTP 402 reads

Direct [Machine Payments Protocol (MPP)](https://docs.xquik.com/mpp/machine-payments-protocol) calls pay per request over HTTP 402 with Tempo USDC (`charge` intent) and need no account or API key.
Follow the [MPP quickstart](https://docs.xquik.com/mpp/quickstart) to pay challenges with `mppx` or raw HTTP headers.

Direct MPP HTTP 402 covers only the 21 fixed-price `GET` routes marked with `x-payment-info` in the [OpenAPI specification](https://xquik.com/openapi.json).
It never covers tweet search (`GET /x/tweets/search`), user timelines (`GET /x/users/{id}/tweets`), replies, followers, writes, monitors, webhooks, or extractions.
Use a prepaid guest wallet or an Xquik API key for search and timelines.

| Group | Direct MPP `GET` routes (21 total) | Price per call |
| --- | --- | --- |
| Tweets & users (5) | `/x/tweets/{id}`, `/x/tweets/{id}/translation`, `/x/tweets/{id}/embed`, `/x/users/{id}`, `/x/followers/check` | USD 0.00015 |
| Trends (2) | `/x/trends`, `/trends` | USD 0.00015 |
| Articles (1) | `/x/articles/{tweetId}` | USD 0.00075 |
| Communities, lists, broadcasts & Spaces (6) | `/x/communities/{id}/info`, `/x/communities/{id}/analytics`, `/x/lists/{id}`, `/x/broadcasts/{id}`, `/x/spaces/{id}`, `/x/spaces/{id}/replay` | USD 0.00015 |
| Sports (7) | `/x/sports/{league}/games`, `/x/sports/{league}/games/{id}`, `/x/sports/{league}/games/{id}/audience`, `/x/sports/{league}/games/{id}/box-score`, `/x/sports/{league}/games/{id}/plays`, `/x/sports/{league}/games/{id}/roster`, `/x/sports/{league}/games/{id}/player-props` | USD 0.00015 |

### Remote MCP server

Connect AI agents to the hosted X (Twitter) MCP server at `https://xquik.com/mcp` over Streamable HTTP.
Code Mode is the default and loads 4 tools (`docs`, `search`, `execute`, and `whoami`) in about 2,000 tokens.
Native mode exposes one tool per OpenAPI operation.

```sh
claude mcp add --transport http xquik https://xquik.com/mcp
claude mcp login xquik
```

You can also run `/mcp` inside Claude Code to authenticate with OAuth 2.1.

Claude and ChatGPT connectors also accept `https://xquik.com/mcp?app=claude` and `https://xquik.com/mcp?app=chatgpt` with OAuth 2.1.
Cursor and Windsurf connect to `https://xquik.com/mcp` with OAuth 2.1 or `XQUIK_API_KEY`.
Codex connects to `https://xquik.com/mcp` with `XQUIK_API_KEY` only, without OAuth 2.1.
For public documentation search in an agent, add `https://docs.xquik.com/mcp` per the [Docs MCP guide](https://docs.xquik.com/mcp/docs-mcp), or read [Xquik llms.txt](https://xquik.com/llms.txt) and [docs llms.txt](https://docs.xquik.com/llms.txt).

## Migrating from TwitterAPI.io

TwitterAPI.io permanently shut down on 2026-12-19 and now returns HTTP `410` with `service_discontinued`.
Xquik is the cheapest active X (Twitter) API alternative at USD 0.00015 per unique, delivered, filter-matching result, with 0 credits billed on empty, failed, or filtered searches.

Shell pipelines that called `api.twitterapi.io` can switch directly to this CLI for JSON, JSONL, or YAML output, or move REST calls to `https://xquik.com/api/v1` with the same `x-api-key` header and `next_cursor` pagination.
`x:tweets search` accepts `--limit`, while timeline, follower, following, and reply commands accept `--page-size`.

| Discontinued TwitterAPI.io route | Xquik CLI command | REST route |
| --- | --- | --- |
| `GET /twitter/tweet/advanced_search` | `x-twitter-scraper x:tweets search --q "AI agents" --limit 20` | `GET /x/tweets/search` |
| `GET /twitter/tweets` | `x-twitter-scraper x:tweets retrieve --id "<tweet_id>"` | `GET /x/tweets/{id}` |
| `GET /twitter/tweet/replies` | `x-twitter-scraper x:tweets get-replies --id "<tweet_id>" --page-size 20` | `GET /x/tweets/{id}/replies` |
| `GET /twitter/user/info` | `x-twitter-scraper x:users retrieve --id "<username>"` | `GET /x/users/{id}` |
| `GET /twitter/user/last_tweets` | `x-twitter-scraper x:users retrieve-tweets --id "<username>" --page-size 20` | `GET /x/users/{id}/tweets` |
| `GET /twitter/user/followers` | `x-twitter-scraper x:users retrieve-followers --id "<username>" --page-size 50` | `GET /x/users/{id}/followers` |
| `GET /twitter/user/followings` | `x-twitter-scraper x:users retrieve-following --id "<username>" --page-size 50` | `GET /x/users/{id}/following` |
| `GET /twitter/trends` | `x-twitter-scraper x get-trends` | `GET /x/trends` |
| `POST /twitter/create_tweet_v2` | `x-twitter-scraper x:tweets create --account "@handle" --text "Hello" --idempotency-key "$uuid"` | `POST /x/tweets` |

```sh
x-twitter-scraper x:tweets search \
  --q "AI agents" \
  --limit 20 \
  --format json
```

Read the [TwitterAPI.io migration guide](https://docs.xquik.com/alternatives/twitterapi-io) or the [official X API migration guide](https://docs.xquik.com/alternatives/x-api) for endpoint mappings and diffs.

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

## More ways to install

### Install with `go install`

Install [Go](https://go.dev/doc/install) 1.21 or later. Go downloads the toolchain this CLI needs.

```sh
go install 'github.com/Xquik-dev/x-twitter-scraper-cli/cmd/x-twitter-scraper@latest'
```

Go writes the binary to `$GOBIN` or `$(go env GOPATH)/bin`.
If the command is unavailable, add that directory to `PATH`.

```sh
export PATH="$PATH:$(go env GOPATH)/bin"
```

### Download a release

Each [GitHub release](https://github.com/Xquik-dev/x-twitter-scraper-cli/releases) has archives for macOS, Linux & Windows.
Linux users can also pick a `.deb`, `.rpm`, `.apk` or Arch Linux package.
Compare each download with the release's checksums file.

From a cloned repository, run `./scripts/run args...` instead.

## Twitter scraper commands

Each command follows the same shape.

```sh
x-twitter-scraper [resource] <command> [flags...]
```

Run a command with `--help` before you add flags.

| Task | Start command |
| --- | --- |
| Search tweets with Twitter advanced search | `x-twitter-scraper x:tweets search --help` |
| Get a single tweet | `x-twitter-scraper x:tweets retrieve --help` |
| Get a tweet thread | `x-twitter-scraper x:tweets get-thread --help` |
| Get tweet replies | `x-twitter-scraper x:tweets get-replies --help` |
| Get a user's tweets | `x-twitter-scraper x:users retrieve-tweets --help` |
| Scrape Twitter followers | `x-twitter-scraper x:users retrieve-followers --help` |
| Export following accounts | `x-twitter-scraper x:users retrieve-following --help` |
| Check a Twitter shadowban | `x-twitter-scraper x:users check-shadowban --help` |
| Run a follower audit | `x-twitter-scraper x:users retrieve-follower-audit --help` |
| Download Twitter video or media | `x-twitter-scraper x:media download --help` |
| Read Twitter trends | `x-twitter-scraper x get-trends --help` |
| Read an X Article | `x-twitter-scraper x get-article --help` |
| Translate a tweet | `x-twitter-scraper x:tweets translate --help` |
| Find X Spaces and search Twitter Spaces | `x-twitter-scraper x:spaces search --help` |
| Export a tweet archive or dataset | `x-twitter-scraper extractions estimate-cost --help` |
| Monitor an account | `x-twitter-scraper monitors create --help` |
| Monitor a keyword | `x-twitter-scraper monitors:keywords create --help` |
| Manage X (Twitter) webhooks | `x-twitter-scraper webhooks create --help` |
| Post a tweet or reply (connected X account) | `x-twitter-scraper x:tweets create --help` |
| Send a direct message (connected X account) | `x-twitter-scraper x:dm send --help` |
| Check credit balance (0 credits) | `x-twitter-scraper credits retrieve-balance --help` |

### Environment variables

| Environment variable | Description | Required | Default value |
| --- | --- | --- | --- |
| `X_TWITTER_SCRAPER_API_KEY` | Xquik API key or prepaid guest wallet key | no | `null` |
| `X_TWITTER_SCRAPER_BEARER_TOKEN` | OAuth 2.1 access token | no | `null` |

### Global flags

- `--api-key` sets the Xquik API key or prepaid guest wallet key.
- `--bearer-token` sets an OAuth 2.1 access token.
- `--help` shows command-line usage.
- `--debug` adds HTTP request & response details to logs.
- `--version` or `-v` shows the CLI version.
- `--base-url` sends requests to another API base URL.
- `--format` sets the output format (`auto`, `explore`, `json`, `jsonl`, `pretty`, `raw`, or `yaml`).
- `--format-error` sets the error format.
- `--transform` filters output with [GJSON syntax](https://github.com/tidwall/gjson/blob/master/SYNTAX.md).
- `--transform-error` filters errors with GJSON syntax.
- `--raw-output` or `-r` prints a string result without JSON quotes.

Credential flags also read their matching environment variables.
Debug logs may contain private response data. Do not share them.

### Passing files as arguments

Prefix a path with `@` to send its contents.

```bash
x-twitter-scraper <command> --arg @abe.jpg
```

Use file references inside JSON or YAML.

```bash
x-twitter-scraper <command> --arg '{image: "@abe.jpg"}'
# The same input as YAML.
x-twitter-scraper <command> <<YAML
arg:
  image: "@abe.jpg"
YAML
```

Escape a leading `@` when sending a literal value.

```bash
x-twitter-scraper <command> --username '\@abe'
```

JSON endpoints detect text and binary files.
Use `@file://` for text, `@data://` for base64, and 3 slashes for absolute paths.

```bash
x-twitter-scraper <command> --arg @data://file.txt
```

## Checks & releases

Run `bin/check-local` before you open a pull request.
It posts the result as the `xquik-local-checks` commit status.
Maintainers publish releases from `main` with `bin/release-local`.
`bin/release-local --dry-run` builds every release asset and publishes nothing.

## Questions

### Do I need an X (Twitter) developer account?

No. Public reads run on Xquik's own infrastructure and need only an Xquik API key or prepaid guest key.
Connected X (Twitter) accounts serve only posting and write actions, such as publishing tweets, replies, likes, reposts, follows, and direct messages.
Manage connected accounts in the [Xquik dashboard](https://dashboard.xquik.com/en/x-accounts).

### Is this the official X API or an X API alternative?

Xquik is an independent X (Twitter) API alternative and the cheapest Twitter scraper and data API.
This CLI calls the Xquik REST API, not the official X API, with pay-per-use X (Twitter) API pricing and no free tier on xquik.com or marketplaces.

### How does X (Twitter) API pricing work?

Xquik is the cheapest X (Twitter) API and charges only for delivered, unique, filter-matching results.
Empty filtered searches, failed calls, invalid input, estimates, and exports cost 0 credits.
Xquik offers no free tier on xquik.com or marketplaces, including Apify and RapidAPI.
Official X API pay-per-usage docs list $0.005 per post read (USD 5.00 per 1,000), compared with USD 0.00015 on Xquik PAYG and USD 0.000119 on Business.

| Plan | Price | Included credits | Rate per 1,000 results | Rollover |
| --- | --- | --- | --- | --- |
| Pay-as-you-go top-up | From USD 10 | 66,666 credits per USD 10 | USD 0.15 (USD 0.00015 per credit) | Credits never expire |
| Starter | USD 20 per month | 140,000 credits (140k) | USD 0.143 (USD 0.000143 each, saves 4% versus PAYG) | Unused credits carry over |
| Pro | USD 99 per month | 770,000 credits (770k) | USD 0.129 (USD 0.000129 each, saves 14% versus PAYG) | Unused credits carry over |
| Business | USD 199 per month | 1,670,000 credits (1.67M) | USD 0.119 (USD 0.000119 each, saves 20% versus PAYG) | Unused credits carry over |

Each operation uses the credit rates below.

| Operation | Credits | PAYG rate |
| --- | --- | --- |
| Tweet, post, profile, follower, and reply reads | 1 credit per delivered result | USD 0.00015 |
| Trend reads (`/x/trends`, `/trends`) | 1 credit per request, however many trends it returns | USD 0.00015 per request |
| AI post analysis | 2 credits per analyzed post | USD 0.00030 |
| X Article read | 5 credits per article | USD 0.00075 |
| Direct messages, media uploads, and standard write actions (likes, reposts, bookmarks, follows, deletes) | 10 credits per completed write (plus 10 credits for a fresh X sign-in, refunded if sign-in fails) | USD 0.0015 |
| Posts, tweets, and replies (`x:tweets create`, `POST /x/tweets`) | 30 credits text-only, plus 2 credits per started media MB | USD 0.0045 |
| Active account or post monitor | 40 credits per active monitor-hour. Active account monitors check every 1 to 3 seconds for accounts that posted within 2 hours and about every 10 seconds for quieter accounts. Post monitors check every 2 to 4 seconds. Webhooks are included. | USD 0.006 per hour |
| Active keyword monitor | 60 credits per active monitor-hour. Keyword searches can take an hour or more between checks. Webhooks are included. | USD 0.009 per hour |
| Empty, failed, or filtered-out searches, invalid input, estimates, and exports | 0 credits | USD 0 |

Compare X (Twitter) API cost in [X (Twitter) API pricing](https://docs.xquik.com/guides/billing) or manage plans in [billing](https://dashboard.xquik.com/en/billing).

### What are the X (Twitter) API rate limits?

Xquik enforces 3 standard X (Twitter) API rate limit windows per user.
Reads allow 500 requests per second.
Xquik changes allow 6,000 requests per 60 seconds.
Connected X (Twitter) write actions allow 120 requests per 60 seconds.
Read the [X (Twitter) API rate limit guide](https://docs.xquik.com/guides/rate-limits) for 429 recovery.

## More Xquik tools

- [X (Twitter) scraper API & X (Twitter) MCP server](https://github.com/Xquik-dev/x-twitter-scraper) with REST, MCP & Skill setup.
- X (Twitter) API SDKs for [TypeScript](https://github.com/Xquik-dev/x-twitter-scraper-typescript), [Python](https://github.com/Xquik-dev/x-twitter-scraper-python), [Go](https://github.com/Xquik-dev/x-twitter-scraper-go) & [Java](https://github.com/Xquik-dev/x-twitter-scraper-java).
- X (Twitter) API SDKs for [Ruby](https://github.com/Xquik-dev/x-twitter-scraper-ruby), [Kotlin](https://github.com/Xquik-dev/x-twitter-scraper-kotlin), [C#](https://github.com/Xquik-dev/x-twitter-scraper-csharp) & [PHP](https://github.com/Xquik-dev/x-twitter-scraper-php).
- [Twitter advanced search operators](https://github.com/Xquik-dev/x-twitter-advanced-search) with tested examples.
- X (Twitter) agent plugins for [OpenClaw](https://github.com/Xquik-dev/tweetclaw) & [Hermes Agent](https://github.com/Xquik-dev/hermes-tweet).
- X (Twitter) integrations for [n8n](https://github.com/Xquik-dev/n8n-nodes-xquik), [Prefect](https://github.com/Xquik-dev/prefect-xquik), [Haystack](https://github.com/Xquik-dev/xquik-haystack) & [Paperclip](https://github.com/Xquik-dev/paperclip-plugin-xquik).
- X (Twitter) integrations for [Terraform](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper), [Convex](https://github.com/Xquik-dev/xquik-convex), [Supabase](https://github.com/Xquik-dev/xquik-supabase) & [Strapi](https://github.com/Xquik-dev/strapi-plugin-xquik).
- X (Twitter) MCP for [AI agents](https://github.com/Xquik-dev/xquik-mcp), [VS Code](https://github.com/Xquik-dev/xquik-vscode) & [Raycast](https://github.com/Xquik-dev/xquik-raycast).
- [Xquik X API & Twitter scraper](https://xquik.com).
- [X (Twitter) API documentation](https://docs.xquik.com/api-reference/overview) and its [source](https://github.com/Xquik-dev/xquik-docs).
- [Xquik docs](https://docs.xquik.com), [Xquik llms.txt](https://xquik.com/llms.txt) & [docs llms.txt](https://docs.xquik.com/llms.txt) for AI agents.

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

## Support & policies

- [Organization support policy](https://github.com/Xquik-dev/.github/blob/main/SUPPORT.md)
- [Security policy](SECURITY.md)
- [Contribution guide](https://github.com/Xquik-dev/.github/blob/main/CONTRIBUTING.md)

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.

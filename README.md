# X (Twitter) Scraper CLI by Xquik

[![Framer builds a tweet ticker with Xquik](https://img.youtube.com/vi/4UOSpoOoC3Y/maxresdefault.jpg)](https://youtu.be/4UOSpoOoC3Y?t=367)\
[Watch Framer build a tweet ticker with Xquik, from 6:07](https://youtu.be/4UOSpoOoC3Y?t=367).
This CLI calls the Xquik X (Twitter) data API.

Use this Twitter CLI by Xquik to search tweets & export followers as JSON.
It runs in a terminal or a script.
Pay-as-you-go reads cost $0.00015 per result.
Public reads need no X (Twitter) developer account or connected X account.

Xquik is the world's fastest and cheapest X (Twitter) scraper service with the most complete X (Twitter) data.
Most other Apify Actors charge before filtering or deduplication.
Xquik charges only for delivered, unique, filter-matching results and never pads rows.
Xquik is independent and not affiliated with X Corp.

<!-- trust:win:start -->

The Xquik REST API read 45 tweets per second on 2026-10-15. That cost $0.15 per 1,000. The fastest of 4 rival Actors read 12.5 per second. The cheapest cost $0.173 per 1,000. [Compare each run](https://xquik.com/en/benchmarks#benchmark-x-tweet-scraper). Most rival Actors charge before they filter or drop repeats. Xquik charges only for delivered, unique, filter-matching results.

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
Create an API key in the [Xquik dashboard](https://dashboard.xquik.com/en/api-keys) and export it.

```sh
export X_TWITTER_SCRAPER_API_KEY="your-api-key"
```

This command returns 10 recent X (Twitter) posts from 1 account.

```sh
x-twitter-scraper x:tweets search \
  --q from:elonmusk \
  --limit 10
```

Next, read the [CLI guide](https://docs.xquik.com/sdks/cli), [REST API reference](https://docs.xquik.com/api-reference/overview), [MCP guide](https://docs.xquik.com/mcp/overview) or [search operators](https://github.com/Xquik-dev/x-twitter-advanced-search).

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

## More ways to install

### Install with Go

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
| Search tweets | `x-twitter-scraper x:tweets search --help` |
| Get a user's posts | `x-twitter-scraper x:users retrieve-tweets --help` |
| Scrape Twitter followers | `x-twitter-scraper x:users retrieve-followers --help` |
| Scrape following accounts | `x-twitter-scraper x:users retrieve-following --help` |
| Check a Twitter shadowban | `x-twitter-scraper x:users check-shadowban --help` |
| Audit a user's followers | `x-twitter-scraper x:users retrieve-follower-audit --help` |
| Translate a tweet | `x-twitter-scraper x:tweets translate --help` |
| Find X Spaces | `x-twitter-scraper x:spaces search --help` |
| Read a home timeline | `x-twitter-scraper x get-home-timeline --help` |
| Export a large dataset | `x-twitter-scraper extractions estimate-cost --help` |
| Monitor an account | `x-twitter-scraper monitors create --help` |
| Post a tweet or reply | `x-twitter-scraper x:tweets create --help` |

### Environment variables

| Environment variable             | Description            | Required | Default value |
| -------------------------------- | ---------------------- | -------- | ------------- |
| `X_TWITTER_SCRAPER_API_KEY`      | Xquik API key          | no       | `null`        |
| `X_TWITTER_SCRAPER_BEARER_TOKEN` | OAuth 2.1 access token | no       | `null`        |

### Global flags

- `--api-key` sets the Xquik API key.
- `--bearer-token` sets an OAuth 2.1 access token.
- `--help` shows command-line usage.
- `--debug` adds HTTP request & response details to logs.
- `--version` or `-v` shows the CLI version.
- `--base-url` sends requests to another API base URL.
- `--format` sets the output format.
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

No. Public reads need only an Xquik API key and no connected X account.
Private reads & account actions need a connected X (Twitter) account.
Manage connected accounts in the [Xquik dashboard](https://dashboard.xquik.com/en/x-accounts).

### Is this the official X API?

No. Xquik runs its own REST API. This CLI calls that API, not the official X API.

### How does X (Twitter) API pricing work?

Xquik charges only for delivered, unique, filter-matching results.
Monthly plans start from $20, with up to 20% volume discounts.
Pay-as-you-go top-ups start from a $10 minimum.
Most reads cost 1 credit, or $0.00015 on top-ups.
Articles cost 5 credits, and analyzed posts cost 2 credits.
Active monitors cost 30 credits per active monitor-hour.
X sign-in costs 10 credits.
Compare X (Twitter) API cost in [X (Twitter) API pricing](https://docs.xquik.com/guides/billing) or [billing](https://dashboard.xquik.com/en/billing).

### What are the X (Twitter) API rate limits?

Xquik enforces 3 standard X (Twitter) API rate limit windows per user.
Reads allow 500 requests per second.
Xquik changes allow 6,000 requests per 60 seconds.
Connected X (Twitter) actions allow 120 requests per 60 seconds.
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

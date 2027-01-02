# Changelog

## Unreleased

- Automatically generate a plain 36-character lowercase UUID v4 `Idempotency-Key` header on non-GET/HEAD/OPTIONS/TRACE CLI commands when `--idempotency-key` is omitted, reused across automatic retries while preserving any explicit caller key.

## 0.14.0 (2026-12-24)

This release adds 54 read commands across 5 new command groups (`x:broadcasts`, `x:communities:media`, `x:community-notes`, `x:spaces`, and `x:sports`) and 5 existing groups, and updates HTTP redirect handling, path ID validation, and `--debug` output on top of Go SDK `0.26.0`. All 124 commands from 0.13.6 keep their names, and every flag keeps its name, default, and required state.

### New read commands

* `x`: `autocomplete-search` (accounts, topics, hashtags, and cashtags suggested for a search), `get-hashflags` (custom hashtag emoji), `get-news-story-versions` (AI news story revisions, oldest first), `get-trend-locations` (trend locations with WOEIDs), `get-trends-history` (past trends of a place), and `search-places` (places on X by name).
* `x:broadcasts` (new group): `retrieve` (live video broadcast).
* `x:communities`: `find` (search communities by keyword), `list-popular` (top communities under a topic), `list-suggested` (suggested communities), `list-topics` (community topics and subtopics), `retrieve-analytics` (community activity for the latest period), and `search-members` (search community members by name or username).
* `x:communities:media` (new group): `list` (community posts with photos or videos, newest first).
* `x:community-notes` (new group): `retrieve-contributor` (Community Notes contributor with note and rating counts), `list-contributor-notes` (contributor notes, newest first), and `list-contributor-deleted-notes` (deleted contributor notes, newest first).
* `x:lists`: `retrieve` (public X List) and `retrieve-search` (search public X Lists).
* `x:spaces` (new group): `retrieve` (live, scheduled, or ended X Space), `retrieve-replay` (ended X Space recording), and `search` (search public X Spaces).
* `x:sports` (new group, NFL and college football): `list-games` (games with teams and scores), `retrieve-scoreboard` (teams, score, clock, and venue), `retrieve-audience` (live viewers, fan picks, and chat state), `retrieve-box-score` (team totals and player stats), `retrieve-player-props` (NFL player prop lines and odds), `retrieve-plays` (every drive and play), `retrieve-posts` (top or latest game posts), and `retrieve-roster` (NFL rosters for both teams).
* `x:tweets`: `check-repost` (check for a recent repost), `embed` (website embed HTML), `get-hidden-replies` (author-hidden replies, oldest first), `get-insights` (tweet engagement rates), `get-retweeter-ids` (user IDs of retweeters), `get-subtitles` (video caption tracks), `list-top` (highest-ranked tweets over the last day, week, or month), `resolve-links` (where `t.co` links lead), and `translate` (X translation of a tweet).
* `x:users`: `check-shadowban` (check for search bans, reply deboosting, and other limits), `retrieve-affiliates` (organization affiliate accounts), `retrieve-articles` (user Articles tab, newest first), `retrieve-batch-tweets` (newest posts of several users), `retrieve-follower-audit` (quality score of newest followers), `retrieve-follower-ids` (follower user IDs, newest first), `retrieve-following-ids` (following user IDs, newest first), `retrieve-highlights` (user Highlights tab), `retrieve-insights` (engagement and posting rates), `retrieve-list-memberships` (public X Lists including a user), `retrieve-lists` (public X Lists created by a user), `retrieve-live` (whether a user is broadcasting live video), `retrieve-similar` (accounts X names as similar to a user), `retrieve-subscriptions` (creators a user subscribes to), and `translate-bio` (X translation of a user's bio).

### Changes

* Custom base URLs starting with `http://xquik.com` or `https://www.xquik.com` must use `https://xquik.com/api/v1`, since requests to those addresses return HTTP 401. The default base URL is not affected.
* On a redirect to another scheme, host, or port, the CLI sends the redirected request without the headers tied to the configured address. Requests with a body return an error on HTTP 307 and 308 redirects to another address.
* Path IDs of `.` or `..` return an error before a request is sent.
* `--debug` logs omit request and response bodies, mask `Idempotency-Key` and `Proxy-Authorization`, omit the `Set-Cookie` and `Location` response headers, and mask query parameter values as `<REDACTED>` while keeping parameter names (for example, `GET /x/tweets/search?q=<REDACTED>`).

## 0.13.6 (2026-10-14)

[Full changelog from v0.13.5 to v0.13.6](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.13.5...v0.13.6)

### Bug fixes

* Shell completion suggests nothing after a flag that takes a value, such as `--format`. It suggested file names before.

### Documentation

* The README links the other Xquik repositories by name.

### Chores

* The source has no code comments, and CodeQL fails on a new one.

## 0.13.5 (2026-10-14)

[Full changelog from v0.13.4 to v0.13.5](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.13.4...v0.13.5)

The commands and their behavior are the same as in 0.13.4.

### Documentation

* A README sample introduces its YAML input with a full sentence.

### Chores

* Every entry in the Linux release archives names root as its owner and group. Any machine now builds archives with the same checksums.
* A release dry run builds the same checksums as the release of the same commit.

## 0.13.4 (2026-10-13)

[Full changelog from v0.13.3 to v0.13.4](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.13.3...v0.13.4)

### Security

* Build with Go 1.27.2. Release 0.13.3 was built with Go 1.26.6, which has 9 advisories in net/http, crypto/tls & net/textproto.
* The fixed advisories are GO-2026-6603, GO-2026-6605, GO-2026-6607, GO-2026-6608, GO-2026-6610, GO-2026-6611, GO-2026-6612, GO-2026-6613 & GO-2026-6617.
* 7 of them cannot affect the CLI. 5 affect only servers, 1 needs a CONNECT request with a body, and 1 needs multipart parsing. The CLI does none of these.
* GO-2026-6611 lets a malicious HTTP/2 server waste the CLI's CPU, and GO-2026-6610 lets it send malformed headers. Both need a server you point the CLI at.

### Bug fixes

* 11 flags of `extractions estimate-cost`, `extractions run` & `x:media download` were defined twice. The second definition never received a value. Each flag keeps the field it filled in 0.13.3.
* `@manpages --text` no longer claims the `-z` alias, which `--gzip` already owned.

### Documentation

* The help text says an active monitor costs 30 credits per hour.
* The README title is now "X API & Twitter API CLI by Xquik".

### Chores

* Update every Go module to its latest release, including the Xquik Go SDK 0.18.1.
* Release assets no longer include a provenance file, since releases now run from a maintainer's machine.

## 0.13.3 (2026-08-21)

Full Changelog: [v0.13.2...v0.13.3](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.13.2...v0.13.3)

### Documentation

* keep API keys out of command examples and remove repeated selection copy
* consolidate branch coverage evidence

## 0.13.2 (2026-08-20)

Full Changelog: [v0.13.1...v0.13.2](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.13.1...v0.13.2)

### Documentation

* sharpen CLI copy and diagnostics ([#51](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/51)) ([6868b80](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/6868b809265178233547f7d75bee0717f6cacdbd))

## 0.13.1 (2026-08-18)

Full Changelog: [v0.13.0...v0.13.1](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.13.0...v0.13.1)

### Build System

* update Go and all CLI modules ([#49](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/49)) ([692e04b](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/692e04bf57ef5e3f0da74188dd002c7a86f0d1df))

## 0.13.0 (2026-08-12)

Full Changelog: [v0.12.1...v0.13.0](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.12.1...v0.13.0)

### Features

* **api:** sync public contracts ([0be1be0](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/0be1be0aef1fd0d09b08b4aa7992e0da8911b436))

## 0.12.1 (2026-08-11)

Full Changelog: [v0.12.0...v0.12.1](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.12.0...v0.12.1)

### Bug Fixes

* **api:** clarify idempotent guest-wallet replays ([#46](https://github.com/Xquik-dev/x-twitter-scraper-cli/pull/46))

## 0.12.0 (2026-08-11)

Full Changelog: [v0.11.1...v0.12.0](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.11.1...v0.12.0)

### Features

* **api:** api update ([3c26575](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/3c265756ebfb94822cadfc88191a0a96ac676652))
* **api:** api update ([6bfaa5b](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/6bfaa5be0f93ac9644245b74058f9741c9b6b09d))

## 0.11.1 (2026-08-11)

Full Changelog: [v0.11.0...v0.11.1](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.11.0...v0.11.1)

### Build System

* **deps:** bump actions/attest from 4.2.1 to 4.2.2 ([#41](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/41)) ([5fdc44e](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/5fdc44eb4021807e18845683dae77f835792adef))

## 0.11.0 (2026-08-11)

Full Changelog: [v0.10.0...v0.11.0](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.10.0...v0.11.0)

### Features

* **api:** align reply extraction contracts ([#26](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/26)) ([9876ffd](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/9876ffd9d90d211e14275e2f41069f38a603574f))
* **api:** api update ([88a9325](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/88a9325d0c3ad47f4e9157ed15afdcd759362b8f))
* **api:** api update ([117f17e](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/117f17ed4d15b4a76ac3d7306cf5cdc42122e51a))


### Bug Fixes

* make draft release lookup reliable ([#21](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/21)) ([0b282f6](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/0b282f6e8d9f47cb31e0c972767a5f0e88eb6bcc))
* publish assets before immutable release ([#18](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/18)) ([958f2c4](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/958f2c4c480f32a055ce297f64bca22bf536ae87))
* **release:** reuse verified CLI draft ([#28](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/28)) ([278b326](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/278b326f6df10da9ba48d9e29299cea768ed5ce2))
* use published Go SDK for releases ([#27](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/27)) ([1df3aca](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/1df3aca24b97cbf6c3995bbbb6d010bd12adeb96))


### Chores

* add FUNDING.yml pointing to xquik.com ([cef589d](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/cef589d107e4022c9b947a0f05c9167b102cb48d))
* add per-file license evidence ([ed6a2e2](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/ed6a2e25993c057829c1f889919f9774bd4ec241))
* **internal:** codegen related update ([5825005](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/582500590e8819c6e141e044b7237396b052deae))
* prepare v0.5.1 ([8f1b0bf](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/8f1b0bf1ba1561cb0fcab7381830d1f8e7db0668))
* prepare v0.5.2 ([55d27ef](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/55d27efd9369ab973a449054025204c795573d45))
* sync repo ([407156b](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/407156bf1984a27f82a4e27d0a0679afcc2e4acc))
* update SDK settings ([e20e024](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/e20e024081537cc77b42f7e119715625e9aee512))
* update SDK settings ([f5f5697](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/f5f569769f18cb84abcf8797f99e321630202e81))


### Documentation

* add Contributor Covenant 2.1 Code of Conduct ([c253bcb](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c253bcbbef2f104a891f63807058763a505162a3))
* add DeepWiki badge ([a352c58](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/a352c586128dd5ed42e98bd3feb21bb92aff41b5))
* add independence disclosure ([c6cd7ac](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c6cd7acdee87eb39db4c7997681e8a3d0365e30d))
* clarify repository discovery ([5b30a9e](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/5b30a9e95a8228ad957de6465d35613a943d5bf5))
* map common CLI tasks ([#11](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/11)) ([1b4522c](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/1b4522c76a0379bbecbc54d6fbb7d8c891cc7389))


### Build System

* bundle third-party license notices ([62ed5de](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/62ed5de80c66459cd666ab09e1e0820ee93616bb))
* **deps:** bump actions/setup-go from 6.5.0 to 7.0.0 ([#20](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/20)) ([95c49b3](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/95c49b309993bb9b277169426b0456ce33bcad8d))
* **deps:** bump github/codeql-action/upload-sarif from 4.37.1 to 4.37.6 ([#34](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/34)) ([06973af](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/06973af6a3746c6db3c549bbc860d79fdb5aa601))
* **deps:** bump ossf/scorecard-action from 2.4.3 to 2.4.4 ([#37](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/37)) ([8718549](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/8718549cc12b5b36937a79fbae00b87e01c73fb9))
* use patched Go release ([11b2524](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/11b2524332c26f772e5ae7d90333a2808f3d162f))

## 0.10.0 (2026-08-01)

Full Changelog: [v0.9.1...v0.10.0](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.9.1...v0.10.0)

### Features

* **api:** align reply extraction contracts ([#26](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/26)) ([9876ffd](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/9876ffd9d90d211e14275e2f41069f38a603574f))
* **api:** api update ([88a9325](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/88a9325d0c3ad47f4e9157ed15afdcd759362b8f))
* **api:** api update ([117f17e](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/117f17ed4d15b4a76ac3d7306cf5cdc42122e51a))


### Bug Fixes

* make draft release lookup reliable ([#21](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/21)) ([0b282f6](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/0b282f6e8d9f47cb31e0c972767a5f0e88eb6bcc))
* publish assets before immutable release ([#18](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/18)) ([958f2c4](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/958f2c4c480f32a055ce297f64bca22bf536ae87))
* **release:** reuse verified CLI draft ([#28](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/28)) ([278b326](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/278b326f6df10da9ba48d9e29299cea768ed5ce2))
* use published Go SDK for releases ([#27](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/27)) ([1df3aca](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/1df3aca24b97cbf6c3995bbbb6d010bd12adeb96))


### Chores

* add FUNDING.yml pointing to xquik.com ([cef589d](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/cef589d107e4022c9b947a0f05c9167b102cb48d))
* add per-file license evidence ([ed6a2e2](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/ed6a2e25993c057829c1f889919f9774bd4ec241))
* **internal:** codegen related update ([5825005](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/582500590e8819c6e141e044b7237396b052deae))
* prepare v0.5.1 ([8f1b0bf](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/8f1b0bf1ba1561cb0fcab7381830d1f8e7db0668))
* prepare v0.5.2 ([55d27ef](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/55d27efd9369ab973a449054025204c795573d45))
* sync repo ([407156b](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/407156bf1984a27f82a4e27d0a0679afcc2e4acc))
* update SDK settings ([e20e024](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/e20e024081537cc77b42f7e119715625e9aee512))
* update SDK settings ([f5f5697](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/f5f569769f18cb84abcf8797f99e321630202e81))


### Documentation

* add Contributor Covenant 2.1 Code of Conduct ([c253bcb](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c253bcbbef2f104a891f63807058763a505162a3))
* add DeepWiki badge ([a352c58](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/a352c586128dd5ed42e98bd3feb21bb92aff41b5))
* add independence disclosure ([c6cd7ac](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c6cd7acdee87eb39db4c7997681e8a3d0365e30d))
* clarify repository discovery ([5b30a9e](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/5b30a9e95a8228ad957de6465d35613a943d5bf5))
* map common CLI tasks ([#11](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/11)) ([1b4522c](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/1b4522c76a0379bbecbc54d6fbb7d8c891cc7389))


### Build System

* bundle third-party license notices ([62ed5de](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/62ed5de80c66459cd666ab09e1e0820ee93616bb))
* **deps:** bump actions/setup-go from 6.5.0 to 7.0.0 ([#20](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/20)) ([95c49b3](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/95c49b309993bb9b277169426b0456ce33bcad8d))
* use patched Go release ([11b2524](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/11b2524332c26f772e5ae7d90333a2808f3d162f))

## 0.9.1 (2026-08-01)

Full Changelog: [v0.9.0...v0.9.1](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.9.0...v0.9.1)

### Bug Fixes

* **release:** reuse verified CLI draft ([#28](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/28)) ([278b326](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/278b326f6df10da9ba48d9e29299cea768ed5ce2))

## 0.9.0 (2026-07-31)

Full Changelog: [v0.8.0...v0.9.0](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.8.0...v0.9.0)

### Features

* **api:** align reply extraction contracts ([#26](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/26)) ([9876ffd](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/9876ffd9d90d211e14275e2f41069f38a603574f))
* **api:** api update ([88a9325](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/88a9325d0c3ad47f4e9157ed15afdcd759362b8f))
* **api:** api update ([117f17e](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/117f17ed4d15b4a76ac3d7306cf5cdc42122e51a))


### Bug Fixes

* make draft release lookup reliable ([#21](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/21)) ([0b282f6](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/0b282f6e8d9f47cb31e0c972767a5f0e88eb6bcc))
* publish assets before immutable release ([#18](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/18)) ([958f2c4](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/958f2c4c480f32a055ce297f64bca22bf536ae87))
* use the published Go SDK v0.12.0 for reproducible release builds


### Chores

* add FUNDING.yml pointing to xquik.com ([cef589d](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/cef589d107e4022c9b947a0f05c9167b102cb48d))
* add per-file license evidence ([ed6a2e2](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/ed6a2e25993c057829c1f889919f9774bd4ec241))
* **internal:** codegen related update ([5825005](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/582500590e8819c6e141e044b7237396b052deae))
* prepare v0.5.1 ([8f1b0bf](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/8f1b0bf1ba1561cb0fcab7381830d1f8e7db0668))
* prepare v0.5.2 ([55d27ef](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/55d27efd9369ab973a449054025204c795573d45))
* sync repo ([407156b](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/407156bf1984a27f82a4e27d0a0679afcc2e4acc))
* update SDK settings ([e20e024](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/e20e024081537cc77b42f7e119715625e9aee512))
* update SDK settings ([f5f5697](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/f5f569769f18cb84abcf8797f99e321630202e81))


### Documentation

* add Contributor Covenant 2.1 Code of Conduct ([c253bcb](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c253bcbbef2f104a891f63807058763a505162a3))
* add DeepWiki badge ([a352c58](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/a352c586128dd5ed42e98bd3feb21bb92aff41b5))
* add independence disclosure ([c6cd7ac](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c6cd7acdee87eb39db4c7997681e8a3d0365e30d))
* clarify repository discovery ([5b30a9e](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/5b30a9e95a8228ad957de6465d35613a943d5bf5))
* map common CLI tasks ([#11](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/11)) ([1b4522c](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/1b4522c76a0379bbecbc54d6fbb7d8c891cc7389))


### Build System

* bundle third-party license notices ([62ed5de](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/62ed5de80c66459cd666ab09e1e0820ee93616bb))
* **deps:** bump actions/setup-go from 6.5.0 to 7.0.0 ([#20](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/20)) ([95c49b3](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/95c49b309993bb9b277169426b0456ce33bcad8d))
* use patched Go release ([11b2524](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/11b2524332c26f772e5ae7d90333a2808f3d162f))

## 0.8.0 (2026-07-30)

Full Changelog: [v0.7.0...v0.8.0](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.7.0...v0.8.0)

### Features

* **api:** api update ([88a9325](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/88a9325d0c3ad47f4e9157ed15afdcd759362b8f))
* **api:** api update ([117f17e](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/117f17ed4d15b4a76ac3d7306cf5cdc42122e51a))


### Bug Fixes

* publish assets before immutable release ([#18](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/18)) ([958f2c4](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/958f2c4c480f32a055ce297f64bca22bf536ae87))


### Chores

* add FUNDING.yml pointing to xquik.com ([cef589d](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/cef589d107e4022c9b947a0f05c9167b102cb48d))
* add per-file license evidence ([ed6a2e2](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/ed6a2e25993c057829c1f889919f9774bd4ec241))
* **internal:** codegen related update ([5825005](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/582500590e8819c6e141e044b7237396b052deae))
* prepare v0.5.1 ([8f1b0bf](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/8f1b0bf1ba1561cb0fcab7381830d1f8e7db0668))
* prepare v0.5.2 ([55d27ef](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/55d27efd9369ab973a449054025204c795573d45))
* sync repo ([407156b](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/407156bf1984a27f82a4e27d0a0679afcc2e4acc))
* update SDK settings ([e20e024](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/e20e024081537cc77b42f7e119715625e9aee512))
* update SDK settings ([f5f5697](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/f5f569769f18cb84abcf8797f99e321630202e81))


### Documentation

* add Contributor Covenant 2.1 Code of Conduct ([c253bcb](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c253bcbbef2f104a891f63807058763a505162a3))
* add DeepWiki badge ([a352c58](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/a352c586128dd5ed42e98bd3feb21bb92aff41b5))
* add independence disclosure ([c6cd7ac](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c6cd7acdee87eb39db4c7997681e8a3d0365e30d))
* clarify repository discovery ([5b30a9e](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/5b30a9e95a8228ad957de6465d35613a943d5bf5))
* map common CLI tasks ([#11](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/11)) ([1b4522c](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/1b4522c76a0379bbecbc54d6fbb7d8c891cc7389))


### Build System

* bundle third-party license notices ([62ed5de](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/62ed5de80c66459cd666ab09e1e0820ee93616bb))
* **deps:** bump actions/setup-go from 6.5.0 to 7.0.0 ([#20](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/20)) ([95c49b3](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/95c49b309993bb9b277169426b0456ce33bcad8d))
* use patched Go release ([11b2524](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/11b2524332c26f772e5ae7d90333a2808f3d162f))

## 0.7.0 (2026-07-29)

Full Changelog: [v0.6.5...v0.7.0](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.6.5...v0.7.0)

### Features

* **api:** api update ([d6d3584](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/d6d3584d4e9eb7167472cb4b681154dd416fb414))
* **api:** api update ([88a9325](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/88a9325d0c3ad47f4e9157ed15afdcd759362b8f))
* **api:** api update ([117f17e](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/117f17ed4d15b4a76ac3d7306cf5cdc42122e51a))


### Bug Fixes

* publish assets before immutable release ([#18](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/18)) ([958f2c4](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/958f2c4c480f32a055ce297f64bca22bf536ae87))


### Chores

* add FUNDING.yml pointing to xquik.com ([cef589d](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/cef589d107e4022c9b947a0f05c9167b102cb48d))
* add per-file license evidence ([ed6a2e2](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/ed6a2e25993c057829c1f889919f9774bd4ec241))
* **internal:** codegen related update ([34ceb16](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/34ceb164614066643b182dce7d2c4da38e0d05c8))
* **internal:** codegen related update ([5825005](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/582500590e8819c6e141e044b7237396b052deae))
* **internal:** version bump ([9f7be1c](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/9f7be1ccf8ad403aee63d6dc75cc32bbb1f73d50))
* prepare v0.5.1 ([8f1b0bf](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/8f1b0bf1ba1561cb0fcab7381830d1f8e7db0668))
* prepare v0.5.2 ([55d27ef](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/55d27efd9369ab973a449054025204c795573d45))
* sync repo ([407156b](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/407156bf1984a27f82a4e27d0a0679afcc2e4acc))
* update SDK settings ([e20e024](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/e20e024081537cc77b42f7e119715625e9aee512))
* update SDK settings ([f5f5697](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/f5f569769f18cb84abcf8797f99e321630202e81))


### Documentation

* add Contributor Covenant 2.1 Code of Conduct ([c253bcb](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c253bcbbef2f104a891f63807058763a505162a3))
* add DeepWiki badge ([a352c58](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/a352c586128dd5ed42e98bd3feb21bb92aff41b5))
* add independence disclosure ([c6cd7ac](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c6cd7acdee87eb39db4c7997681e8a3d0365e30d))
* clarify repository discovery ([5b30a9e](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/5b30a9e95a8228ad957de6465d35613a943d5bf5))
* map common CLI tasks ([#11](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/11)) ([1b4522c](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/1b4522c76a0379bbecbc54d6fbb7d8c891cc7389))


### Build System

* bundle third-party license notices ([62ed5de](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/62ed5de80c66459cd666ab09e1e0820ee93616bb))
* **deps:** bump actions/setup-go from 6.5.0 to 7.0.0 ([#20](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/20)) ([95c49b3](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/95c49b309993bb9b277169426b0456ce33bcad8d))
* use patched Go release ([11b2524](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/11b2524332c26f772e5ae7d90333a2808f3d162f))

## 0.6.5 (2026-07-28)

Full Changelog: [v0.6.4...v0.6.5](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.6.4...v0.6.5)

### Bug Fixes

* publish assets before immutable release ([#18](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/18)) ([958f2c4](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/958f2c4c480f32a055ce297f64bca22bf536ae87))


### Chores

* **internal:** codegen related update ([7e99b32](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/7e99b32d5b2ddedadecda970c855852a3f492dc7))


### Build System

* **deps:** bump actions/setup-go from 6.5.0 to 7.0.0 ([#20](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/20)) ([95c49b3](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/95c49b309993bb9b277169426b0456ce33bcad8d))

## 0.6.4 (2026-07-24)

Full Changelog: [v0.6.3...v0.6.4](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.6.3...v0.6.4)

### Chores

* add per-file license evidence ([ed6a2e2](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/ed6a2e25993c057829c1f889919f9774bd4ec241))


### Documentation

* add independence disclosure ([c6cd7ac](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c6cd7acdee87eb39db4c7997681e8a3d0365e30d))
* clarify repository discovery ([5b30a9e](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/5b30a9e95a8228ad957de6465d35613a943d5bf5))


### Build System

* bundle third-party license notices ([62ed5de](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/62ed5de80c66459cd666ab09e1e0820ee93616bb))
* use patched Go release ([11b2524](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/11b2524332c26f772e5ae7d90333a2808f3d162f))

## 0.6.3 (2026-07-23)

Full Changelog: [v0.6.2...v0.6.3](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.6.2...v0.6.3)

### Documentation

* map common CLI tasks ([#11](https://github.com/Xquik-dev/x-twitter-scraper-cli/issues/11)) ([1b4522c](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/1b4522c76a0379bbecbc54d6fbb7d8c891cc7389))

## 0.6.2 (2026-07-23)

Full Changelog: [v0.6.1...v0.6.2](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.6.1...v0.6.2)

### Chores

* **internal:** codegen related update ([6ef7482](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/6ef7482867ab662f94192a476a98446a9e128dc6))

## 0.6.1 (2026-07-22)

Full Changelog: [v0.6.0...v0.6.1](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.6.0...v0.6.1)

### Chores

* sync generated SDK contracts ([c008a4c](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c008a4c645f951f0e07bca3b4bfc145bd7d335a8))

## 0.6.0 (2026-07-22)

Full Changelog: [v0.5.2...v0.6.0](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.5.2...v0.6.0)

### Features

* **api:** propagate durable write actions ([9698548](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/9698548f8e5ff8bc83edb5937bc49afcb58e9090))
* **api:** propagate production write-action contract ([3365162](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/3365162b16680e10fd8a6ddf8bba67193ba6de70))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([fdb0dc6](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/fdb0dc616a543d79d537d673118f941e6b99c5d5))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([3c59103](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/3c59103a780c5385e6739774b27ff0856a02b238))


### Chores

* **internal:** codegen related update ([ff796c8](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/ff796c8770a4b0f9ded3a25a1aecd4f6ad7097da))
* **internal:** codegen related update ([1d30539](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/1d305394e230fc3eb390366584f3c428d0886742))

## 0.5.0 (2026-07-14)

Full Changelog: [v0.4.1...v0.5.0](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.4.1...v0.5.0)

### Features

* add guest wallet checkout, status, and top-up commands
* add credit top-up redirect and status commands
* add keyword monitor and account connection challenge commands
* expand read, write, extraction, event, and webhook command coverage
* support structured request input through standard input

### Chores

* update the bundled Go SDK to v0.5.0

## 0.4.1 (2026-07-13)

Full Changelog: [v0.4.0...v0.4.1](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.4.0...v0.4.1)

### Documentation

* add the Xquik non-affiliation notice

### Chores

* update the bundled Go SDK to v0.4.2
* improve CLI discovery and Context7 guidance

## 0.4.0 (2026-04-25)

Full Changelog: [v0.3.0...v0.4.0](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.3.0...v0.4.0)

### Features

* **api:** api update ([e9d6bea](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/e9d6beaf3b434b0c063fb0a25d92da9aebc8c970))
* **api:** api update ([607c495](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/607c49591bc8d2f0c93a99ba360f46540373b4c4))
* **api:** api update ([7197e8f](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/7197e8f7ae0b37957eec880dd03a9786eb23caa8))
* **cli:** add `--raw-output`/`-r` option to print raw (non-JSON) strings ([28be4fa](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/28be4fac015d4fa532e8714b15634baafab111c0))
* **cli:** alias parameters in data with `x-stainless-cli-data-alias` ([96d1bfc](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/96d1bfca315fcfa3b602b6007e6452efc7ef869b))
* **cli:** send filename and content type when reading input from files ([4dc5824](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/4dc58248eec53b50faf98eb2869e27ddf15618d4))


### Bug Fixes

* escape ampersand in OpenAPI summaries for C# XML docs ([6d5da37](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/6d5da374e3a40fcaf3d31945666770843d537ee5))
* fix for failing to drop invalid module replace in link script ([a086faf](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/a086fafbb77d57fb4b2c1330e526c299b2c8e0de))


### Chores

* add documentation for ./scripts/link ([1fe38e3](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/1fe38e359d3863fc12c588dcd2db8164a67a10e1))
* **ci:** support manually triggering release workflow ([c947c68](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c947c68b51f8141b8ed6030b641f34ef783c53e3))
* **cli:** additional test cases for `ShowJSONIterator` ([3d20d69](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/3d20d69c87f77ece9fb46b3f58da0948fa21f601))
* **cli:** fall back to JSON when using default "explore" with non-TTY ([f48c1f0](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/f48c1f013e9c850b7780e4d1760dca7ac16f62b8))
* **cli:** let `--format raw` be used in conjunction with `--transform` ([5a0010a](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/5a0010abd09ae3e5d51b8a3536a4b662b328bd8e))
* **cli:** switch long lists of positional args over to param structs ([21a0bc9](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/21a0bc997e853879adc640cc2114861ab9f4018a))
* **cli:** use `ShowJSONOpts` as argument to `formatJSON` instead of many positionals ([9a34472](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/9a344724e7f20169211f27eb1f3d3122a7aa78ca))
* **internal:** codegen related update ([f783c02](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/f783c028f7ca4fbd5dd87b83488930c007598a8f))
* **internal:** more robust bootstrap script ([262e4d3](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/262e4d3ee4b8d64258ffda8ca1f8d283bdbc35bf))
* sync OpenAPI spec ([0f0687b](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/0f0687b9a0ea1e35149eb38d2899c649a1991195))
* wire production_repo for all targets ([d46e8ec](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/d46e8ecbc08aac3f02d31b6d2674a19f27393662))


### Documentation

* add Contributor Covenant 2.1 Code of Conduct ([c253bcb](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c253bcbbef2f104a891f63807058763a505162a3))

## 0.3.0 (2026-04-08)

Full Changelog: [v0.2.0...v0.3.0](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.2.0...v0.3.0)

### Features

* allow `-` as value representing stdin to binary-only file parameters in CLIs ([712746c](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/712746c9735661862689301f04ff1a90ebac1d8a))
* **api:** api update ([98f46cb](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/98f46cb92e44b6ec1dbc1279813d33dc44a3608d))
* **api:** api update ([d6399d4](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/d6399d4d87ed0f66a89b7fdba65d2c20bc13eb38))
* **api:** api update ([010bb97](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/010bb973fc8c87c665dfcb809d65865eb268bf41))
* **api:** api update ([aecc89d](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/aecc89d00dafacdd8531d6da080f2b4004c6679c))
* **api:** api update ([dcbfdc4](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/dcbfdc4f2bef587eb67db7d75bde62aaac8cb586))
* **api:** api update ([2939f30](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/2939f308c9443e7e0fe53e1ac47f43413b6d78a5))
* **api:** api update ([600dade](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/600dadedbb67605a0619ff305b6859ac2d2b22f2))
* better error message if scheme forgotten in CLI `*_BASE_URL`/`--base-url` ([07a4005](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/07a40054367cdbd2ebba05fc271f0f8924adc3b3))
* binary-only parameters become CLI flags that take filenames only ([ce4ff99](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/ce4ff99c2fd457bd041238b36255282dec76aa1a))


### Bug Fixes

* fall back to main branch if linking fails in CI ([b1a0aa8](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/b1a0aa8e01818c582ba1608fd254f5f7872a9394))
* fix quoting typo ([f82cba5](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/f82cba546262865b22af17ece6aa426fe3c9b0db))
* handle empty data set using `--format explore` ([fb087bb](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/fb087bb19f7783f5c6b0d34a6c800da8d6ff6337))
* use `RawJSON` when iterating items with `--format explore` in the CLI ([9b49da1](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/9b49da128f9110d987a9174a6fa84419ae337e9b))


### Chores

* mark all CLI-related tests in Go with `t.Parallel()` ([273bb76](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/273bb76c4ca2923aaf4ca99ad527b1ebb93f6be9))
* modify CLI tests to inject stdout so mutating `os.Stdout` isn't necessary ([2da8d2f](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/2da8d2f9f31119189bbf53ffae8b92817959bb2d))
* switch some CLI Go tests from `os.Chdir` to `t.Chdir` ([445ffb4](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/445ffb42a38c6b8cb90a18dbf377e1949e1b0fde))
* update SDK settings ([6d5e588](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/6d5e5880ded5d23d261259736b9ff0f30b157acf))
* update SDK settings ([1b5c3c9](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/1b5c3c94f9110b9292f6a1a55a891f14d4e9a538))
* update SDK settings ([f3c5af9](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/f3c5af99f1ccbf6128f44d3358752c957b6c81f4))

## 0.2.0 (2026-04-01)

Full Changelog: [v0.1.0...v0.2.0](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.1.0...v0.2.0)

### Features

* **api:** api update ([c92310f](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/c92310f443f869ecf343b9f470ef38bbb5b3b4ca))


### Chores

* update SDK settings ([1f68d8e](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/1f68d8e5a490ef84be5e50f612e06cb6d780150c))
* update SDK settings ([ae4c4da](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/ae4c4dadc4371af61306bc35ce86857676f3e348))

## 0.1.0 (2026-03-30)

Full Changelog: [v0.0.1...v0.1.0](https://github.com/Xquik-dev/x-twitter-scraper-cli/compare/v0.0.1...v0.1.0)

### Features

* **api:** api update ([117f17e](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/117f17ed4d15b4a76ac3d7306cf5cdc42122e51a))


### Chores

* update SDK settings ([eb5bf2a](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/eb5bf2a929db79e75e059985033c4c225baf331f))
* update SDK settings ([e20e024](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/e20e024081537cc77b42f7e119715625e9aee512))
* update SDK settings ([f5f5697](https://github.com/Xquik-dev/x-twitter-scraper-cli/commit/f5f569769f18cb84abcf8797f99e321630202e81))

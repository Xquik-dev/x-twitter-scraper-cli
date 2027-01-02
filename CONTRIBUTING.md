# Contributing

Follow the [Xquik contribution guide](https://github.com/Xquik-dev/.github/blob/main/CONTRIBUTING.md).

## Releases

Push a matching `v<version>` tag on `main` to start [Release](.github/workflows/release.yml).
For a manual run, select the tag and enter the same tag as input.
Both the GitHub release and npm jobs require approval in the `github-release` environment.

Configure npm Trusted Publishing for the launcher and each platform package.
Use `Xquik-dev/x-twitter-scraper-cli`, workflow `release.yml` and environment `github-release`.
The workflow publishes with npm OIDC and needs no npm token secret.
Before the first upload, the job asks npm for each missing package whether it accepts this workflow, publishes nothing if npm refuses any package, and names the refused package in the log.

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.

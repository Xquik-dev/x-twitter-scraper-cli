// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/Xquik-dev/x-twitter-scraper-cli/internal/requestflag"
	"github.com/Xquik-dev/x-twitter-scraper-go"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

func readCommand(name, path, usage string, flags ...[]cli.Flag) *cli.Command {
	return &cli.Command{
		Name:    name,
		Usage:   usage,
		Suggest: true,
		Flags:   slices.Concat(flags...),
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return runRead(ctx, cmd, path)
		},
		HideHelpCommand: true,
	}
}

func runRead(ctx context.Context, cmd *cli.Command, path string) error {
	unusedArgs := cmd.Args().Slice()
	required := requiredReadFlags(cmd)
	for _, flag := range required {
		if flag.PathParam == "" || flag.IsSet() || len(unusedArgs) == 0 {
			continue
		}
		if err := cmd.Set(flag.Name, unusedArgs[0]); err != nil {
			return err
		}
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return unexpectedArgumentsError(unusedArgs)
	}

	options, err := flagOptions(cmd, EmptyBody)
	if err != nil {
		return err
	}
	if err := validateReadQuery(cmd, path); err != nil {
		return err
	}
	for _, flag := range required {
		value := cmd.String(flag.Name)
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("required flag %q is empty. Run '%s --help' for usage", flag.Name, cmd.FullName())
		}
		if flag.PathParam == "" {
			continue
		}
		if value == "." || value == ".." {
			return fmt.Errorf("choose a valid --%s. Run '%s --help' for usage", flag.Name, cmd.FullName())
		}
		path = strings.ReplaceAll(path, "{"+flag.PathParam+"}", url.PathEscape(value))
	}

	client := xtwitterscraper.NewClient(getDefaultRequestOptions(cmd)...)
	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	if err := client.Get(ctx, path, nil, nil, options...); err != nil {
		return err
	}

	if !gjson.ValidBytes(res) {
		return errors.New("the API returned invalid JSON")
	}
	return ShowJSON(gjson.ParseBytes(res), ShowJSONOpts{
		ExplicitFormat: cmd.Root().IsSet("format"),
		Format:         cmd.Root().String("format"),
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          strings.TrimPrefix(cmd.FullName(), cmd.Root().Name+" "),
		Transform:      cmd.Root().String("transform"),
	})
}

func requiredReadFlags(cmd *cli.Command) []*requestflag.String {
	var flags []*requestflag.String
	for _, flag := range cmd.Flags {
		if text, ok := flag.(*requestflag.String); ok && text.Required {
			flags = append(flags, text)
		}
	}
	return flags
}

func pathFlag(name, usage string) []cli.Flag {
	return []cli.Flag{&requestflag.String{Name: name, Usage: "Required. " + usage, Required: true, PathParam: name}}
}

func requiredFlag(name, query, usage string) []cli.Flag {
	return []cli.Flag{&requestflag.String{Name: name, Usage: "Required. " + usage, Required: true, QueryPath: query}}
}

func textFlag(name, query, usage string) []cli.Flag {
	return []cli.Flag{&requestflag.String{Name: name, Usage: usage, QueryPath: query}}
}

func countFlag(name, query, usage string) []cli.Flag {
	return []cli.Flag{&requestflag.Int{Name: name, Usage: usage, QueryPath: query, HideDefault: true}}
}

func switchFlag(name, query, usage string) []cli.Flag {
	return []cli.Flag{&requestflag.Bool{Name: name, Usage: usage, QueryPath: query}}
}

func limitFlag(usage string) []cli.Flag {
	return countFlag("limit", "limit", usage)
}

func pageFlags(pageSize string) []cli.Flag {
	return slices.Concat(
		textFlag("cursor", "cursor", "Pass next_cursor from the page before to get the next page."),
		countFlag("page-size", "pageSize", pageSize),
	)
}

func fieldFlags() []cli.Flag {
	return slices.Concat(
		textFlag("fields", "fields", "Fields to keep in each row, separated by commas. Use dots for nested fields, such as author.username."),
		textFlag("omit", "omit", "Fields to drop from each row, separated by commas. It takes the same names as fields."),
	)
}

func postFilterFlags() []cli.Flag {
	return slices.Concat(
		textFlag("any-words", "anyWords", "Words or quoted phrases where any one can match. Separate with spaces, commas, or lines."),
		switchFlag("blue-verified-only", "blueVerifiedOnly", "Only return posts from Blue-verified authors."),
		textFlag("cashtags", "cashtags", "Cashtags separated by spaces, commas, or lines."),
		textFlag("conversation-id", "conversationId", "Only posts in this conversation."),
		textFlag("exact-phrase", "exactPhrase", "Exact phrase to match."),
		textFlag("exclude-words", "excludeWords", "Words or quoted phrases to exclude. Separate with spaces, commas, or lines."),
		textFlag("from-user", "fromUser", "Filter by author username."),
		textFlag("hashtags", "hashtags", "Hashtags separated by spaces, commas, or lines."),
		textFlag("in-reply-to-tweet-id", "inReplyToTweetId", "Only replies to this tweet ID."),
		textFlag("language", "language", "Language code filter, such as en or tr."),
		countFlag("max-faves", "maxFaves", "Maximum likes."),
		textFlag("max-id", "maxId", "Only posts at or below this ID."),
		countFlag("max-quotes", "maxQuotes", "Maximum quotes."),
		countFlag("max-replies", "maxReplies", "Maximum replies."),
		countFlag("max-retweets", "maxRetweets", "Maximum retweets."),
		textFlag("media-type", "mediaType", "Choose images, videos, gifs, media, links or none."),
		textFlag("mentioning", "mentioning", "Only posts that mention this username."),
		countFlag("min-bookmarks", "minBookmarks", "Minimum bookmarks."),
		[]cli.Flag{&requestflag.Int{
			Name:        "min-likes",
			HideDefault: true,
			Aliases:     []string{"min-faves"},
			QueryPath:   "minLikes",
			DataAliases: []string{"minFaves"},
			Usage:       "Minimum likes.",
		}},
		countFlag("min-quotes", "minQuotes", "Minimum quotes."),
		countFlag("min-replies", "minReplies", "Minimum replies."),
		countFlag("min-retweets", "minRetweets", "Minimum retweets."),
		countFlag("min-views", "minViews", "Minimum views."),
		switchFlag("native-retweets", "nativeRetweets", "Only return native reposts."),
		textFlag("quotes", "quotes", "Choose include, exclude or only."),
		textFlag("quotes-of-tweet-id", "quotesOfTweetId", "Only quotes of this tweet ID."),
		textFlag("replies", "replies", "Choose include, exclude or only."),
		textFlag("retweets", "retweets", "Choose include, exclude or only."),
		textFlag("retweets-of-tweet-id", "retweetsOfTweetId", "Only retweets of this tweet ID."),
		textFlag("since-date", "sinceDate", "First UTC day, as YYYY-MM-DD."),
		textFlag("since-id", "sinceId", "Only posts above this ID."),
		textFlag("to-user", "toUser", "Only replies sent to this username."),
		textFlag("until-date", "untilDate", "Last UTC day, as YYYY-MM-DD. Posts of that day count."),
		textFlag("url", "url", "URL substring or domain filter."),
		switchFlag("verified-only", "verifiedOnly", "Only return posts from verified authors."),
		textFlag("within-time", "withinTime", "Only posts from a recent window, such as 90m or 7d."),
	)
}

func userFilterFlags() []cli.Flag {
	return slices.Concat(
		textFlag("bio-contains", "bioContains", "Match any bio term, ignoring case. Separate terms with commas or lines."),
		switchFlag("blue-verified-only", "blueVerifiedOnly", "Only return profiles X marks as Blue-verified."),
		switchFlag("business-email-only", "businessEmailOnly", "Only return profiles that publish an email outside free webmail."),
		textFlag("email-domains", "emailDomains", "Only return profiles with an email at these domains, separated by commas."),
		switchFlag("has-email", "hasEmail", "Only return profiles that publish an email."),
		switchFlag("has-location", "hasLocation", "Only return profiles with a location."),
		switchFlag("has-website", "hasWebsite", "Only return profiles with a website."),
		textFlag("location-contains", "locationContains", "Match a location substring, ignoring case."),
		countFlag("max-followers", "maxFollowers", "Maximum follower count. Missing counts pass this maximum."),
		countFlag("max-following", "maxFollowing", "Maximum following count."),
		countFlag("max-statuses", "maxStatuses", "Maximum post count."),
		countFlag("min-account-age-days", "minAccountAgeDays", "Minimum account age in whole days."),
		countFlag("min-followers", "minFollowers", "Minimum follower count."),
		countFlag("min-following", "minFollowing", "Minimum following count."),
		countFlag("min-statuses", "minStatuses", "Minimum post count."),
		textFlag("username-contains", "usernameContains", "Match a username substring, ignoring case."),
		switchFlag("verified-only", "verifiedOnly", "Only return verified profiles."),
		textFlag("verified-type", "verifiedType", "Match the verification type exactly, ignoring case."),
	)
}

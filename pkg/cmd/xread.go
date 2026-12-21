// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Xquik-dev/x-twitter-scraper-cli/internal/requestflag"
	"github.com/urfave/cli/v3"
)

const (
	tweetID       = "Tweet ID or link"
	userID        = "User ID, username or profile link"
	communityID   = "Community ID or link"
	contributor   = "Community Notes contributor alias or link"
	gameID        = "Game ID from x:sports list-games"
	pageOf10      = "Maximum page items, up to 10. The default is 10."
	pageOf20      = "Maximum page items. The default is 20."
	pageOfUsers   = "Maximum page items. The default is 200."
	pageOfUserIDs = "Maximum page items, up to 5000. The default is 5000."
	everyMatch    = "Maximum results. Leave it out for every match."
)

func validateReadQuery(cmd *cli.Command, path string) error {
	switch path {
	case "x/communities/popular":
		if strings.TrimSpace(cmd.String("topic")) == "" && strings.TrimSpace(cmd.String("topic-id")) == "" {
			return errors.New("set --topic or --topic-id. Run 'x-twitter-scraper x:communities list-topics' for choices")
		}
	case "x/users/batch/tweets":
		both := cmd.IsSet("ids") && cmd.IsSet("usernames")
		neither := strings.TrimSpace(cmd.String("ids")) == "" && strings.TrimSpace(cmd.String("usernames")) == ""
		if both || neither {
			return errors.New("set exactly one of --ids or --usernames")
		}
	case "x/tweets/top":
		if cmd.IsSet("country") && cmd.IsSet("language") {
			return errors.New("choose either --country or --language")
		}
	}
	return nil
}

func xReads() []*cli.Command {
	return []*cli.Command{
		readCommand("autocomplete-search", "x/search/autocomplete", "Get the accounts, topics, hashtags and cashtags X suggests for a search",
			requiredFlag("q", "q", "Text typed so far. Start with # for hashtags or $ for cashtags."),
			textFlag("types", "types", "Suggestion types, separated by commas. Choose from users, topics, hashtags and cashtags."),
			limitFlag("Maximum suggestions. The default is 20."),
			fieldFlags(),
		),
		readCommand("get-hashflags", "x/hashflags", "List the custom emoji X shows after some hashtags",
			textFlag("q", "q", "Text the hashtag contains, such as football."),
			switchFlag("active-only", "activeOnly", "Keep only hashflags that run now, which is the default. Set --active-only=false for ended and upcoming ones too."),
			limitFlag(everyMatch),
			fieldFlags(),
		),
		readCommand("get-news-story-versions", "x/news/{id}/versions", "List each version X wrote of an AI news story, oldest first",
			pathFlag("id", "News story ID or link"),
			fieldFlags(),
		),
		readCommand("get-trend-locations", "x/trends/locations", "List the places X offers trends for, with their WOEIDs",
			textFlag("country", "country", "Country name or 2-letter code, such as Turkey or TR."),
			textFlag("place-type", "placeType", "Choose country, town, worldwide or unknown."),
			textFlag("q", "q", "Text the location name contains, such as york."),
			limitFlag(everyMatch),
			fieldFlags(),
		),
		readCommand("get-trends-history", "x/trends/history", "Get the past trends of a place",
			countFlag("woeid", "woeid", "Region WOEID code, such as 1 for Worldwide or 23424977 for the US. It wins over country and location."),
			textFlag("country", "country", "Country name or 2-letter code, such as Turkey or TR."),
			textFlag("location", "location", "Town or country name, such as Istanbul."),
			textFlag("from", "from", "Start of the range, as a date, an ISO 8601 time or a span back from now, such as 7d."),
			textFlag("to", "to", "End of the range, in the same forms as from. The default is now."),
			textFlag("every", "every", "Step between lists, such as 15m, 1h or 1d. The default is 1h."),
			countFlag("count", "count", "Trends in each list. The default is 30."),
			limitFlag("Maximum lists in an answer. The default is 24."),
			textFlag("cursor", "cursor", "Pass next_cursor from the page before to get the next lists."),
			fieldFlags(),
		),
		readCommand("search-places", "x/places/search", "Find places on X by name",
			requiredFlag("q", "q", "Place name, such as istanbul."),
			limitFlag(everyMatch),
			fieldFlags(),
		),
	}
}

func xBroadcastReads() []*cli.Command {
	return []*cli.Command{
		readCommand("retrieve", "x/broadcasts/{id}", "Get an X live video broadcast",
			pathFlag("id", "Broadcast ID or link"),
			fieldFlags(),
		),
	}
}

func xCommunityReads() []*cli.Command {
	return []*cli.Command{
		readCommand("find", "x/communities/find", "Find communities by keyword",
			requiredFlag("q", "q", "Keyword to find communities by, such as ai."),
			pageFlags(pageOf20),
			fieldFlags(),
		),
		readCommand("list-popular", "x/communities/popular", "List the communities X ranks highest under a topic",
			textFlag("topic", "topic", "Topic or subtopic name, such as technology. Set --topic or --topic-id."),
			textFlag("topic-id", "topicId", "Topic or subtopic ID from x:communities list-topics"),
			pageFlags(pageOf20),
			fieldFlags(),
		),
		readCommand("list-suggested", "x/communities/suggested", "List the communities X suggests",
			limitFlag(everyMatch),
			fieldFlags(),
		),
		readCommand("list-topics", "x/communities/topics", "List community topics and subtopics",
			limitFlag(everyMatch),
			fieldFlags(),
		),
		readCommand("retrieve-analytics", "x/communities/{id}/analytics", "Get a community's activity for X's latest period",
			pathFlag("id", communityID),
			fieldFlags(),
		),
		readCommand("search-members", "x/communities/{id}/members/search", "Find a community's members by name or username",
			pathFlag("id", communityID),
			requiredFlag("q", "q", "Name or username to find members by"),
			userFilterFlags(),
			fieldFlags(),
		),
	}
}

func xCommunityMediaReads() []*cli.Command {
	return []*cli.Command{
		readCommand("list", "x/communities/{id}/media", "List a community's posts with photos or videos, newest first",
			pathFlag("id", communityID),
			pageFlags(pageOf20),
			postFilterFlags(),
			fieldFlags(),
		),
	}
}

func xCommunityNoteReads() []*cli.Command {
	return []*cli.Command{
		readCommand("retrieve-contributor", "x/community-notes/contributors/{alias}", "Get a Community Notes contributor with their note and rating counts",
			pathFlag("alias", contributor),
			fieldFlags(),
		),
		readCommand("list-contributor-notes", "x/community-notes/contributors/{alias}/notes", "List a contributor's notes, newest first",
			pathFlag("alias", contributor),
			pageFlags(pageOf10),
			fieldFlags(),
		),
		readCommand("list-contributor-deleted-notes", "x/community-notes/contributors/{alias}/deleted-notes", "List the notes a contributor deleted, newest first",
			pathFlag("alias", contributor),
			pageFlags(pageOf10),
			fieldFlags(),
		),
	}
}

func xListReads() []*cli.Command {
	return []*cli.Command{
		readCommand("retrieve", "x/lists/{id}", "Get a public X List",
			pathFlag("id", "List ID or link"),
			fieldFlags(),
		),
		readCommand("retrieve-search", "x/lists/search", "Search public X Lists",
			requiredFlag("q", "q", "Keywords to find Lists by"),
			pageFlags(pageOf20),
			fieldFlags(),
		),
	}
}

func xSpaceReads() []*cli.Command {
	return []*cli.Command{
		readCommand("retrieve", "x/spaces/{id}", "Get a live, scheduled or ended X Space",
			pathFlag("id", "Space ID or link"),
			fieldFlags(),
		),
		readCommand("retrieve-replay", "x/spaces/{id}/replay", "Get the recording of an ended X Space",
			pathFlag("id", "Space ID or link"),
			fieldFlags(),
		),
		readCommand("search", "x/spaces/search", "Search public X Spaces",
			requiredFlag("q", "q", "Words, hashtags or X search operators. Live and Upcoming match title words only."),
			textFlag("query-type", "queryType", "Choose Latest, Top, Live or Upcoming. The default is Latest."),
			pageFlags(pageOf20),
			fieldFlags(),
		),
	}
}

func leagueFlag(leagues []string) []cli.Flag {
	choices := strings.Join(leagues, " or ")
	return []cli.Flag{&requestflag.String{
		Name:      "league",
		Usage:     "Required. Choose " + choices + ".",
		Required:  true,
		PathParam: "league",
		Validator: func(value string) error {
			if value != "" && !slices.Contains(leagues, strings.ToLower(value)) {
				return fmt.Errorf("choose %s for --league", choices)
			}
			return nil
		},
	}}
}

func xSportReads() []*cli.Command {
	leagues := []string{"nfl", "ncaafb"}
	nfl := []string{"nfl"}
	return []*cli.Command{
		readCommand("list-games", "x/sports/{league}/games", "List NFL or college football games with teams and scores",
			leagueFlag(leagues),
			textFlag("from", "from", "Start of the window, as an ISO 8601 date or time, such as 2026-10-01."),
			textFlag("to", "to", "End of the window, in the same forms as from."),
			textFlag("team", "team", "Team ID. Each game lists its teamIds."),
			fieldFlags(),
		),
		gameCommand("retrieve-scoreboard", "", "Get a game's teams, score, clock and venue", leagues),
		gameCommand("retrieve-audience", "/audience", "Get a game's live viewers, fan picks and chat state", leagues),
		gameCommand("retrieve-box-score", "/box-score", "Get each team's totals and each player's stats for a game", leagues),
		gameCommand("retrieve-player-props", "/player-props", "Get the player prop lines and odds X shows for an NFL game", nfl),
		gameCommand("retrieve-plays", "/plays", "List every drive and play of a game", leagues),
		gameCommand("retrieve-posts", "/posts", "List a game's top or latest posts", leagues,
			textFlag("query-type", "queryType", "Choose Top or Latest. The default is Top."),
			pageFlags(pageOf20),
		),
		gameCommand("retrieve-roster", "/roster", "List both teams' players for an NFL game", nfl),
	}
}

func gameCommand(name, suffix, usage string, leagues []string, flags ...[]cli.Flag) *cli.Command {
	return readCommand(name, "x/sports/{league}/games/{id}"+suffix, usage,
		leagueFlag(leagues),
		pathFlag("id", gameID),
		slices.Concat(flags...),
		fieldFlags(),
	)
}

func xTweetReads() []*cli.Command {
	return []*cli.Command{
		readCommand("check-repost", "x/tweets/{id}/retweeters/check", "Check for a recent repost. Older reposts can be missing when complete is false.",
			pathFlag("id", tweetID),
			requiredFlag("user", "user", userID),
			fieldFlags(),
		),
		readCommand("embed", "x/tweets/{id}/embed", "Get the HTML that embeds a tweet on a website",
			pathFlag("id", tweetID),
			textFlag("theme", "theme", "Choose light or dark. X uses light by default."),
			switchFlag("hide-media", "hideMedia", "Leave out photos, videos and link cards."),
			switchFlag("hide-thread", "hideThread", "Leave out the tweet this one replies to."),
			switchFlag("omit-script", "omitScript", "Leave out the widget script tag."),
			fieldFlags(),
		),
		readCommand("get-hidden-replies", "x/tweets/{id}/hidden-replies", "List the replies a tweet's author hid, oldest first",
			pathFlag("id", tweetID),
			pageFlags(pageOf20),
			postFilterFlags(),
			fieldFlags(),
		),
		readCommand("get-insights", "x/tweets/{id}/insights", "Get a tweet's engagement rates",
			pathFlag("id", tweetID),
			fieldFlags(),
		),
		readCommand("get-retweeter-ids", "x/tweets/{id}/retweeter-ids", "List the user IDs of a tweet's retweeters",
			pathFlag("id", tweetID),
			pageFlags(pageOfUsers),
		),
		readCommand("get-subtitles", "x/tweets/{id}/subtitles", "Get the caption tracks of a tweet's videos",
			pathFlag("id", tweetID),
			fieldFlags(),
		),
		readCommand("list-top", "x/tweets/top", "List the tweets X ranks highest over the last day, week or month",
			textFlag("metric", "metric", "Choose likes, replies, quotes, bookmarks, shares or views. The default is likes."),
			textFlag("window", "window", "Choose day, week or month. The default is day."),
			textFlag("country", "country", "Country code, such as US. Choose either --country or --language."),
			textFlag("language", "language", "Language code, such as en. Choose either --country or --language."),
			pageFlags(pageOf20),
			[]cli.Flag{&requestflag.Int{
				Name:        "page-budget-ms",
				HideDefault: true,
				Usage:       "Milliseconds to wait for the page. It returns the tweets found by then.",
				HeaderPath:  "X-Xquik-Page-Budget-Ms",
			}},
			fieldFlags(),
		),
		readCommand("resolve-links", "x/links/resolve", "Get where t.co links lead",
			requiredFlag("urls", "urls", "Links that start with https://t.co, separated by commas"),
			fieldFlags(),
		),
		readCommand("translate", "x/tweets/{id}/translation", "Get X's own translation of a tweet",
			pathFlag("id", tweetID),
			requiredFlag("language", "language", "Language code to translate into, such as en, tr or pt-br"),
			fieldFlags(),
		),
	}
}

func xUserReads() []*cli.Command {
	return []*cli.Command{
		readCommand("check-shadowban", "x/users/{id}/shadowban", "Check an account for search bans, reply deboosting and other limits",
			pathFlag("id", userID),
			limitFlag("Recent posts to read. The default is 20."),
			fieldFlags(),
		),
		readCommand("retrieve-affiliates", "x/users/{id}/affiliates", "List the accounts an organization names as its affiliates",
			pathFlag("id", userID),
			pageFlags(pageOfUsers),
			userFilterFlags(),
			fieldFlags(),
		),
		readCommand("retrieve-articles", "x/users/{id}/articles", "List posts from a user's Articles tab, newest first",
			pathFlag("id", userID),
			pageFlags(pageOf20),
			postFilterFlags(),
			fieldFlags(),
		),
		readCommand("retrieve-batch-tweets", "x/users/batch/tweets", "Get the newest posts of several users",
			textFlag("ids", "ids", "User IDs, separated by commas. Choose either --ids or --usernames."),
			textFlag("usernames", "usernames", "Usernames or profile links, separated by commas. Choose either --ids or --usernames."),
			countFlag("page-size", "pageSize", "Posts per user, from 1 to 300. The default is 20."),
			fieldFlags(),
		),
		readCommand("retrieve-follower-audit", "x/users/{id}/follower-audit", "Score the quality of an account's newest followers",
			pathFlag("id", userID),
			limitFlag("Read up to 200 followers by default. Each costs 1 credit. Engagement costs 1 more."),
			fieldFlags(),
		),
		readCommand("retrieve-follower-ids", "x/users/{id}/follower-ids", "List the user IDs of a user's followers, newest first",
			pathFlag("id", userID),
			pageFlags(pageOfUserIDs),
		),
		readCommand("retrieve-following-ids", "x/users/{id}/following-ids", "List the user IDs of the accounts a user follows, newest first",
			pathFlag("id", userID),
			pageFlags(pageOfUserIDs),
		),
		readCommand("retrieve-highlights", "x/users/{id}/highlights", "List the posts on a user's Highlights tab",
			pathFlag("id", userID),
			pageFlags(pageOf20),
			postFilterFlags(),
			fieldFlags(),
		),
		readCommand("retrieve-insights", "x/users/{id}/insights", "Get a user's engagement and posting rates",
			pathFlag("id", userID),
			limitFlag("Recent posts to read. The default is 20."),
			fieldFlags(),
		),
		readCommand("retrieve-list-memberships", "x/users/{id}/list-memberships", "List the public X Lists that include a user",
			pathFlag("id", userID),
			pageFlags(pageOf20),
			fieldFlags(),
		),
		readCommand("retrieve-lists", "x/users/{id}/lists", "List the public X Lists a user created",
			pathFlag("id", userID),
			pageFlags(pageOf20),
			fieldFlags(),
		),
		readCommand("retrieve-live", "x/users/{id}/live", "Check whether a user is broadcasting live video",
			pathFlag("id", userID),
			fieldFlags(),
		),
		readCommand("retrieve-similar", "x/users/{id}/similar", "List the accounts X names as similar to a user",
			pathFlag("id", userID),
			pageFlags(pageOfUsers),
			userFilterFlags(),
			fieldFlags(),
		),
		readCommand("retrieve-subscriptions", "x/users/{id}/subscriptions", "List the creators a user subscribes to",
			pathFlag("id", userID),
			pageFlags(pageOfUsers),
			userFilterFlags(),
			fieldFlags(),
		),
		readCommand("translate-bio", "x/users/{id}/translation", "Get X's own translation of a user's bio",
			pathFlag("id", userID),
			requiredFlag("language", "language", "Language code to translate into, such as en, tr or pt-br"),
			fieldFlags(),
		),
	}
}

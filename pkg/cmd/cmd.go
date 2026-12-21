// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

// Package cmd defines the x-twitter-scraper commands, which call the Xquik API.
package cmd

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Xquik-dev/x-twitter-scraper-cli/internal/autocomplete"
	"github.com/Xquik-dev/x-twitter-scraper-cli/internal/requestflag"
	docs "github.com/urfave/cli-docs/v3"
	"github.com/urfave/cli/v3"
)

var (
	Command            *cli.Command
	CommandErrorBuffer bytes.Buffer
)

func init() {
	Command = newCommand()
}

func newCommand() *cli.Command {
	return &cli.Command{
		Name:      "x-twitter-scraper",
		Usage:     "X API & Twitter API CLI by Xquik",
		Suggest:   true,
		Version:   Version,
		ErrWriter: &CommandErrorBuffer,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "debug",
				Usage: "Enable debug logging",
			},
			&cli.StringFlag{
				Name:        "base-url",
				DefaultText: "url",
				Usage:       "Override the base URL for API requests",
				Validator: func(baseURL string) error {
					return ValidateBaseURL(baseURL, "--base-url")
				},
			},
			&cli.StringFlag{
				Name:  "format",
				Usage: "Output format for response data. Choose " + formatChoices() + ".",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return errors.New("Choose " + formatChoices() + ".")
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "format-error",
				Usage: "Output format for error data. Choose " + formatChoices() + ".",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return errors.New("Choose " + formatChoices() + ".")
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "transform",
				Usage: "The GJSON transformation for data output.",
			},
			&cli.StringFlag{
				Name:  "transform-error",
				Usage: "The GJSON transformation for errors.",
			},
			&cli.BoolFlag{
				Name:    "raw-output",
				Aliases: []string{"r"},
				Usage:   "If the result is a string, print it without JSON quotes. This can be useful for making output transforms talk to non-JSON-based systems.",
			},
			&requestflag.String{
				Name:    "api-key",
				Usage:   "Xquik API key",
				Sources: cli.EnvVars("X_TWITTER_SCRAPER_API_KEY"),
			},
			&requestflag.String{
				Name:    "bearer-token",
				Usage:   "OAuth 2.1 access token",
				Sources: cli.EnvVars("X_TWITTER_SCRAPER_BEARER_TOKEN"),
			},
		},
		Commands: []*cli.Command{
			{
				Name:     "account",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&accountRetrieve,
					&accountSetXUsername,
					&accountUpdateLocale,
				},
			},
			{
				Name:     "subscribe",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&subscribeCreate,
				},
			},
			{
				Name:     "compose",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&composeCreate,
				},
			},
			{
				Name:     "drafts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&draftsCreate,
					&draftsRetrieve,
					&draftsList,
					&draftsDelete,
				},
			},
			{
				Name:     "styles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&stylesRetrieve,
					&stylesUpdate,
					&stylesList,
					&stylesDelete,
					&stylesAnalyze,
					&stylesCompare,
					&stylesGetPerformance,
				},
			},
			{
				Name:     "radar",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&radarRetrieveTrendingTopics,
				},
			},
			{
				Name:     "monitors",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&monitorsCreate,
					&monitorsRetrieve,
					&monitorsUpdate,
					&monitorsList,
					&monitorsDeactivate,
				},
			},
			{
				Name:     "monitors:keywords",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&monitorsKeywordsCreate,
					&monitorsKeywordsRetrieve,
					&monitorsKeywordsUpdate,
					&monitorsKeywordsList,
					&monitorsKeywordsDeactivate,
				},
			},
			{
				Name:     "events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&eventsRetrieve,
					&eventsList,
				},
			},
			{
				Name:     "extractions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&extractionsRetrieve,
					&extractionsList,
					&extractionsEstimateCost,
					&extractionsExportResults,
					&extractionsRun,
				},
			},
			{
				Name:     "draws",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&drawsRetrieve,
					&drawsList,
					&drawsExport,
					&drawsRun,
				},
			},
			{
				Name:     "webhooks",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&webhooksCreate,
					&webhooksUpdate,
					&webhooksList,
					&webhooksDeactivate,
					&webhooksListDeliveries,
					&webhooksResume,
					&webhooksTest,
				},
			},
			{
				Name:     "x",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: slices.Concat([]*cli.Command{
					&xGetArticle,
					&xGetHomeTimeline,
					&xGetNotifications,
					&xGetTrends,
				}, xReads()),
			},
			{
				Name:     "x:write-actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&xWriteActionsRetrieve,
				},
			},
			{
				Name:     "x:tweets",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: slices.Concat([]*cli.Command{
					&xTweetsCreate,
					&xTweetsRetrieve,
					&xTweetsList,
					&xTweetsDelete,
					&xTweetsGetFavoriters,
					&xTweetsGetQuotes,
					&xTweetsGetReplies,
					&xTweetsGetRetweeters,
					&xTweetsGetThread,
					&xTweetsSearch,
				}, xTweetReads()),
			},
			{
				Name:     "x:tweets:like",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&xTweetsLikeCreate,
					&xTweetsLikeDelete,
				},
			},
			{
				Name:     "x:tweets:retweet",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&xTweetsRetweetCreate,
					&xTweetsRetweetDelete,
				},
			},
			{
				Name:     "x:users",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: slices.Concat([]*cli.Command{
					&xUsersRetrieve,
					&xUsersRemoveFollower,
					&xUsersRetrieveBatch,
					&xUsersRetrieveFollowers,
					&xUsersRetrieveFollowersYouKnow,
					&xUsersRetrieveFollowing,
					&xUsersRetrieveLikes,
					&xUsersRetrieveMedia,
					&xUsersRetrieveMentions,
					&xUsersRetrieveReplies,
					&xUsersRetrieveSearch,
					&xUsersRetrieveTweets,
					&xUsersRetrieveVerifiedFollowers,
				}, xUserReads()),
			},
			{
				Name:     "x:users:follow",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&xUsersFollowCreate,
					&xUsersFollowDeleteAll,
				},
			},
			{
				Name:     "x:followers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&xFollowersCheck,
				},
			},
			{
				Name:     "x:dm",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&xDmRetrieveHistory,
					&xDmSend,
				},
			},
			{
				Name:     "x:media",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&xMediaDownload,
					&xMediaUpload,
				},
			},
			{
				Name:     "x:profile",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&xProfileUpdate,
					&xProfileUpdateAvatar,
					&xProfileUpdateBanner,
				},
			},
			{
				Name:     "x:communities",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: slices.Concat([]*cli.Command{
					&xCommunitiesCreate,
					&xCommunitiesDelete,
					&xCommunitiesRetrieveInfo,
					&xCommunitiesRetrieveMembers,
					&xCommunitiesRetrieveModerators,
					&xCommunitiesRetrieveSearch,
				}, xCommunityReads()),
			},
			{
				Name:     "x:communities:join",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&xCommunitiesJoinCreate,
					&xCommunitiesJoinDeleteAll,
				},
			},
			{
				Name:     "x:communities:tweets",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&xCommunitiesTweetsList,
					&xCommunitiesTweetsListByCommunity,
				},
			},
			{
				Name:     "x:communities:media",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: xCommunityMediaReads(),
			},
			{
				Name:     "x:accounts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&xAccountsCreate,
					&xAccountsRetrieve,
					&xAccountsList,
					&xAccountsDelete,
					&xAccountsBulkRetry,
					&xAccountsReauth,
				},
			},
			{
				Name:     "x:account-connection-challenges",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&xAccountConnectionChallengesSubmit,
				},
			},
			{
				Name:     "x:account-connection-attempts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&xAccountConnectionAttemptsRetrieve,
				},
			},
			{
				Name:     "x:bookmarks",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&xBookmarksList,
					&xBookmarksRetrieveFolders,
				},
			},
			{
				Name:     "x:lists",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: slices.Concat([]*cli.Command{
					&xListsRetrieveFollowers,
					&xListsRetrieveMembers,
					&xListsRetrieveTweets,
				}, xListReads()),
			},
			{
				Name:     "x:community-notes",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: xCommunityNoteReads(),
			},
			{
				Name:     "x:spaces",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: xSpaceReads(),
			},
			{
				Name:     "x:broadcasts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: xBroadcastReads(),
			},
			{
				Name:     "x:sports",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: xSportReads(),
			},
			{
				Name:     "trends",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&trendsList,
				},
			},
			{
				Name:     "support:attachments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&supportAttachmentsDownload,
				},
			},
			{
				Name:     "support:tickets",
				Usage:    "Report issues, request features or check replies with Xquik Support",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&supportTicketsCreate,
					&supportTicketsRetrieve,
					&supportTicketsUpdate,
					&supportTicketsList,
					&supportTicketsReply,
				},
			},
			{
				Name:     "credits",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&creditsRedirectTopupCheckout,
					&creditsRetrieveBalance,
					&creditsRetrieveTopupStatus,
					&creditsTopupBalance,
				},
			},
			{
				Name:     "guest-wallets",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&guestWalletsCreate,
					&guestWalletsRetrieveStatus,
					&guestWalletsTopup,
				},
			},
			{
				Name:            "@manpages",
				Usage:           "Generate documentation for 'man'",
				UsageText:       "x-twitter-scraper @manpages [-o x-twitter-scraper.1] [--gzip]",
				Hidden:          true,
				Action:          generateManpages,
				HideHelpCommand: true,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "write manpages to the given folder",
						Value:   "man",
					},
					&cli.BoolFlag{
						Name:    "gzip",
						Aliases: []string{"z"},
						Usage:   "output gzipped manpage files to .gz",
						Value:   true,
					},
					&cli.BoolFlag{
						Name:  "text",
						Usage: "output uncompressed text files",
						Value: false,
					},
				},
			},
			{
				Name:            "__complete",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.ExecuteShellCompletion,
			},
			{
				Name:            "@completion",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.OutputCompletionScript,
			},
		},
		HideHelpCommand: true,
	}
}

func generateManpages(ctx context.Context, c *cli.Command) error {
	manpage, err := docs.ToManWithSection(Command, 1)
	if err != nil {
		return err
	}
	dir := c.String("output")
	err = os.MkdirAll(filepath.Join(dir, "man1"), 0755)
	if err != nil {
		return err
	}
	if c.Bool("text") {
		file, err := os.Create(filepath.Join(dir, "man1", "x-twitter-scraper.1"))
		if err != nil {
			return err
		}
		defer file.Close()
		if _, err := file.WriteString(manpage); err != nil {
			return err
		}
	}
	if c.Bool("gzip") {
		file, err := os.Create(filepath.Join(dir, "man1", "x-twitter-scraper.1.gz"))
		if err != nil {
			return err
		}
		defer file.Close()
		gzWriter := gzip.NewWriter(file)
		defer gzWriter.Close()
		_, err = gzWriter.Write([]byte(manpage))
		if err != nil {
			return err
		}
	}
	fmt.Printf("Wrote manpages to %s\n", dir)
	return nil
}

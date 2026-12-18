// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func runAgainst(t *testing.T, status int, args ...string) ([]*http.Request, error) {
	t.Helper()
	var requests []*http.Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte("{}"))
	}))
	defer server.Close()
	command := newCommand()
	command.Writer = io.Discard
	command.ErrWriter = io.Discard
	err := command.Run(context.Background(), append([]string{"x-twitter-scraper", "--api-key", "test-key", "--base-url", server.URL}, args...))
	return requests, err
}

func TestReadCommandsSendTheirRequest(t *testing.T) {
	tests := map[string]string{
		"x autocomplete-search --q nas --types users,topics --limit 5":                 "/x/search/autocomplete?limit=5&q=nas&types=users%2Ctopics",
		"x get-hashflags --q football --active-only=false":                             "/x/hashflags?activeOnly=false&q=football",
		"x get-news-story-versions 123":                                                "/x/news/123/versions",
		"x get-trend-locations --country TR --place-type town":                         "/x/trends/locations?country=TR&placeType=town",
		"x get-trends-history --woeid 1 --from 7d --every 1d --count 10":               "/x/trends/history?count=10&every=1d&from=7d&woeid=1",
		"x search-places --q istanbul":                                                 "/x/places/search?q=istanbul",
		"x:broadcasts retrieve 1abc":                                                   "/x/broadcasts/1abc",
		"x:communities find --q ai":                                                    "/x/communities/find?q=ai",
		"x:communities list-popular --topic-id 301":                                    "/x/communities/popular?topicId=301",
		"x:communities list-suggested --limit 3":                                       "/x/communities/suggested?limit=3",
		"x:communities list-topics":                                                    "/x/communities/topics",
		"x:communities retrieve-analytics 15":                                          "/x/communities/15/analytics",
		"x:communities search-members 15 --q marc --min-followers 10":                  "/x/communities/15/members/search?minFollowers=10&q=marc",
		"x:communities:media list 15 --media-type videos":                              "/x/communities/15/media?mediaType=videos",
		"x:community-notes retrieve-contributor ardent-beach-friarbird":                "/x/community-notes/contributors/ardent-beach-friarbird",
		"x:community-notes list-contributor-notes ardent-beach-friarbird --cursor abc": "/x/community-notes/contributors/ardent-beach-friarbird/notes?cursor=abc",
		"x:community-notes list-contributor-deleted-notes ardent-beach-friarbird":      "/x/community-notes/contributors/ardent-beach-friarbird/deleted-notes",
		"x:lists retrieve 41":                                                          "/x/lists/41",
		"x:lists retrieve-search --q news":                                             "/x/lists/search?q=news",
		"x:spaces retrieve 1xyz":                                                       "/x/spaces/1xyz",
		"x:spaces retrieve-replay 1xyz":                                                "/x/spaces/1xyz/replay",
		"x:spaces search --q solana --query-type Live":                                 "/x/spaces/search?q=solana&queryType=Live",
		"x:sports list-games nfl --from 2026-10-01 --team 12":                          "/x/sports/nfl/games?from=2026-10-01&team=12",
		"x:sports retrieve-scoreboard nfl 77":                                          "/x/sports/nfl/games/77",
		"x:sports retrieve-audience --id 77 nfl":                                       "/x/sports/nfl/games/77/audience",
		"x:sports retrieve-box-score ncaafb 77":                                        "/x/sports/ncaafb/games/77/box-score",
		"x:sports retrieve-player-props nfl 77":                                        "/x/sports/nfl/games/77/player-props",
		"x:sports retrieve-plays nfl 77":                                               "/x/sports/nfl/games/77/plays",
		"x:sports retrieve-posts nfl 77 --query-type Latest":                           "/x/sports/nfl/games/77/posts?queryType=Latest",
		"x:sports retrieve-roster nfl 77":                                              "/x/sports/nfl/games/77/roster",
		"x:tweets check-repost 20 --user nasa":                                         "/x/tweets/20/retweeters/check?user=nasa",
		"x:tweets embed 20 --theme dark --hide-media":                                  "/x/tweets/20/embed?hideMedia=true&theme=dark",
		"x:tweets get-hidden-replies 20 --min-faves 2":                                 "/x/tweets/20/hidden-replies?minFaves=2",
		"x:tweets get-insights 20":                                                     "/x/tweets/20/insights",
		"x:tweets get-retweeter-ids 20 --page-size 5":                                  "/x/tweets/20/retweeter-ids?pageSize=5",
		"x:tweets get-subtitles 20":                                                    "/x/tweets/20/subtitles",
		"x:tweets list-top --metric views --window week":                               "/x/tweets/top?metric=views&window=week",
		"x:tweets resolve-links --urls https://t.co/a":                                 "/x/links/resolve?urls=https%3A%2F%2Ft.co%2Fa",
		"x:tweets translate https://x.com/nasa/status/20 --language tr":                "/x/tweets/https:%2F%2Fx.com%2Fnasa%2Fstatus%2F20/translation?language=tr",
		"x:users check-shadowban nasa --fields overall --omit checks":                  "/x/users/nasa/shadowban?fields=overall&omit=checks",
		"x:users retrieve-affiliates nasa --verified-only":                             "/x/users/nasa/affiliates?verifiedOnly=true",
		"x:users retrieve-articles nasa":                                               "/x/users/nasa/articles",
		"x:users retrieve-batch-tweets --usernames nasa,esa --page-size 2":             "/x/users/batch/tweets?pageSize=2&usernames=nasa%2Cesa",
		"x:users retrieve-follower-audit nasa --limit 50":                              "/x/users/nasa/follower-audit?limit=50",
		"x:users retrieve-follower-ids nasa":                                           "/x/users/nasa/follower-ids",
		"x:users retrieve-following-ids nasa":                                          "/x/users/nasa/following-ids",
		"x:users retrieve-highlights nasa":                                             "/x/users/nasa/highlights",
		"x:users retrieve-insights --id nasa":                                          "/x/users/nasa/insights",
		"x:users retrieve-list-memberships nasa":                                       "/x/users/nasa/list-memberships",
		"x:users retrieve-lists nasa":                                                  "/x/users/nasa/lists",
		"x:users retrieve-live nasa":                                                   "/x/users/nasa/live",
		"x:users retrieve-similar nasa":                                                "/x/users/nasa/similar",
		"x:users retrieve-subscriptions nasa":                                          "/x/users/nasa/subscriptions",
		"x:users translate-bio nasa --language en":                                     "/x/users/nasa/translation?language=en",
	}
	for args, target := range tests {
		t.Run(args, func(t *testing.T) {
			requests, err := runAgainst(t, http.StatusOK, strings.Fields(args)...)
			require.NoError(t, err)
			require.Len(t, requests, 1)
			require.Equal(t, http.MethodGet, requests[0].Method)
			require.Equal(t, target, requests[0].RequestURI)
		})
	}
}

func TestListTopSendsThePageBudgetHeader(t *testing.T) {
	requests, err := runAgainst(t, http.StatusOK, "x:tweets", "list-top", "--page-budget-ms", "9000")
	require.NoError(t, err)
	require.Len(t, requests, 1)
	require.Equal(t, "9000", requests[0].Header.Get("X-Xquik-Page-Budget-Ms"))
}

func TestReadCommandsStopBeforeABadRequest(t *testing.T) {
	tests := map[string]struct {
		args    []string
		message string
	}{
		"missing path flag":     {[]string{"x:tweets", "get-insights"}, `required flag "id" is missing. Run 'x-twitter-scraper x:tweets get-insights --help' for usage`},
		"empty path flag":       {[]string{"x:tweets", "get-insights", "--id", ""}, `required flag "id" is empty. Run 'x-twitter-scraper x:tweets get-insights --help' for usage`},
		"missing query flag":    {[]string{"x:tweets", "translate", "20"}, `required flag "language" is missing. Run 'x-twitter-scraper x:tweets translate --help' for usage`},
		"too many arguments":    {[]string{"x:sports", "retrieve-plays", "nfl", "77", "extra"}, "Unexpected extra arguments [extra]. Remove them, then run the command again."},
		"argument without path": {[]string{"x", "get-hashflags", "football"}, "Unexpected extra arguments [football]. Remove them, then run the command again."},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			requests, err := runAgainst(t, http.StatusOK, test.args...)
			require.EqualError(t, err, test.message)
			require.Empty(t, requests)
		})
	}
}

func TestReadCommandsReturnTheAPIError(t *testing.T) {
	requests, err := runAgainst(t, http.StatusBadRequest, "x:tweets", "get-insights", "nope")
	require.ErrorContains(t, err, "400")
	require.Len(t, requests, 1)
}

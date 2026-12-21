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
	"sync"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func runAgainst(t *testing.T, status int, args ...string) ([]*http.Request, error) {
	t.Helper()
	return runReadResponse(t, status, "{}", args...)
}

func runReadResponse(t *testing.T, status int, body string, args ...string) ([]*http.Request, error) {
	t.Helper()
	var requests []*http.Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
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
		"x:communities list-popular --topic technology":                                "/x/communities/popular?topic=technology",
		"x:communities list-popular --topic-id 301":                                    "/x/communities/popular?topicId=301",
		"x:communities list-suggested --limit 3":                                       "/x/communities/suggested?limit=3",
		"x:communities list-topics":                                                    "/x/communities/topics",
		"x:communities retrieve-analytics 15":                                          "/x/communities/15/analytics",
		"x:communities search-members 15 --q marc --min-followers 10":                  "/x/communities/15/members/search?minFollowers=10&q=marc",
		"x:communities:media list 15 --media-type videos --min-likes 2":                "/x/communities/15/media?mediaType=videos&minLikes=2",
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
		"x:sports retrieve-roster NFL 77":                                              "/x/sports/NFL/games/77/roster",
		"x:tweets check-repost 20 --user nasa":                                         "/x/tweets/20/retweeters/check?user=nasa",
		"x:tweets embed 20 --theme dark --hide-media":                                  "/x/tweets/20/embed?hideMedia=true&theme=dark",
		"x:tweets get-hidden-replies 20 --min-faves 2":                                 "/x/tweets/20/hidden-replies?minLikes=2",
		"x:tweets get-insights 20":                                                     "/x/tweets/20/insights",
		"x:tweets get-retweeter-ids 20 --page-size 5":                                  "/x/tweets/20/retweeter-ids?pageSize=5",
		"x:tweets get-subtitles 20":                                                    "/x/tweets/20/subtitles",
		"x:tweets list-top --metric views --window week --country US":                  "/x/tweets/top?country=US&metric=views&window=week",
		"x:tweets resolve-links --urls https://t.co/a":                                 "/x/links/resolve?urls=https%3A%2F%2Ft.co%2Fa",
		"x:tweets translate https://x.com/nasa/status/20 --language tr":                "/x/tweets/https:%2F%2Fx.com%2Fnasa%2Fstatus%2F20/translation?language=tr",
		"x:users check-shadowban nasa --fields overall --omit checks":                  "/x/users/nasa/shadowban?fields=overall&omit=checks",
		"x:users retrieve-affiliates nasa --verified-only":                             "/x/users/nasa/affiliates?verifiedOnly=true",
		"x:users retrieve-articles nasa --min-likes 0":                                 "/x/users/nasa/articles?minLikes=0",
		"x:users retrieve-batch-tweets --ids 1,2":                                      "/x/users/batch/tweets?ids=1%2C2",
		"x:users retrieve-batch-tweets --usernames nasa,esa --page-size 2":             "/x/users/batch/tweets?pageSize=2&usernames=nasa%2Cesa",
		"x:users retrieve-follower-audit nasa --limit 50":                              "/x/users/nasa/follower-audit?limit=50",
		"x:users retrieve-follower-ids nasa":                                           "/x/users/nasa/follower-ids",
		"x:users retrieve-following-ids nasa":                                          "/x/users/nasa/following-ids",
		"x:users retrieve-highlights nasa --min-likes 3":                               "/x/users/nasa/highlights?minLikes=3",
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
		"missing path flag":       {[]string{"x:tweets", "get-insights"}, `required flag "id" is missing. Run 'x-twitter-scraper x:tweets get-insights --help' for usage`},
		"empty path flag":         {[]string{"x:tweets", "get-insights", "--id", ""}, `required flag "id" is empty. Run 'x-twitter-scraper x:tweets get-insights --help' for usage`},
		"empty query flag":        {[]string{"x:spaces", "search", "--q", ""}, `required flag "q" is empty. Run 'x-twitter-scraper x:spaces search --help' for usage`},
		"blank required language": {[]string{"x:tweets", "translate", "20", "--language", "  "}, `required flag "language" is empty. Run 'x-twitter-scraper x:tweets translate --help' for usage`},
		"missing query flag":      {[]string{"x:tweets", "translate", "20"}, `required flag "language" is missing. Run 'x-twitter-scraper x:tweets translate --help' for usage`},
		"too many arguments":      {[]string{"x:sports", "retrieve-plays", "nfl", "77", "extra"}, "Unexpected extra arguments [extra]. Remove them, then run the command again."},
		"argument without path":   {[]string{"x", "get-hashflags", "football"}, "Unexpected extra arguments [football]. Remove them, then run the command again."},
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
	requests, err := runReadResponse(t, http.StatusBadRequest, `{"error":"invalid_tweet_id"}`,
		"--format", "jsonl", "--format-error", "json", "x:tweets", "get-insights", "nope")
	var apiErr *xtwitterscraper.Error
	require.ErrorAs(t, err, &apiErr)
	require.Equal(t, http.StatusBadRequest, apiErr.StatusCode)
	require.Contains(t, apiErr.RawJSON(), "invalid_tweet_id")
	require.Len(t, requests, 1)
}

func TestReadCommandsRejectInvalidInputs(t *testing.T) {
	for _, test := range []struct {
		args    []string
		message string
	}{
		{[]string{"x:sports", "retrieve-roster", "ncaafb", "77"}, "nfl"},
		{[]string{"x:sports", "retrieve-player-props", "--league", "NCAAFB", "77"}, "nfl"},
		{[]string{"x:sports", "list-games", "mlb"}, "nfl or ncaafb"},
		{[]string{"x:lists", "retrieve", "."}, "id"},
		{[]string{"x:users", "retrieve-highlights", "--id", ".."}, "id"},
		{[]string{"x:users", "retrieve-batch-tweets"}, "--ids or --usernames"},
		{[]string{"x:users", "retrieve-batch-tweets", "--ids", ""}, "--ids or --usernames"},
		{[]string{"x:users", "retrieve-batch-tweets", "--ids", "", "--usernames", "nasa"}, "--ids or --usernames"},
		{[]string{"x:users", "retrieve-batch-tweets", "--ids", "1", "--usernames", "nasa"}, "--ids or --usernames"},
		{[]string{"x:tweets", "list-top", "--country", "US", "--language", "en"}, "--country or --language"},
		{[]string{"x:communities", "list-popular"}, "--topic or --topic-id"},
	} {
		t.Run(strings.Join(test.args, " "), func(t *testing.T) {
			requests, err := runAgainst(t, http.StatusOK, test.args...)
			require.ErrorContains(t, err, test.message)
			require.Empty(t, requests)
		})
	}
}

func TestReadCommandsRejectTruncatedJSON(t *testing.T) {
	requests, err := runReadResponse(t, http.StatusOK, `{"data":[`, "x:lists", "retrieve", "41")
	require.ErrorContains(t, err, "JSON")
	require.Len(t, requests, 1)
}

func TestReadCommandsResumeFromTheReturnedCursor(t *testing.T) {
	const first = `{"tweets":[{"id":"123"}],"has_next_page":true,"next_cursor":"A+/=&%","next_step":"Continue"}`
	const last = `{"tweets":[{"id":"456"}],"has_next_page":false,"next_cursor":""}`
	var mu sync.Mutex
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		requests = append(requests, r.RequestURI)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("cursor") == "" {
			_, _ = io.WriteString(w, first)
			return
		}
		_, _ = io.WriteString(w, last)
	}))
	defer server.Close()

	args := []string{"--api-key", "test-key", "--base-url", server.URL, "--format", "raw", "x:users", "retrieve-highlights", "nasa"}
	page, code := runCLIProcess(t, `{"minFaves":0,"pageSize":1}`, args...)
	require.Equal(t, 0, code, page)
	require.JSONEq(t, first, page)
	cursor := gjson.Get(page, "next_cursor").String()
	next, code := runCLIProcess(t, "", append(args, "--cursor", cursor, "--page-size", "1", "--min-likes", "0")...)
	require.Equal(t, 0, code, next)
	require.JSONEq(t, last, next)
	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, []string{
		"/x/users/nasa/highlights?minLikes=0&pageSize=1",
		"/x/users/nasa/highlights?cursor=A%2B%2F%3D%26%25&minLikes=0&pageSize=1",
	}, requests)
}

func TestReadHelpMatchesTheAPI(t *testing.T) {
	for _, test := range []struct {
		group, name, want, unwanted string
	}{
		{"x:users", "retrieve-follower-ids", "The default is 5000.", "(default: 0)"},
		{"x:tweets", "list-top", "--page-budget-ms", "(default: 0)"},
		{"x:communities:media", "list", "--min-likes", "(default: 0)"},
		{"x:sports", "retrieve-roster", "Choose nfl.", "ncaafb"},
		{"x:sports", "retrieve-player-props", "Choose nfl.", "ncaafb"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var help strings.Builder
			command := newCommand()
			command.Writer = &help
			err := command.Run(context.Background(), []string{"x-twitter-scraper", test.group, test.name, "--help"})
			require.NoError(t, err)
			require.Contains(t, help.String(), test.want)
			require.NotContains(t, help.String(), test.unwanted)
		})
	}
}

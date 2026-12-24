package jira

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"scrumy/internal/models"
)

const (
	journeyPageSize    = 100
	worklogPageSize    = 5000
	worklogConcurrency = 5
	maxRateLimitWait   = 30 * time.Second
	maxRateLimitRetry  = 3
)

// getJSON performs a GET and decodes the response, waiting out short Jira rate limits.
func (c *Client) getJSON(path string, query url.Values, out any) error {
	for attempt := 0; ; attempt++ {
		resp, err := c.request("GET", path, query, nil)
		if err != nil {
			return err
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			resp.Body.Close()
			seconds, _ := strconv.Atoi(resp.Header.Get("Retry-After"))
			wait := time.Duration(max(seconds, 1)) * time.Second
			if attempt >= maxRateLimitRetry || wait > maxRateLimitWait {
				return fmt.Errorf("Jira rate limit reached, try again in %s", wait)
			}
			time.Sleep(wait)
			continue
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return fmt.Errorf("Jira request failed with status %d: %s", resp.StatusCode, string(body))
		}
		return json.NewDecoder(resp.Body).Decode(out)
	}
}

// searchAll follows nextPageToken until Jira stops returning one. A page may hold
// fewer issues than requested, so the page size says nothing about being done.
func (c *Client) searchAll(jql, fields string) ([]jiraSearchIssue, error) {
	var all []jiraSearchIssue
	token := ""
	for {
		q := url.Values{}
		q.Set("jql", jql)
		q.Set("fields", fields)
		q.Set("maxResults", strconv.Itoa(journeyPageSize))
		if token != "" {
			q.Set("nextPageToken", token)
		}

		var page struct {
			Issues        []jiraSearchIssue `json:"issues"`
			NextPageToken string            `json:"nextPageToken"`
		}
		if err := c.getJSON("/rest/api/3/search/jql", q, &page); err != nil {
			return nil, err
		}
		all = append(all, page.Issues...)

		if page.NextPageToken == "" {
			return all, nil
		}
		if page.NextPageToken == token {
			return nil, fmt.Errorf("Jira repeated a page token")
		}
		token = page.NextPageToken
	}
}

// worklogsBetween returns every worklog of an issue started within [from, to].
func (c *Client) worklogsBetween(issueKey string, from, to time.Time) ([]jiraWorklog, error) {
	var all []jiraWorklog
	for {
		q := url.Values{}
		q.Set("startAt", strconv.Itoa(len(all)))
		q.Set("maxResults", strconv.Itoa(worklogPageSize))
		q.Set("startedAfter", strconv.FormatInt(from.UnixMilli()-1, 10))
		q.Set("startedBefore", strconv.FormatInt(to.UnixMilli()+1, 10))

		var page jiraWorklogPage
		if err := c.getJSON(fmt.Sprintf("/rest/api/3/issue/%s/worklog", url.PathEscape(issueKey)), q, &page); err != nil {
			return nil, err
		}
		all = append(all, page.Worklogs...)

		n := len(page.Worklogs)
		if n == 0 || (n < max(page.MaxResults, n+1) && len(all) >= page.Total) {
			return all, nil
		}
	}
}

// accountTimeZone is the zone Jira uses to interpret the dates in our JQL.
func (c *Client) accountTimeZone() *time.Location {
	var me struct {
		TimeZone string `json:"timeZone"`
	}
	if err := c.getJSON("/rest/api/3/myself", nil, &me); err != nil || me.TimeZone == "" {
		return time.UTC
	}
	loc, err := time.LoadLocation(me.TimeZone)
	if err != nil {
		return time.UTC
	}
	return loc
}

// FindAccountIDByEmail resolves a Jira account from an email address. Jira may hide
// emails in the response, so a single result without one is accepted.
func (c *Client) FindAccountIDByEmail(email string) (string, error) {
	var users []struct {
		AccountID   string `json:"accountId"`
		AccountType string `json:"accountType"`
		Email       string `json:"emailAddress"`
	}
	if err := c.getJSON("/rest/api/3/user/search", url.Values{"query": {email}}, &users); err != nil {
		return "", err
	}

	var hidden []string
	for _, u := range users {
		if u.AccountType != "" && u.AccountType != "atlassian" {
			continue
		}
		if strings.EqualFold(u.Email, email) {
			return u.AccountID, nil
		}
		if u.Email == "" {
			hidden = append(hidden, u.AccountID)
		}
	}
	if len(hidden) == 1 {
		return hidden[0], nil
	}
	return "", fmt.Errorf("no unique Jira account found for %s", email)
}

// FetchUserJourney lists the work items one person logged time on between two dates,
// plus those assigned to them that moved to the Done category between those dates.
// Both dates are inclusive.
func (c *Client) FetchUserJourney(accountID string, start, end time.Time, spField string) (*models.UserJourney, error) {
	if spField == "" {
		detected, err := c.DetectStoryPointsField()
		if err == nil {
			spField = detected
		} else {
			spField = "customfield_10016"
		}
	}

	loc := c.accountTimeZone()
	from := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, loc)
	to := time.Date(end.Year(), end.Month(), end.Day()+1, 0, 0, 0, 0, loc).Add(-time.Millisecond)
	startStr, endStr := start.Format("2006-01-02"), end.Format("2006-01-02")
	account := strconv.Quote(accountID)
	fields := "summary,status,assignee,issuetype,statuscategorychangeddate," + spField

	logged, err := c.searchAll(fmt.Sprintf(
		`worklogAuthor = %s AND worklogDate >= "%s" AND worklogDate <= "%s"`,
		account, startStr, endStr), fields+",worklog")
	if err != nil {
		return nil, err
	}
	completed, err := c.searchAll(fmt.Sprintf(
		`assignee = %s AND statusCategory = Done AND statusCategoryChangedDate >= "%s" AND statusCategoryChangedDate <= "%s 23:59"`,
		account, startStr, endStr), fields)
	if err != nil {
		return nil, err
	}

	// Hours per issue. The search embeds only the first few worklogs of an issue,
	// so fetch the rest separately where there are more.
	seconds := make([]float64, len(logged))
	lastLogged := make([]time.Time, len(logged))
	errs := make([]error, len(logged))
	slots := make(chan struct{}, worklogConcurrency)
	var wg sync.WaitGroup
	for i, issue := range logged {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-slots }()

			var page jiraWorklogPage
			raw, ok := issue.RawFields["worklog"]
			worklogs := []jiraWorklog(nil)
			if ok && json.Unmarshal(raw, &page) == nil && page.Total <= len(page.Worklogs) {
				worklogs = page.Worklogs
			} else if worklogs, errs[i] = c.worklogsBetween(issue.Key, from, to); errs[i] != nil {
				return
			}

			for _, wl := range worklogs {
				started, err := parseJiraTime(wl.Started)
				if wl.Author.AccountID != accountID || err != nil || started.Before(from) || started.After(to) {
					continue
				}
				seconds[i] += wl.TimeSpentSeconds
				if started.After(lastLogged[i]) {
					lastLogged[i] = started
				}
			}
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			return nil, fmt.Errorf("worklogs of %s: %w", logged[i].Key, err)
		}
	}

	items := map[string]*models.UserJourneyItem{}
	itemFor := func(issue jiraSearchIssue) *models.UserJourneyItem {
		if item, ok := items[issue.Key]; ok {
			return item
		}
		item := &models.UserJourneyItem{Key: issue.Key}
		var status jiraStatus
		var assignee jiraUser
		var issueType struct {
			Name string `json:"name"`
		}
		_ = json.Unmarshal(issue.RawFields["summary"], &item.Summary)
		_ = json.Unmarshal(issue.RawFields["status"], &status)
		_ = json.Unmarshal(issue.RawFields["assignee"], &assignee)
		_ = json.Unmarshal(issue.RawFields["issuetype"], &issueType)
		item.Status = status.Name
		item.StatusCategoryKey = status.StatusCategory.Key
		item.AssigneeName = assignee.DisplayName
		item.AssignedToMe = assignee.AccountID == accountID
		item.IssueType = issueType.Name
		item.StoryPoints = getFloat64FromRaw(issue.RawFields[spField])
		items[issue.Key] = item
		return item
	}

	totalSeconds := 0.0
	for i, issue := range logged {
		// worklogAuthor and worklogDate are not guaranteed to match the same worklog.
		if lastLogged[i].IsZero() {
			continue
		}
		item := itemFor(issue)
		item.HoursLogged = round2(seconds[i] / 3600)
		item.LastLoggedDate = lastLogged[i].In(loc).Format("2006-01-02")
		item.ActivityDate = item.LastLoggedDate
		totalSeconds += seconds[i]
	}
	for _, issue := range completed {
		item := itemFor(issue)
		var changed string
		_ = json.Unmarshal(issue.RawFields["statuscategorychangeddate"], &changed)
		if t, err := parseJiraTime(changed); err == nil {
			item.CompletedDate = t.In(loc).Format("2006-01-02")
			item.ActivityDate = max(item.ActivityDate, item.CompletedDate)
		}
		item.CompletedByMe = true
	}

	journey := &models.UserJourney{
		StartDate: startStr,
		EndDate:   endStr,
		Items:     []models.UserJourneyItem{},
	}
	for _, item := range items {
		journey.Items = append(journey.Items, *item)
		if item.CompletedByMe {
			journey.Totals.CompletedCount++
			journey.Totals.CompletedStoryPoints += item.StoryPoints
		}
		if item.LastLoggedDate != "" {
			journey.Totals.LoggedCount++
		}
	}
	journey.Totals.HoursLogged = round2(totalSeconds / 3600)
	journey.Totals.CompletedStoryPoints = round2(journey.Totals.CompletedStoryPoints)

	sort.Slice(journey.Items, func(i, j int) bool {
		a, b := journey.Items[i], journey.Items[j]
		if a.ActivityDate != b.ActivityDate {
			return a.ActivityDate > b.ActivityDate
		}
		return a.Key < b.Key
	})
	return journey, nil
}

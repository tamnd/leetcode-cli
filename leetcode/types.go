package leetcode

import "strings"

// Problem is emitted by the list command.
type Problem struct {
	Rank       int    `json:"rank"`
	ID         string `json:"id"`
	Title      string `json:"title"`
	Slug       string `json:"slug"`
	Difficulty string `json:"difficulty"`
	Tags       string `json:"tags"` // comma-separated, up to 3 tags
	URL        string `json:"url"`
}

// DailyChallenge is emitted by the daily command.
type DailyChallenge struct {
	Date       string `json:"date"`
	ID         string `json:"id"`
	Title      string `json:"title"`
	Slug       string `json:"slug"`
	Difficulty string `json:"difficulty"`
	Tags       string `json:"tags"`
	URL        string `json:"url"`
}

// QuestionDetail is emitted by the question command.
type QuestionDetail struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Slug       string `json:"slug"`
	Difficulty string `json:"difficulty"`
	Tags       string `json:"tags"`
	Content    string `json:"content"`  // HTML stripped to plain text
	Examples   string `json:"examples"` // exampleTestcaseList joined
	URL        string `json:"url"`
}

// ─── GraphQL wire types ───────────────────────────────────────────────────────

type lcTag struct {
	Name string `json:"name"`
}

type lcProblemWire struct {
	FrontendID string  `json:"frontendQuestionId"`
	Title      string  `json:"title"`
	TitleSlug  string  `json:"titleSlug"`
	Difficulty string  `json:"difficulty"`
	TopicTags  []lcTag `json:"topicTags"`
}

type lcDailyWire struct {
	Date     string        `json:"date"`
	Link     string        `json:"link"`
	Question lcProblemWire `json:"question"`
}

type lcQuestionWire struct {
	FrontendID          string   `json:"frontendQuestionId"`
	Title               string   `json:"title"`
	TitleSlug           string   `json:"titleSlug"`
	Difficulty          string   `json:"difficulty"`
	TopicTags           []lcTag  `json:"topicTags"`
	Content             string   `json:"content"`
	ExampleTestcaseList []string `json:"exampleTestcaseList"`
}

type graphqlErrors []struct {
	Message string `json:"message"`
}

type problemListResponse struct {
	Data struct {
		ProblemsetQuestionList struct {
			Total     int              `json:"total"`
			Questions []lcProblemWire  `json:"questions"`
		} `json:"problemsetQuestionList"`
	} `json:"data"`
	Errors graphqlErrors `json:"errors"`
}

type dailyResponse struct {
	Data struct {
		ActiveDailyCodingChallengeQuestion lcDailyWire `json:"activeDailyCodingChallengeQuestion"`
	} `json:"data"`
	Errors graphqlErrors `json:"errors"`
}

type questionResponse struct {
	Data struct {
		Question *lcQuestionWire `json:"question"`
	} `json:"data"`
	Errors graphqlErrors `json:"errors"`
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func tagsString(tags []lcTag) string {
	var names []string
	for i, t := range tags {
		if i >= 3 {
			break
		}
		names = append(names, t.Name)
	}
	return strings.Join(names, ", ")
}

func problemURL(slug string) string {
	return "https://leetcode.com/problems/" + slug + "/"
}

func wireToProblem(w lcProblemWire, rank int) Problem {
	return Problem{
		Rank:       rank,
		ID:         w.FrontendID,
		Title:      w.Title,
		Slug:       w.TitleSlug,
		Difficulty: w.Difficulty,
		Tags:       tagsString(w.TopicTags),
		URL:        problemURL(w.TitleSlug),
	}
}

func wireToDaily(w lcDailyWire, baseURL string) DailyChallenge {
	url := baseURL + w.Link
	if w.Question.TitleSlug != "" && w.Link == "" {
		url = problemURL(w.Question.TitleSlug)
	}
	return DailyChallenge{
		Date:       w.Date,
		ID:         w.Question.FrontendID,
		Title:      w.Question.Title,
		Slug:       w.Question.TitleSlug,
		Difficulty: w.Question.Difficulty,
		Tags:       tagsString(w.Question.TopicTags),
		URL:        url,
	}
}

func wireToQuestion(w lcQuestionWire) QuestionDetail {
	examples := strings.Join(w.ExampleTestcaseList, "\n---\n")
	return QuestionDetail{
		ID:         w.FrontendID,
		Title:      w.Title,
		Slug:       w.TitleSlug,
		Difficulty: w.Difficulty,
		Tags:       tagsString(w.TopicTags),
		Content:    stripHTML(w.Content),
		Examples:   examples,
		URL:        problemURL(w.TitleSlug),
	}
}

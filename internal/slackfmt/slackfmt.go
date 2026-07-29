package slackfmt

// StripMarkup (below) converts Slack-formatted message text ("mrkdwn") to
// plain text: it resolves user/channel/subteam mentions and broadcast
// tokens, unwraps links, and drops emphasis punctuation, applying no length
// limit (callers clip to whatever width they render at). It lives here so
// OS-notification bodies (internal/notify) and in-app previews (the Activity
// view) share one implementation instead of the view depending on the
// notification formatter.

import (
	"regexp"
	"strings"
)

var (
	userMentionRe    = regexp.MustCompile(`<@([A-Z0-9]+)>`)
	channelMentionRe = regexp.MustCompile(`<#[A-Z0-9]+\|([^>]+)>`)
	subteamMentionRe = regexp.MustCompile(`<!subteam\^[A-Z0-9]+\|([^>]+)>`)
	broadcastRe      = regexp.MustCompile(`<!(here|channel|everyone)>`)
	// Match both http(s) URLs and mailto: addresses; Slack auto-linkifies
	// typed emails into <mailto:X|X>. Bare-link substitution keeps the URL
	// as-is for http(s) but strips the mailto: prefix so the text reads as
	// just the address.
	linkWithLabelRe = regexp.MustCompile(`<((?:https?://|mailto:)[^|>]+)\|([^>]+)>`)
	linkBareRe      = regexp.MustCompile(`<((?:https?://|mailto:)[^>]+)>`)
)

// StripMarkup converts Slack mrkdwn to plain text. User mentions resolve
// against userNames; an ID missing from the map (or a nil map) falls back
// to the raw ID. No truncation is applied.
func StripMarkup(text string, userNames map[string]string) string {
	text = channelMentionRe.ReplaceAllString(text, "#$1")
	text = linkWithLabelRe.ReplaceAllString(text, "$2")
	text = linkBareRe.ReplaceAllStringFunc(text, func(match string) string {
		url := linkBareRe.FindStringSubmatch(match)[1]
		return strings.TrimPrefix(url, "mailto:")
	})
	text = subteamMentionRe.ReplaceAllString(text, "$1")
	text = broadcastRe.ReplaceAllString(text, "@$1")
	text = userMentionRe.ReplaceAllStringFunc(text, func(match string) string {
		userID := userMentionRe.FindStringSubmatch(match)[1]
		if name, ok := userNames[userID]; ok {
			return "@" + name
		}
		return "@" + userID
	})
	text = strings.ReplaceAll(text, "*", "")
	text = strings.ReplaceAll(text, "_", "")
	text = strings.ReplaceAll(text, "~", "")
	text = strings.ReplaceAll(text, "`", "")
	return text
}

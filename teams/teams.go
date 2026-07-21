package teams

import (
	"bytes"
	"encoding/json"
	"net/http"
	"regexp"
)

var boldPattern = regexp.MustCompile(`\*([^*\n]+)\*`)

func Send(hook string, message string) (resp bool) {
	resp = true
	data := map[string]interface{}{
		"type":    "AdaptiveCard",
		"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
		"version": "1.4",
		"body": []map[string]interface{}{
			{
				"type": "TextBlock",
				"text": boldPattern.ReplaceAllString(message, "**$1**"),
				"wrap": true,
			},
		},
	}
	mkjson, _ := json.Marshal(data)
	_, err := http.Post(hook, "application/json", bytes.NewBuffer(mkjson))
	if err != nil {
		resp = false
	}
	return
}

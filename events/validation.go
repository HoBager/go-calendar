package events

import "regexp"

func isValidTitle(title string) bool {
	pattern := `^[a-zA-Z0-9а-яА-ЯЁё ,\.]{3,50}$`
	matched, err := regexp.MatchString(pattern, title)
	if err != nil {
		return false
	}
	return matched
}

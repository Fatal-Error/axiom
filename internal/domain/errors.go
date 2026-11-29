package domain

import "fmt"

// Error is a structured validation finding: a stable machine-readable code
// plus a human message. Readers never modify state; callers decide how to
// present these.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e Error) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

// Errors is a list of structured validation findings.
type Errors []Error

func (e Errors) Error() string {
	if len(e) == 0 {
		return "no errors"
	}
	s := fmt.Sprintf("%d validation error(s):", len(e))
	for _, err := range e {
		s += "\n  [" + err.Code + "] " + err.Message
	}
	return s
}

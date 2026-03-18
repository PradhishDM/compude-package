package namecheap

import (
	"fmt"
	"strings"
)

type APIErrorResponse struct {
	Errors []APIError
}

func (e *APIErrorResponse) Error() string {
	if len(e.Errors) == 0 {
		return "namecheap API error: unknown error"
	}
	if len(e.Errors) == 1 {
		return fmt.Sprintf("namecheap API error %s: %s", e.Errors[0].Number, e.Errors[0].Message)
	}

	var msgs []string
	for _, err := range e.Errors {
		msgs = append(msgs, fmt.Sprintf("[%s] %s", err.Number, err.Message))
	}
	return fmt.Sprintf("namecheap API returned %d errors: %s", len(e.Errors), strings.Join(msgs, "; "))
}

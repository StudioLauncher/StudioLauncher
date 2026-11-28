package launch

import (
	"fmt"
	"strings"
)

// Notice is a message for the user about a launch. The user interface
// translates it: Key identifies the text in the translation files, Text is
// the English text with {{.Name}} placeholders and Args holds their values.
// Keeping the text out of this package keeps it free of GUI dependencies.
type Notice struct {
	Key  string
	Text string
	Args map[string]any
}

func notice(key, text string, args map[string]any) Notice {
	return Notice{Key: key, Text: text, Args: args}
}

// String renders the English text, for logs and tests.
func (n Notice) String() string {
	s := n.Text
	for k, v := range n.Args {
		s = strings.ReplaceAll(s, "{{."+k+"}}", fmt.Sprint(v))
	}
	return s
}

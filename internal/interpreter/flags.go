package interpreter

import (
	"fmt"
	"strings"
)

// CommandFlags are the parsed CLI flags for a read command.
type CommandFlags struct {
	AccountID string
	Since     string
	Limit     int
}

// ParseCommandFlags reads --account, --since and --limit.
type ParseCommandFlags struct{}

// Parse returns the flags from the remaining command arguments.
func (ParseCommandFlags) Parse(args []string) (CommandFlags, error) {
	var flags CommandFlags
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--account":
			if i+1 >= len(args) {
				return CommandFlags{}, fmt.Errorf("--account needs a value")
			}
			flags.AccountID = args[i+1]
			i++
		case "--since":
			if i+1 >= len(args) {
				return CommandFlags{}, fmt.Errorf("--since needs a value")
			}
			flags.Since = args[i+1]
			i++
		case "--limit":
			if i+1 >= len(args) {
				return CommandFlags{}, fmt.Errorf("--limit needs a value")
			}
			if _, scanErr := fmt.Sscanf(args[i+1], "%d", &flags.Limit); scanErr != nil || flags.Limit < 1 {
				return CommandFlags{}, fmt.Errorf("--limit must be a positive integer")
			}
			i++
		default:
			if strings.HasPrefix(args[i], "--account=") {
				flags.AccountID = strings.TrimPrefix(args[i], "--account=")
				continue
			}
			return CommandFlags{}, fmt.Errorf("unknown flag %q", args[i])
		}
	}
	return flags, nil
}

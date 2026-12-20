package cli

// Action represents the CLI action to perform.
type Action int

const (
	ActionRun          Action = iota // Default: run the TUI
	ActionAuth                       // azdo auth: re-set PAT
	ActionHelp                       // azdo --help: show help
	ActionVersion                    // azdo --version: show version
	ActionDemo                       // azdo demo: run with mock data
	ActionTicketExport               // azdo ticket export: print a work item as Markdown
	ActionTicketImport               // azdo ticket import: update a work item from Markdown
)

// String returns the string representation of an Action.
func (a Action) String() string {
	switch a {
	case ActionRun:
		return "run"
	case ActionAuth:
		return "auth"
	case ActionHelp:
		return "help"
	case ActionVersion:
		return "version"
	case ActionDemo:
		return "demo"
	case ActionTicketExport:
		return "ticket export"
	case ActionTicketImport:
		return "ticket import"
	default:
		return "unknown"
	}
}

// ParseArgs parses command-line arguments and returns the action to perform.
func ParseArgs(args []string) Action {
	if len(args) < 2 {
		return ActionRun
	}

	switch args[1] {
	case "auth":
		return ActionAuth
	case "--help", "-h", "help":
		return ActionHelp
	case "--version", "-v", "version":
		return ActionVersion
	case "demo":
		return ActionDemo
	case "ticket":
		if len(args) > 2 {
			switch args[2] {
			case "export":
				return ActionTicketExport
			case "import":
				return ActionTicketImport
			}
		}
		return ActionHelp
	default:
		return ActionRun
	}
}

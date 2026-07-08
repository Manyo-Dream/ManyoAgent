package ui

const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	dim    = "\033[2m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	cyan   = "\033[36m"
)

var (
	UserTag    = cyan + bold + "[user]" + reset + " "
	AgentTag   = green + bold + "[agent]" + reset + " "
	ToolPrefix = "  " + yellow + "·" + reset + " "

	ToolResultPrefix = "\n  " + dim + "->" + reset + " "
	ToolResultIndent = "\n     "

	ErrorTag = "  " + red + bold + "[error]" + reset + " "
)

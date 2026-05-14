package cmd

import "os"

func Run() {
	args := os.Args[1:]

	if len(args) == 0 {
		cmdUse(args)
		return
	}

	switch args[0] {
	case "use":
		cmdUse(args[1:])
	case "add":
		cmdAdd(args[1:])
	case "ls", "list":
		cmdLs()
	case "rm", "remove":
		name := ""
		if len(args) > 1 {
			name = args[1]
		}
		cmdRm(name)
	case "which":
		cmdWhich()
	case "prompt":
		cmdPrompt()
	case "help", "--help", "-h":
		cmdHelp()
	default:
		fail("unknown command: " + args[0])
		cmdHelp()
		os.Exit(1)
	}
}

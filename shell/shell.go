package shell

import (
	"bufio"
	"os"
	"os/user"
	"strings"
)

type Shell struct {
	running    bool
	debug      bool
	lastError  ErrorCode
	path       Path
	errorMap   map[ErrorCode]Error
	commandMap map[string]ShellFunc
	reader     *bufio.Reader
}

const (
	Version = "1.3.5"
)

func (shell Shell) Start() {
	this := &shell

	this.PrintBase("\nWelcome to LittleShell.go v%s\n", Version)

	var command []string
	var err ErrorCode

	for this.running {
		this.PrintBase("\n%s> ", this.path.ToString())

		// Get Command
		command, err = this.getCommand()
		if this.catchError(err) {
			this.lastError = err
			continue
		}

		// Exec Command
		err = this.execCommand(command)
		if this.catchError(err) {
			this.lastError = err
			continue
		}
	}

	this.PrintBase("\nBye from LittleShell.go v%s\n", Version)
}

func (this *Shell) catchError(err ErrorCode) bool {
	// All Ok
	if err == NO_ERROR {
		return false
	}

	// Catch Error
	this.PrintError(err)
	if this.errorMap[err].exit {
		this.running = false
	}

	return true
}

func (this *Shell) getCommand() ([]string, ErrorCode) {
	str, _ := this.reader.ReadString('\n')
	str = strings.TrimSpace(str)

	// Empty Command
	if len(str) == 0 {
		return []string(nil), NO_ERROR
	}

	var args []string = make([]string, 0, len(strings.Split(str, " ")))
	var start int = 0
	var waiting bool = false

	for pos, char := range str {
		if waiting {
			if char == '"' {
				waiting = false

				args = append(args, str[start:pos])

				start = pos + 1
			}
		} else {
			if char == '"' {
				waiting = true

				start = pos + 1
			} else if char == ' ' {
				if strings.TrimSpace(str[start:pos]) != "" {
					args = append(args, str[start:pos])
				}
				start = pos + 1
			}
		}
	}

	if waiting {
		return []string(nil), ARGS_ERROR
	}

	if start < len(str) {
		if strings.TrimSpace(str[start:len(str)]) != "" {
			args = append(args, str[start:len(str)])
		}
	}

	if this.debug {
		debug.Fprintf(os.Stderr, "!! DEBUG -> Parsed String: ")
		for i := 0; i < len(args); i++ {
			debug.Fprintf(os.Stderr, "|%s|", args[i])
		}
		debug.Fprintf(os.Stderr, "\n")
	}

	return args[:len(args):len(args)], NO_ERROR
}

func (this *Shell) execCommand(cmd []string) ErrorCode {
	// Empty Command
	if cmd == nil {
		return NO_ERROR
	}

	// Wrapper for Commands
	cmdInfo, ok := this.commandMap[cmd[0]]
	cmdFun := cmdInfo.fun
	if !ok {
		return UNRECOGNISED_COMMAND_ERROR
	}

	var args []string = []string(nil)
	var flags []string = []string(nil)

	// gestire "-flag [input_for_flag]"
	for _, v := range cmd[1:] {
		if v[0] == '-' {
			flags = append(flags, v)
		} else {
			args = append(args, v)
		}
	}

	this.PrintDebug("Running: %s %+v %+v", cmd[0], args, flags)

	return cmdFun(this, args, flags)
}

func (this *Shell) DoYNQuestion(req string, skip bool) bool {
	if skip {
		this.PrintDebug("Skipping Security Check")
		return true
	}

	for {
		this.PrintBase("%s (Y/N) : ", req)
		res, _ := this.reader.ReadString('\n')
		res = strings.ToUpper(strings.TrimSpace(res))

		if res == "Y" || res == "N" {
			return res == "Y"
		}
	}
}

func (this *Shell) PrintBase(str string, args ...any) {
	base.Fprintf(os.Stdout, str, args...)
}

func (this *Shell) PrintDebug(str string, args ...any) {
	if !this.debug {
		return
	}
	debug.Fprintf(os.Stderr, "!! DEBUG -> "+str+"\n", args...)
}

func (this *Shell) PrintError(err ErrorCode) {
	error.Fprintf(os.Stderr, "ERROR[%d]: %s", err, this.errorMap[err].msg)
}

/* - Constructor - */
func NewShell(admin bool) Shell {
	var basePath string = "./"

	if admin {
		u, _ := user.Current()
		basePath = u.HomeDir
	}

	return Shell{
		true,              // running
		false,             // debug
		NO_ERROR,          // last_error
		NewPath(basePath), // path

		GLOBAL_ERROR_MAP,
		GLOBAL_COMMAND_MAP,

		bufio.NewReader(os.Stdin),
	}
}

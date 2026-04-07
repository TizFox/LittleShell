package shell

import (
	"math"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"github.com/jaypipes/ghw"            // https://github.com/jaypipes/ghw
	"github.com/shirou/gopsutil/v4/host" // https://godocs.io/github.com/shirou/gopsutil/v4
)

const (
	KB int64 = 1024
	MB int64 = KB * 1024
	GB int64 = MB * 1024
	TB int64 = GB * 1024
	PB int64 = TB * 1024
	EB int64 = PB * 1024
)

type ShellFunc struct {
	fun func(*Shell, []string, []string) ErrorCode
	arg string
}

const (
	MORE_FLAG         = "-all"
	ACCEPT_ALL_FLAG   = "-y"
	NOT_EVALUATE_FLAG = "-ne"
)

const (
	STD_FILE_PERMS = 0o666
	STD_DIR_PERMS  = 0o777
)

// ------------------------------ UNDO COMMAND ???

var GLOBAL_COMMAND_MAP map[string]ShellFunc = map[string]ShellFunc{
	"toggleDebug": ShellFunc{(*Shell).toggleDebug, ""},

	"quit": ShellFunc{(*Shell).quit, ""}, "q": ShellFunc{(*Shell).quit, ""},
	"clear": ShellFunc{(*Shell).clear, ""}, "cls": ShellFunc{(*Shell).clear, ""},
	"help": ShellFunc{(*Shell).help, base.Sprintf("{%s}", MORE_FLAG)}, // {-f [func_name]}
	"info": ShellFunc{(*Shell).info, base.Sprintf("{%s}", MORE_FLAG)}, //TODO ALL

	"cd":     ShellFunc{(*Shell).cd, "[dir_name / dir_path]"},
	"ls":     ShellFunc{(*Shell).ls, base.Sprintf("{%s}", MORE_FLAG)},
	"ll":     ShellFunc{(*Shell).ll, ""},
	"mkdir":  ShellFunc{(*Shell).mkdir, "[dir_name / dir_path]"},
	"mkfile": ShellFunc{(*Shell).mkfile, "[file_name] {perms}"},
	"chmod":  ShellFunc{(*Shell).chmod, base.Sprintf("[file_name] [perms] {%s}", ACCEPT_ALL_FLAG)},
	"del":    ShellFunc{(*Shell).del, base.Sprintf("[name / path] {%s}", ACCEPT_ALL_FLAG)},

	"read":  ShellFunc{(*Shell).read, "[read_file] {write_file}"},
	"write": ShellFunc{(*Shell).write, "[write_file] [data]"},

	"print": ShellFunc{(*Shell).print, base.Sprintf("[data] {%s}", NOT_EVALUATE_FLAG)}, //TODO EVALUATION
}

/* --- Commands --- */
func (this *Shell) toggleDebug(args []string, flags []string) ErrorCode {
	// toggleDebug [] []
	if len(args) != 0 {
		return ARGS_ERROR
	}
	if len(flags) != 0 {
		return FLAGS_ERROR
	}

	this.debug = !this.debug

	return NO_ERROR
}

func (this *Shell) quit(args []string, flags []string) ErrorCode {
	// quit [] []
	if len(args) != 0 {
		return ARGS_ERROR
	}
	if len(flags) != 0 {
		return FLAGS_ERROR
	}

	// return this, QUIT_ERROR (?)
	this.running = false

	return NO_ERROR
}
func (this *Shell) clear(args []string, flags []string) ErrorCode {
	// clear [] []
	if len(args) != 0 {
		return ARGS_ERROR
	}
	if len(flags) != 0 {
		return FLAGS_ERROR
	}

	var thisOS string = runtime.GOOS

	switch thisOS {
	case "linux":
		cmd := exec.Command("clear")
		cmd.Stdout = os.Stdout
		cmd.Run()
		return NO_ERROR
	case "windows":
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		cmd.Run()
		return NO_ERROR
	default:
		return CLEAR_ERROR
	}
}
func (this *Shell) help(args []string, flags []string) ErrorCode {
	// help [] [{MORE_FLAG}]	// {-f [func_name]}
	if len(args) != 0 {
		return ARGS_ERROR
	}
	if len(flags) > 1 {
		return FLAGS_ERROR
	}

	var more bool = false
	if len(flags) == 1 {
		if flags[0] == MORE_FLAG {
			more = true
		} else {
			return FLAGS_ERROR
		}
	}

	printErrorMap := func(m map[ErrorCode]Error) {
		this.PrintBase(" {\n")
		for i := 0; i < len(m); i++ {
			var code ErrorCode = ErrorCode(i)
			this.PrintBase("%5d => %s\n", code, m[code].msg) // %3+{maxLength}
		}
		this.PrintBase("}\n")
	}
	printCommandMap := func(m map[string]ShellFunc) {
		this.PrintBase(" [\n")
		for k, v := range m {
			this.PrintBase("%14s %s\n", k, v.arg) // %3+{maxLength}
		}
		this.PrintBase("]\n")
	}

	this.PrintBase("--- SHELL INFO ---\n")
	this.PrintBase("PID       : %d\n", os.Getpid())
	this.PrintBase("isRunning : %t\n", this.running)
	this.PrintBase("debugMode : %t\n", this.debug)
	this.PrintBase("lastError : %d, %s\n", this.lastError, this.errorMap[this.lastError].msg)
	this.PrintBase("path      : '%s'\n", this.path.ToString())

	// help MORE_FLAG
	if more {
		this.PrintBase("errorMap  :")
		printErrorMap(this.errorMap)
		this.PrintBase("commandMap:")
		printCommandMap(this.commandMap)
	}

	return NO_ERROR
}
func (this *Shell) info(args []string, flags []string) ErrorCode {
	// info [] [{MORE_FLAG}]
	if len(args) != 0 {
		return ARGS_ERROR
	}
	if len(flags) > 1 {
		return FLAGS_ERROR
	}

	var more bool = false
	if len(flags) == 1 {
		if flags[0] == MORE_FLAG {
			more = true
		} else {
			return FLAGS_ERROR
		}
	}

	amountString := func(size int64) (int64, string) {
		switch {
		case size < MB:
			return KB, "KB"
		case size < GB:
			return MB, "MB"
		case size < TB:
			return GB, "GB"
		case size < PB:
			return TB, "TB"
		case size < EB:
			return PB, "PB"
		default:
			return EB, "EB"
		}
	}
	bytesToString := func(bytes int64) string {
		unit, unitStr := amountString(bytes)
		size := uint64(math.Ceil(float64(bytes) / float64(unit)))
		return base.Sprintf("%d%s", size, unitStr)
	}

	// System
	this.PrintBase("\n")
	this.PrintBase("-> SYSTEM INFO\n")
	hostInfo, osErr := host.Info()
	if osErr != nil {
		return INFO_ERROR
	}

	this.PrintBase("SYSTEM Name        : %s\n", hostInfo.Hostname)
	this.PrintBase("SYSTEM OS          : %s\n", hostInfo.OS)
	this.PrintBase("SYSTEM OS Platform : %s %s\n", hostInfo.Platform, hostInfo.PlatformVersion)
	if more {
		this.PrintBase("SYSTEM OS Build    : %s\n", hostInfo.KernelVersion)
		this.PrintBase("SYSTEM Architecture: %s\n", hostInfo.KernelArch)
	}

	// MotherBoard
	this.PrintBase("\n\n-> MOTHERBOARD INFO\n")
	baseboard, osErr := ghw.Baseboard()
	if osErr != nil {
		return INFO_ERROR
	}

	this.PrintBase("MOTHERBOARD Model : %s\n", baseboard.Product)
	if more {
		this.PrintBase("MOTHERBOARD Vendor: %s\n", baseboard.Vendor)
	}

	// CPUs
	this.PrintBase("\n")
	cpus, osErr := ghw.CPU()
	if osErr != nil {
		return INFO_ERROR
	}

	for i, cpuInfo := range cpus.Processors {
		this.PrintBase("\n-> CPU %d INFO\n", i) // cpuInfo.ID
		this.PrintBase("CPU Model    : %s\n", cpuInfo.Model)
		if more {
			this.PrintBase("CPU Vendor   : %s\n", cpuInfo.Vendor)
			this.PrintBase("CPU # Cores  : %d\n", cpuInfo.TotalCores)
			this.PrintBase("CPU # Threads: %d\n", cpuInfo.TotalHardwareThreads)
		}
	}

	// GPUs
	this.PrintBase("\n")
	gpus, osErr := ghw.GPU()
	if osErr != nil {
		return INFO_ERROR
	}

	for i, gpu := range gpus.GraphicsCards {
		this.PrintBase("\n-> GPU %d INFO\n", i)
		gpuInfo := gpu.DeviceInfo
		this.PrintBase("GPU Model   : %s\n", gpuInfo.Product.Name)
		if more {
			this.PrintBase("GPU Vendor  : %s\n", gpuInfo.Vendor.Name)
			this.PrintBase("GPU Driver  : %s\n", gpuInfo.Driver)
			this.PrintBase("GPU PCI Slot: %s\n", gpu.Address)
		}
	}

	// RAM
	this.PrintBase("\n\n-> MEMORY INFO\n")
	ram, osErr := ghw.Memory()
	if osErr != nil {
		return INFO_ERROR
	}

	this.PrintBase("RAM Total      : %s\n", bytesToString(ram.TotalPhysicalBytes))
	if more {
		for i, module := range ram.Modules {
			this.PrintBase("->-> MODULE %d INFO\n", i)
			this.PrintBase("MODULE Vendor  : %s\n", module.Vendor)
			this.PrintBase("MODULE Size    : %s\n", bytesToString(module.SizeBytes))
			this.PrintBase("MODULE Location: %s %s\n", module.Label, module.Location)
		}
	}

	// Disks
	this.PrintBase("\n")
	block, osErr := ghw.Block()
	if osErr != nil {
		return INFO_ERROR
	}

	for i, disk := range block.Disks {
		this.PrintBase("\n-> DISK %d INFO\n", i)
		this.PrintBase("DISK Model     : %s\n", disk.Model)
		this.PrintBase("DISK Size      : %s\n", bytesToString(int64(disk.SizeBytes)))
		if more {
			this.PrintBase("DISK Technology: %s %s\n", disk.DriveType, disk.StorageController)
			this.PrintBase("DISK Serial    : %s\n", disk.SerialNumber)
			this.PrintBase("DISK Index     : %s\n", disk.Name)
			for j, part := range disk.Partitions {
				this.PrintBase("->-> DISK %d PARTITION %d INFO\n", i, j)
				this.PrintBase("PARTITION Path : '%s'\n", part.MountPoint)
				this.PrintBase("PARTITION Size : %s\n", bytesToString(int64(part.SizeBytes)))
			}
		}
	}

	return NO_ERROR
}

func (this *Shell) cd(args []string, flags []string) ErrorCode {
	// cd [folder_name / folder_path] []
	if len(args) != 1 {
		return ARGS_ERROR
	}
	if len(flags) != 0 {
		return FLAGS_ERROR
	}

	newPath, err := this.path.ExtendPath(args[0], false, false)
	if err != NO_ERROR {
		return err
	}

	this.path = newPath
	return NO_ERROR
}
func (this *Shell) ls(args []string, flags []string) ErrorCode {
	// ls [] [{MORE_FLAG}]
	if len(args) != 0 {
		return ARGS_ERROR
	}
	if len(flags) > 1 {
		return FLAGS_ERROR
	}

	dirEntryList, err := os.ReadDir(this.path.ToString())
	if err != nil {
		return INVALID_PATH_ERROR
	}

	// ls MORE_FLAG
	if len(flags) == 1 {
		if flags[0] == MORE_FLAG {
			var maxLength int = 0
			var maxSize int = 0
			for _, dirEntry := range dirEntryList {
				fileInfo, err := dirEntry.Info()
				if err != nil {
					return INVALID_PATH_ERROR
				}

				sizeLen := len(strconv.Itoa(int(fileInfo.Size())))
				nameLen := len(fileInfo.Name())

				if sizeLen > maxSize {
					maxSize = sizeLen
				}
				if nameLen > maxLength {
					maxLength = nameLen
				}
			}
			if maxSize < 4 {
				maxSize = 4
			}
			if maxLength < 4 {
				maxLength = 4
			}

			getLine := func(count int) string {
				return strings.Repeat("─", count)
			}

			printInfo := func(div string, p any, s any, t string, n string) {
				this.PrintBase("%10v%s%*v%s%4s%s%*s\n", p, div, maxSize, s, div, t, div, maxLength, n)
			}

			printInfo(" │ ", "Perms", "Size", "Type", "Name")
			printInfo("─┼─", getLine(10), getLine(maxSize), getLine(4), getLine(maxLength))
			for _, dirEntry := range dirEntryList {
				fileInfo, err := dirEntry.Info()
				if err != nil {
					return INVALID_PATH_ERROR
				}

				if fileInfo.IsDir() {
					printInfo(" │ ", fileInfo.Mode(), "", "DIR", fileInfo.Name())
				} else {
					printInfo(" │ ", fileInfo.Mode(), fileInfo.Size(), "FILE", fileInfo.Name())
				}
			}

			return NO_ERROR
		}
		return FLAGS_ERROR
	}

	// ls
	for _, dirEntry := range dirEntryList {
		fileInfo, err := dirEntry.Info()
		if err != nil {
			return INVALID_PATH_ERROR
		}
		this.PrintBase("%s ", fileInfo.Name())
	}
	base.Fprint(os.Stdout, "\n")

	return NO_ERROR
}
func (this *Shell) ll(args []string, flags []string) ErrorCode {
	// ll [] []
	if len(args) != 0 {
		return ARGS_ERROR
	}
	if len(flags) != 0 {
		return FLAGS_ERROR
	}

	return this.ls([]string(nil), []string{MORE_FLAG})
}
func (this *Shell) mkdir(args []string, flags []string) ErrorCode {
	// mkdir [dir_name / dir_path] []
	if len(args) != 1 {
		return ARGS_ERROR
	}
	if len(flags) != 0 {
		return FLAGS_ERROR
	}

	tempPath, err := this.path.ExtendPath(args[0], false, true)
	this.PrintDebug("Checking path: '%s'", tempPath.ToString())
	if err != NO_ERROR {
		return err
	}

	this.PrintDebug("Start creating '%s'", args[0])

	osErr := os.MkdirAll(tempPath.ToString(), STD_DIR_PERMS)
	if osErr != nil {
		return INVALID_PATH_ERROR
	}

	this.PrintDebug("End creating '%s'", args[0])

	return NO_ERROR
}
func (this *Shell) mkfile(args []string, flags []string) ErrorCode {
	// mkfile [file_name, {perms}] []
	if len(args) < 1 || len(args) > 2 {
		return ARGS_ERROR
	}
	if len(flags) != 0 {
		return FLAGS_ERROR
	}

	_, osErr := os.Stat(this.path.GetFile(args[0]))
	if osErr == nil {
		this.PrintDebug("'%s' Already Exists", args[0])
		return NO_ERROR
	}

	this.PrintDebug("Start creating: '%s'", args[0])

	// mkfile [dir_name / dir_path] []
	file, osErr := os.OpenFile(this.path.GetFile(args[0]), os.O_CREATE, STD_FILE_PERMS)
	if osErr != nil {
		return FILE_CREATE_ERROR
	}

	// mkfile [dir_name / dir_path, perms] []
	if len(args) == 2 {
		err := this.chmod(args, []string{"-y"}) // chmod [file, perms] [ACCEPT_ALL_FLAG]
		if err != NO_ERROR {
			return err
		}
	}

	osErr = file.Close()
	if osErr != nil {
		return FILE_CLOSE_ERROR
	}

	this.PrintDebug("End creating: '%s'", args[0])

	return NO_ERROR
}
func (this *Shell) chmod(args []string, flags []string) ErrorCode {
	// mkfile [file_name, perms] [{ACCEPT_ALL_FLAG}]
	if len(args) != 2 {
		return ARGS_ERROR
	}
	if len(flags) > 1 {
		return FLAGS_ERROR
	}

	temp, osErr := strconv.Atoi(args[1])
	this.PrintDebug("Checking perms: '%s' => %d", args[1], temp)
	if osErr != nil {
		return ARGS_ERROR
	}

	var perms os.FileMode = os.FileMode(temp)

	// Security Check
	var skip bool = false
	if len(flags) == 1 {
		if flags[0] == ACCEPT_ALL_FLAG {
			skip = true
		} else {
			return FLAGS_ERROR
		}
	}
	if !this.DoYNQuestion("Are you sure?", skip) {
		return NO_ERROR
	}

	osErr = os.Chmod(this.path.GetFile(args[0]), perms)
	if osErr != nil {
		return FILE_MODIFY_ERROR
	}

	return NO_ERROR
}
func (this *Shell) del(args []string, flags []string) ErrorCode {
	// del [file_name / folder_name] [{ACCEPT_ALL_FLAG}]
	if len(args) != 1 {
		return ARGS_ERROR
	}
	if len(flags) > 1 {
		return FLAGS_ERROR
	}

	delPath, err := this.path.ExtendPath(args[0], true, false)
	if err != NO_ERROR {
		return err
	}

	// Security Check
	var skip bool = false
	if len(flags) == 1 {
		if flags[0] == ACCEPT_ALL_FLAG {
			skip = true
		} else {
			return FLAGS_ERROR
		}
	}
	if !this.DoYNQuestion("Are you sure?", skip) {
		return NO_ERROR
	}

	this.PrintDebug("Deleting '%s'", args[0])

	osErr := os.RemoveAll(delPath.ToString())
	if osErr != nil {
		return INVALID_PATH_ERROR
	}

	return NO_ERROR
}

// TODO EVALUATION
func (this *Shell) read(args []string, flags []string) ErrorCode {
	// read [read_file, {write_file}] []
	if len(args) < 1 || len(args) > 2 {
		return ARGS_ERROR
	}
	if len(flags) != 0 {
		return FLAGS_ERROR
	}

	this.PrintDebug("Start reading from '%s'", args[0])

	data, err := os.ReadFile(this.path.GetFile(args[0]))
	if err != nil {
		return FILE_READ_ERROR
	}

	this.PrintDebug("End reading from '%s'", args[0])

	// read [read_file, write_file]
	if len(args) == 2 {
		args[0] = args[1]
		args[1] = string(data)

		return this.write(args, []string(nil)) // write [write_file, data] []
	}

	// read [read_file]
	base.Fprintf(os.Stderr, "--- START (%s) ---\n", args[0])
	this.PrintBase("%s", string(data))
	base.Fprintf(os.Stderr, "\n---- END (%s) ----\n", args[0])

	return NO_ERROR
}
func (this *Shell) write(args []string, flags []string) ErrorCode {
	// write [file, data] []
	if len(args) != 2 {
		return ARGS_ERROR
	}
	if len(flags) != 0 {
		return FLAGS_ERROR
	}

	err := this.mkfile([]string{args[0]}, []string(nil))
	if err != NO_ERROR {
		return err
	}

	file, osErr := os.OpenFile(this.path.GetFile(args[0]), os.O_WRONLY, 0o666)
	if osErr != nil {
		return FILE_OPEN_ERROR
	}

	this.PrintDebug("Start writing in '%s'", args[0])

	_, osErr = file.WriteString(args[1])
	if osErr != nil {
		return FILE_WRITE_ERROR
	}

	this.PrintDebug("End writing in '%s'", args[0])

	osErr = file.Close()
	if osErr != nil {
		return FILE_CLOSE_ERROR
	}

	return NO_ERROR
}

func (this *Shell) print(args []string, flags []string) ErrorCode {
	// print [data] [{NOT_EVALUATE_FLAG}]
	if len(args) != 1 {
		return ARGS_ERROR
	}
	if len(flags) > 1 {
		return FLAGS_ERROR
	}

	// print [data] NOT_EVALUATE_FLAG
	if len(flags) == 1 {
		if flags[0] == NOT_EVALUATE_FLAG {
			this.PrintBase("%s\n", args[0])
			return NO_ERROR
		}
		return FLAGS_ERROR
	}

	// print [data]
	// Evaluate args[0]
	evaluation(args[0])

	return NO_ERROR
}

// TODO ALL
func (this *Shell) eval(args []string, flags []string) ErrorCode {
	// = [exp] []
	if len(args) != 1 {
		return ARGS_ERROR
	}
	if len(flags) != 0 {
		return FLAGS_ERROR
	}

	return NO_ERROR
}

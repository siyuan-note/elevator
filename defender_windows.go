package main

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/88250/gulu"
	"golang.org/x/sys/windows"
)

func checkDefenderExclusions(paths ...string) error {
	// 使用系统已知目录，不从提权进程继承的环境变量中选取待执行程序
	programData, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0)
	if err != nil {
		return err
	}
	programFiles, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return err
	}
	command, err := findDefenderCommand(programData, programFiles)
	if err != nil {
		return err
	}
	return checkExclusions(command, paths, func(command string, args ...string) error {
		cmd := exec.Command(command, args...)
		gulu.CmdAttr(cmd)
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
		}
		return nil
	})
}

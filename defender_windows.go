package main

import (
	"fmt"
	"os/exec"
	"strings"
	"unicode/utf8"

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
			return fmt.Errorf("command [%s] %q: %w: %s", command, args, err, strings.TrimSpace(decodeDefenderOutput(output)))
		}
		return nil
	})
}

func decodeDefenderOutput(output []byte) string {
	if utf8.Valid(output) {
		return string(output)
	}
	// 原生命令可能按系统代码页输出本地化错误，转换后再回传 UTF-8 诊断。
	size, err := windows.MultiByteToWideChar(windows.GetACP(), 0, &output[0], int32(len(output)), nil, 0)
	if err == nil && size > 0 {
		decoded := make([]uint16, size)
		if _, err := windows.MultiByteToWideChar(windows.GetACP(), 0, &output[0], int32(len(output)), &decoded[0], size); err == nil {
			return windows.UTF16ToString(decoded)
		}
	}
	return strings.ToValidUTF8(string(output), "\uFFFD")
}

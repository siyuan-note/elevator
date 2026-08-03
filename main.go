// SiYuan - Refactor your thinking
// Copyright (c) 2020-present, b3log.org
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/88250/gulu"
)

const (
	// opAddDefenderExclusion 将指定路径添加到 Windows Defender 排除项
	opAddDefenderExclusion = "add-defender-exclusion"
)

func main() {
	if 3 != len(os.Args) {
		usage()
		return
	}

	switch os.Args[1] {
	case opAddDefenderExclusion:
		if err := addDefenderExclusion(os.Args[2], os.Args[3]); err != nil {
			fmt.Printf("elevator failed: %s", err)
			return
		}
	default:
		usage()
	}
}

func usage() {
	fmt.Println("usage: elevator <operation> [arguments]")
	fmt.Println("operations:")
	fmt.Printf("  %s <path1> <path2>: add Windows Defender exclusion paths\n", opAddDefenderExclusion)
}

func addDefenderExclusion(path1, path2 string) error {
	// 路径可由用户自由指定，这里校验拒绝包含 cmd.exe 或 PowerShell 元字符的路径，防止路径字符串被解释为命令
	if err := validatePath(path1); err != nil {
		return err
	}
	if err := validatePath(path2); err != nil {
		return err
	}

	// 直接以 argv 方式执行 powershell，不经过 cmd /c，避免命令行被重新解析
	script := "Add-MpPreference -ExclusionPath \"" + path1 + "\" , \"" + path2 + "\""
	cmd := exec.Command("powershell", "-Command", script)
	gulu.CmdAttr(cmd)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func validatePath(path string) error {
	for _, c := range path {
		if strings.ContainsRune("&|<>^%!\"'$`", c) {
			return fmt.Errorf("path contains invalid character [%s]", string(c))
		}
	}
	return nil
}

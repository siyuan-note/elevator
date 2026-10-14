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
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/88250/gulu"
)

const (
	// opAddDefenderExclusion 将指定路径添加到 Windows Defender 排除项
	opAddDefenderExclusion = "add-defender-exclusion"
)

func main() {
	if err := reportOperation(os.Args, func(args []string) error { return run(args, addDefenderExclusion) }); err != nil {
		fmt.Fprintf(os.Stderr, "elevator failed: %s\n", err)
		os.Exit(1)
	}
}

func run(args []string, add func(string, string) error) error {
	if len(args) != 4 || args[1] != opAddDefenderExclusion {
		return fmt.Errorf("usage: elevator %s <path1> <path2>", opAddDefenderExclusion)
	}
	return add(args[2], args[3])
}

func addDefenderExclusion(path1, path2 string) error {
	err := applyDefenderExclusions(path1, path2, runPowerShell, checkDefenderExclusions)
	if err == nil {
		return nil
	}
	// 失败时只读取平台版本和运行状态，不更改安全策略，也不读取完整排除列表。
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	script := "Get-MpComputerStatus -ErrorAction Stop | Select-Object AMProductVersion,AMServiceEnabled,AntivirusEnabled,RealTimeProtectionEnabled,IsTamperProtected | ConvertTo-Json -Compress"
	command := exec.CommandContext(ctx, "powershell", powerShellArguments(script)...)
	gulu.CmdAttr(command)
	output, statusErr := command.CombinedOutput()
	if statusErr != nil {
		return fmt.Errorf("%w\nDefender status unavailable: %v: %s", err, statusErr, strings.TrimSpace(string(output)))
	}
	return fmt.Errorf("%w\nDefender status: %s", err, strings.TrimSpace(string(output)))
}

func applyDefenderExclusions(path1, path2 string, add func(string) error, check func(...string) error) error {
	// 路径可由用户自由指定，这里校验拒绝包含 cmd.exe 或 PowerShell 元字符的路径，防止路径字符串被解释为命令
	if err := validatePath(path1); err != nil {
		return err
	}
	if err := validatePath(path2); err != nil {
		return err
	}

	// 直接以 argv 方式执行 powershell，不经过 cmd /c，避免命令行被重新解析
	script := "Add-MpPreference -ExclusionPath \"" + path1 + "\" , \"" + path2 + "\" -ErrorAction Stop"
	if err := add(script); err != nil {
		return fmt.Errorf("Defender exclusion add stage: %w", err)
	}
	// 两个路径均被 Defender 确认排除后才返回成功，策略隐藏列表时也按实际扫描效果核验
	if err := check(path1, path2); err != nil {
		return fmt.Errorf("Defender exclusion verification stage (Add-MpPreference completed): %w", err)
	}
	return nil
}

func runPowerShell(script string) error {
	cmd := exec.Command("powershell", powerShellArguments(script)...)
	gulu.CmdAttr(cmd)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("add Defender exclusions: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func powerShellArguments(script string) []string {
	// 统一使用 UTF-8 回传 PowerShell 输出，保留本地化错误信息。
	return []string{"-NoProfile", "-NonInteractive", "-Command", "[Console]::OutputEncoding = [Text.UTF8Encoding]::new(); " + script}
}

func validatePath(path string) error {
	if path == "" {
		return fmt.Errorf("exclusion path is empty")
	}
	for _, c := range path {
		if strings.ContainsRune("&|<>^%!\"'$`\x00\r\n", c) {
			return fmt.Errorf("path contains invalid character [%s]", string(c))
		}
	}
	return nil
}

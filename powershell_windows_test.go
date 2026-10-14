package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDefenderPowerShellErrors(t *testing.T) {
	paths := []string{`C:\Program Files\SiYuan`, `D:\思源笔记\数据\`}
	for _, fail := range []bool{false, true} {
		receipt := filepath.Join(t.TempDir(), "paths.json")
		checked := false
		err := applyDefenderExclusions(paths[0], paths[1], func(script string) error {
			// 模拟 Defender cmdlet，非终止错误必须被 ErrorAction Stop 转为失败
			mock := "function Add-MpPreference { [CmdletBinding()] param([string[]]$ExclusionPath); "
			if fail {
				mock += "Write-Error 'Defender 策略拒绝添加排除项'"
			} else {
				mock += "[IO.File]::WriteAllText('" + strings.ReplaceAll(receipt, "'", "''") + "', (ConvertTo-Json -Compress -InputObject $ExclusionPath))"
			}
			return runPowerShell(mock + " }; " + script)
		}, func(...string) error { checked = true; return nil })
		if fail {
			if err == nil || checked {
				t.Fatalf("PowerShell error was accepted: %v, checked=%v", err, checked)
			}
			if !strings.Contains(err.Error(), "Defender 策略拒绝添加排除项") {
				t.Fatalf("localized PowerShell error was lost: %v", err)
			}
			continue
		}
		if err != nil || !checked {
			t.Fatalf("valid command failed: %v", err)
		}
		data, err := os.ReadFile(receipt)
		if err != nil {
			t.Fatal(err)
		}
		var actual []string
		if err := json.Unmarshal(data, &actual); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(actual, paths) {
			t.Fatalf("PowerShell changed exclusion paths: %q", actual)
		}
	}
}

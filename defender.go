package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func checkExclusions(command string, paths []string, check func(string, ...string) error) error {
	for _, path := range paths {
		if err := check(command, "-CheckExclusion", "-Path", path); err != nil {
			return fmt.Errorf("verify Defender exclusion [%s]: %w", path, err)
		}
	}
	return nil
}

// findDefenderCommand 优先使用最新平台版本的检查工具，旧版系统使用程序目录中的工具
func findDefenderCommand(programData, programFiles string) (string, error) {
	platform := filepath.Join(programData, "Microsoft", "Windows Defender", "Platform")
	versions, err := os.ReadDir(platform)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	sort.Slice(versions, func(i, j int) bool { return versions[i].Name() > versions[j].Name() })
	for _, version := range versions {
		if !version.IsDir() {
			continue
		}
		command := filepath.Join(platform, version.Name(), "MpCmdRun.exe")
		if info, err := os.Stat(command); err == nil && !info.IsDir() {
			return command, nil
		}
	}
	command := filepath.Join(programFiles, "Windows Defender", "MpCmdRun.exe")
	if info, err := os.Stat(command); err == nil && !info.IsDir() {
		return command, nil
	}
	return "", fmt.Errorf("Defender exclusion verification tool not found")
}

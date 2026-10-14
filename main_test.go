package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRunDefenderExclusionArguments(t *testing.T) {
	paths := []string{`C:\Program Files\SiYuan`, `D:\notes\`}
	called := false
	err := run(append([]string{"elevator.exe", opAddDefenderExclusion}, paths...), func(path1, path2 string) error {
		called = true
		if !reflect.DeepEqual([]string{path1, path2}, paths) {
			t.Fatalf("paths changed: %q, %q", path1, path2)
		}
		return nil
	})
	if err != nil || !called {
		t.Fatalf("valid four-argument invocation was rejected: %v", err)
	}
	for _, args := range [][]string{nil, {"elevator.exe"}, {"elevator.exe", opAddDefenderExclusion, paths[0]},
		{"elevator.exe", opAddDefenderExclusion, paths[0], paths[1], "extra"}, {"elevator.exe", "other", paths[0], paths[1]}} {
		if err := run(args, func(string, string) error { t.Fatal("invalid invocation executed a command"); return nil }); err == nil {
			t.Fatalf("invalid invocation accepted: %q", args)
		}
	}
	failure := errors.New("Defender blocked the change")
	if err := run(append([]string{"elevator.exe", opAddDefenderExclusion}, paths...), func(string, string) error { return failure }); !errors.Is(err, failure) {
		t.Fatalf("operation error was lost: %v", err)
	}
}

func TestApplyDefenderExclusions(t *testing.T) {
	paths := []string{`C:\Program Files\SiYuan`, `D:\notes\`}
	failure := errors.New("blocked")
	for _, stage := range []string{"success", "add", "check"} {
		t.Run(stage, func(t *testing.T) {
			var calls []string
			err := applyDefenderExclusions(paths[0], paths[1], func(script string) error {
				calls = append(calls, "add")
				for _, fragment := range []string{paths[0], paths[1], "Add-MpPreference", "-ErrorAction Stop"} {
					if !strings.Contains(script, fragment) {
						t.Fatalf("missing command fragment %q: %s", fragment, script)
					}
				}
				if stage == "add" {
					return failure
				}
				return nil
			}, func(checked ...string) error {
				calls = append(calls, "check")
				if !reflect.DeepEqual(checked, paths) {
					t.Fatalf("checked paths changed: %q", checked)
				}
				if stage == "check" {
					return failure
				}
				return nil
			})
			if stage == "success" && err != nil || stage != "success" && !errors.Is(err, failure) {
				t.Fatalf("unexpected result: %v", err)
			}
			if stage == "add" && !strings.Contains(err.Error(), "add stage") || stage == "check" && !strings.Contains(err.Error(), "verification stage (Add-MpPreference completed)") {
				t.Fatalf("failure stage was lost: %v", err)
			}
			expected := []string{"add", "check"}
			if stage == "add" {
				expected = []string{"add"}
			}
			if !reflect.DeepEqual(calls, expected) {
				t.Fatalf("unexpected execution order: %q", calls)
			}
		})
	}
	for _, char := range "&|<>^%!\"'$`\x00\r\n" {
		for _, index := range []int{0, 1} {
			invalid := append([]string(nil), paths...)
			invalid[index] += string(char)
			err := applyDefenderExclusions(invalid[0], invalid[1], func(string) error { t.Fatal("unsafe path executed"); return nil },
				func(...string) error { t.Fatal("unsafe path checked"); return nil })
			if err == nil {
				t.Fatalf("unsafe path accepted: %q", invalid[index])
			}
		}
	}
	if err := applyDefenderExclusions("", paths[1], func(string) error { t.Fatal("empty path executed"); return nil },
		func(...string) error { t.Fatal("empty path checked"); return nil }); err == nil {
		t.Fatal("empty path accepted")
	}
}

func TestCheckDefenderExclusions(t *testing.T) {
	paths := []string{`C:\Program Files\SiYuan`, `D:\notes\`}
	failure := errors.New("path is not excluded")
	for _, failAt := range []int{-1, 0, 1} {
		called := 0
		err := checkExclusions("MpCmdRun.exe", paths, func(command string, args ...string) error {
			if command != "MpCmdRun.exe" || !reflect.DeepEqual(args, []string{"-CheckExclusion", "-Path", paths[called]}) {
				t.Fatalf("unexpected check: %s %q", command, args)
			}
			index := called
			called++
			if index == failAt {
				return failure
			}
			return nil
		})
		if failAt < 0 && err != nil || failAt >= 0 && !errors.Is(err, failure) {
			t.Fatalf("verification error lost: %v", err)
		}
		expected := len(paths)
		if failAt >= 0 {
			expected = failAt + 1
		}
		if called != expected {
			t.Fatalf("checked %d paths, expected %d", called, expected)
		}
	}
}

func TestFindDefenderCommand(t *testing.T) {
	root := t.TempDir()
	programData, programFiles := filepath.Join(root, "data"), filepath.Join(root, "programs")
	if _, err := findDefenderCommand(programData, programFiles); err == nil {
		t.Fatal("missing tool accepted")
	}
	writeTool := func(path string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	fallback := filepath.Join(programFiles, "Windows Defender", "MpCmdRun.exe")
	writeTool(fallback)
	if got, err := findDefenderCommand(programData, programFiles); err != nil || got != fallback {
		t.Fatalf("fallback: %s, %v", got, err)
	}
	platform := filepath.Join(programData, "Microsoft", "Windows Defender", "Platform")
	older := filepath.Join(platform, "4.18.26090.1-0", "MpCmdRun.exe")
	newer := filepath.Join(platform, "4.18.26100.1-0", "MpCmdRun.exe")
	writeTool(older)
	writeTool(newer)
	if err := os.MkdirAll(filepath.Join(platform, "4.18.26110.1-0"), 0700); err != nil {
		t.Fatal(err)
	}
	if got, err := findDefenderCommand(programData, programFiles); err != nil || got != newer {
		t.Fatalf("latest available tool: %s, %v", got, err)
	}
}

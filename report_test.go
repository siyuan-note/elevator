package main

import (
	"encoding/json"
	"errors"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestReportOperation(t *testing.T) {
	for _, failure := range []error{nil, errors.New("Defender 拒绝添加排除项")} {
		listener, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer listener.Close()
		result := make(chan struct{ Token, Error string }, 1)
		go func() {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			defer connection.Close()
			_ = connection.SetReadDeadline(time.Now().Add(5 * time.Second))
			var report struct{ Token, Error string }
			if json.NewDecoder(connection).Decode(&report) == nil {
				result <- report
			}
		}()
		original := []string{"elevator.exe", opAddDefenderExclusion, `C:\Program Files\SiYuan`, `F:\A`}
		token := strings.Repeat("ab", 32)
		args := append(append([]string(nil), original...), "--report", listener.Addr().String(), token)
		err = reportOperation(args, func(actual []string) error {
			if !reflect.DeepEqual(actual, original) {
				t.Fatalf("operation arguments changed: %q", actual)
			}
			return failure
		})
		if !errors.Is(err, failure) {
			t.Fatalf("operation error changed: %v", err)
		}
		select {
		case report := <-result:
			message := ""
			if failure != nil {
				message = failure.Error()
			}
			if report.Token != token || report.Error != message {
				t.Fatalf("diagnostic report changed: %+v", report)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("diagnostic report missing")
		}
	}
}

func TestReportOperationCompatibilityAndValidation(t *testing.T) {
	original := []string{"elevator.exe", opAddDefenderExclusion, `C:\SiYuan`, `F:\A`}
	failure := errors.New("operation failed")
	if err := reportOperation(original, func(args []string) error {
		if !reflect.DeepEqual(args, original) {
			t.Fatal("legacy arguments changed")
		}
		return failure
	}); !errors.Is(err, failure) {
		t.Fatalf("legacy operation result changed: %v", err)
	}
	for _, receiver := range [][2]string{{"192.0.2.1:1234", strings.Repeat("ab", 32)}, {"localhost:1234", strings.Repeat("ab", 32)}, {"127.0.0.1:0", strings.Repeat("ab", 32)}, {"127.0.0.1:1234", "invalid"}} {
		args := append(append([]string(nil), original...), "--report", receiver[0], receiver[1])
		if err := reportOperation(args, func([]string) error { t.Fatal("invalid receiver executed an operation"); return nil }); err == nil {
			t.Fatalf("invalid receiver accepted: %q", receiver)
		}
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	_ = listener.Close()
	for _, operationErr := range []error{nil, failure} {
		args := append(append([]string(nil), original...), "--report", address, strings.Repeat("ab", 32))
		if err := reportOperation(args, func([]string) error { return operationErr }); !errors.Is(err, operationErr) {
			t.Fatalf("unavailable receiver changed operation result: %v", err)
		}
	}
}

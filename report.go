package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// reportOperation 保留原有四参数调用，仅在指定本机诊断接收端时回传结果。
func reportOperation(args []string, operation func([]string) error) error {
	if len(args) != 7 || args[4] != "--report" {
		return operation(args)
	}
	address, token := args[5], args[6]
	host, port, err := net.SplitHostPort(address)
	portNumber, portErr := strconv.Atoi(port)
	decodedToken, tokenErr := hex.DecodeString(token)
	if err != nil || host != "127.0.0.1" || portErr != nil || portNumber < 1 || portNumber > 65535 || tokenErr != nil || len(decodedToken) != 32 {
		return fmt.Errorf("invalid helper diagnostic receiver")
	}
	operationErr := operation(args[:4])
	message := ""
	if operationErr != nil {
		message = strings.ToValidUTF8(operationErr.Error(), "\uFFFD")
		if len(message) > 32*1024 {
			message = strings.ToValidUTF8(message[:32*1024], "\uFFFD") + "\n[diagnostics truncated]"
		}
	}
	// 回传失败不改变操作结果；仅连接内核传入的本机临时端口，不写入提权后的日志文件。
	connection, err := net.DialTimeout("tcp4", address, 2*time.Second)
	if err == nil {
		defer connection.Close()
		_ = connection.SetWriteDeadline(time.Now().Add(2 * time.Second))
		err = json.NewEncoder(connection).Encode(struct {
			Token string `json:"token"`
			Error string `json:"error"`
		}{token, message})
	}
	if err != nil {
		fmt.Printf("helper diagnostic report failed: %s\n", err)
	}
	return operationErr
}

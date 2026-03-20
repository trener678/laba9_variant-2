package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

type Request struct {
	Message string `json:"message"`
	Value   int    `json:"value"`
}

type Response struct {
	Original string `json:"original"`
	Length   int    `json:"length"`
	Double   int    `json:"double"`
	Error    string `json:"error,omitempty"`
}

func logErr(v ...interface{}) {
	fmt.Fprintln(os.Stderr, v...)
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	input, err := reader.ReadBytes('\n')
	if err != nil {
		logErr("read error:", err)
		return
	}

	var req Request
	if err := json.Unmarshal(input, &req); err != nil {
		logErr("json parse error:", err)

		resp := Response{
			Error: "invalid JSON",
		}

		out, _ := json.Marshal(resp)
		fmt.Println(string(out))
		return
	}

	// логируем входные данные
	logErr("received request:", req)

	resp := Response{
		Original: req.Message,
		Length:   len(req.Message),
		Double:   req.Value * 2,
	}

	out, err := json.Marshal(resp)
	if err != nil {
		logErr("json marshal error:", err)
		return
	}

	// stdout — только JSON
	fmt.Println(string(out))
}
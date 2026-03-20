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
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	// читаем весь вход
	input, err := reader.ReadBytes('\n')
	if err != nil {
		fmt.Fprintln(os.Stderr, "read error:", err)
		return
	}

	var req Request
	if err := json.Unmarshal(input, &req); err != nil {
		fmt.Fprintln(os.Stderr, "json parse error:", err)
		return
	}

	resp := Response{
		Original: req.Message,
		Length:   len(req.Message),
		Double:   req.Value * 2,
	}

	output, err := json.Marshal(resp)
	if err != nil {
		fmt.Fprintln(os.Stderr, "json marshal error:", err)
		return
	}

	fmt.Println(string(output))
}
// Only needed for the LSP extension.
// You can ignore this file until you reach that extension.
// Course-supplied transport; the agent owns document state and tool results.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type LSPClient struct {
	url                 string
	client              *http.Client
	ExtensionToLanguage map[string]string `json:"extensionToLanguage"`
}

func LSPClientFromEnvironment() (*LSPClient, error) {
	if _, configured := os.LookupEnv("CODECRAFTERS_LSP_URL"); !configured {
		return nil, nil
	}
	return NewLSPClient()
}

func NewLSPClient() (*LSPClient, error) {
	url := os.Getenv("CODECRAFTERS_LSP_URL")
	if url == "" {
		return nil, fmt.Errorf("run with the course LSP transport")
	}
	lsp := &LSPClient{url: url, client: &http.Client{Timeout: 10 * time.Second}}
	configuration, err := lsp.Call("configuration", map[string]any{})
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(configuration, lsp); err != nil {
		return nil, err
	}
	return lsp, nil
}

func (l *LSPClient) Call(action string, payload any) (json.RawMessage, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	response, err := l.client.Post(l.url+"/"+action, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != 200 {
		return nil, fmt.Errorf("LSP transport: %s", data)
	}
	return json.RawMessage(data), nil
}

func (l *LSPClient) HandleCall(action string, tool_args_map map[string]string) (string, error) {
	switch action {
	case "goToDefinition":
		fmt.Fprintln(os.Stderr, "Calling LSP Client goToDef")

		data, err := os.ReadFile(tool_args_map["filePath"])
		if err != nil {
			return "", err
		}
		text := string(data)
		file_uri := fmt.Sprintf("file://$%d", tool_args_map["filePath"])
		file_ext := filepath.Ext(tool_args_map["filePath"])
		noti_payload := map[string]any{
			"method": "textDocument/didOpen",
			"params": map[string]any{"textDocument": map[string]any{
				"uri":        file_uri,
				"languageId": l.ExtensionToLanguage[file_ext],
				"version":    1,
				"text":       text,
			}},
		}
		_, err = l.Call("noti", noti_payload)
		if err != nil {
			return "Problem with LSP call", err
		}
		line_number, err := strconv.Atoi(tool_args_map["line"])
		if err != nil {
			return "Expected line number was not valid", err
		}
		char_number, err := strconv.Atoi(tool_args_map["character"])
		if err != nil {
			return "Expected character number was not valid", err
		}
		def_payload := map[string]any{
			"method": "textDocument/definition",
			"params": map[string]any{
				"textDocument": map[string]any{
					"uri": file_uri,
				},
				"position": map[string]int{"line": line_number - 1, "character": char_number - 1},
			},
		}
		json_result, err := l.Call("request", def_payload)
		fmt.Fprintln(os.Stderr, "json_result: ", json_result)

	default:
		return "LSP is not implemented yet", nil
	}
	return "LSP is not implemented yet", nil
}

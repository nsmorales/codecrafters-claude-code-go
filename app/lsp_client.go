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
	"net/url"
	"os"
	"path/filepath"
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

func (l *LSPClient) HandleCall(action string, tool_args_map map[string]any) (string, error) {
	switch action {
	case "goToDefinition":
		fmt.Fprintln(os.Stderr, "Calling LSP Client goToDef")

		filePath := tool_args_map["filePath"].(string)

		file_abs, err := filepath.Abs(filePath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Can't read file: ", filePath)
			return "file path problem", err
		}
		file_uri := (&url.URL{Scheme: "file", Path: file_abs}).String()

		data, err := os.ReadFile(file_abs)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Can't read file: ", file_abs)
			return "", err
		}
		text := string(data)
		fmt.Fprintln(os.Stderr, "Trying file uri read file: ", file_uri)
		file_ext := filepath.Ext(filePath)
		noti_payload := map[string]any{
			"method": "textDocument/didOpen",
			"params": map[string]any{"textDocument": map[string]any{
				"uri":        file_uri,
				"languageId": l.ExtensionToLanguage[file_ext],
				"version":    1,
				"text":       text,
			}},
		}
		_, err = l.Call("notify", noti_payload)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Proble with LSP call: ", err)
			return "Problem with LSP call", err
		}
		line_number := tool_args_map["line"].(float64)
		char_number := tool_args_map["character"].(float64)
		def_payload := map[string]any{
			"method": "textDocument/definition",
			"params": map[string]any{
				"textDocument": map[string]any{
					"uri": file_uri,
				},
				"position": map[string]int{"line": int(line_number) - 1, "character": int(char_number) - 1},
			},
		}
		json_result, err := l.Call("request", def_payload)
		fmt.Fprintln(os.Stderr, "json_result: ", json_result)

	default:
		return "LSP is not implemented yet", nil
	}
	return "LSP is not implemented yet", nil
}

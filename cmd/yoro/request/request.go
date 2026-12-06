package request

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"
)

var method, data, output string
var headers []string
var timeout int

var Cmd = &cobra.Command{
	Use:  "request [METHOD] [URL]",
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		method = args[0]
		url := args[1]
		var body io.Reader
		if data != "" {
			body = io.NopCloser(stringReader(data))
		}
		req, err := http.NewRequest(method, url, body)
		if err != nil {
			return err
		}
		for _, h := range headers {
			parts := splitHeader(h)
			if len(parts) == 2 {
				req.Header.Set(parts[0], parts[1])
			}
		}
		client := &http.Client{Timeout: time.Duration(timeout) * time.Second}
		start := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		elapsed := time.Since(start)
		fmt.Printf("Status: %d\nTime: %s\n", resp.StatusCode, elapsed)
		if output != "" {
			_ = os.WriteFile(output, b, 0644)
			fmt.Println("saved to", output)
		} else {
			fmt.Println(string(b))
		}
		return nil
	},
}

func init() {
	Cmd.Flags().StringVar(&data, "data", "", "request body")
	Cmd.Flags().StringArrayVar(&headers, "header", nil, "header")
	Cmd.Flags().StringVar(&output, "output", "", "output file")
	Cmd.Flags().IntVar(&timeout, "timeout", 30, "timeout seconds")
}

func splitHeader(h string) []string {
	i := 0
	for i < len(h) && h[i] != ':' {
		i++
	}
	if i >= len(h) {
		return nil
	}
	return []string{trim(h[:i]), trim(h[i+1:])}
}
func trim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}
func stringReader(s string) *stringReadCloser {
	return &stringReadCloser{s: s}
}
type stringReadCloser struct {
	s string
	i int
}
func (r *stringReadCloser) Read(p []byte) (int, error) {
	if r.i >= len(r.s) {
		return 0, io.EOF
	}
	n := copy(p, r.s[r.i:])
	r.i += n
	return n, nil
}
func (r *stringReadCloser) Close() error { return nil }

package slyb

import (
	"bufio"
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/nimling/nimbody/cli"
	"github.com/spf13/cobra"
)

type PageRead struct {
	URL   string `json:"url"`
	Final string `json:"final,omitempty"`
	Title string `json:"title,omitempty"`
	File  string `json:"file,omitempty"`
	Bytes int    `json:"bytes"`
	Error string `json:"error,omitempty"`
}

var readSlug = regexp.MustCompile(`[^a-zA-Z0-9]+`)

func readFileName(index int, address string) string {
	parsed, err := url.Parse(address)
	name := address
	if err == nil {
		name = parsed.Host + parsed.Path
	}
	name = strings.Trim(readSlug.ReplaceAllString(name, "-"), "-")
	if len(name) > 80 {
		name = name[:80]
	}
	return fmt.Sprintf("%03d-%s.txt", index+1, name)
}

func readURLList(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var list []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if line := strings.TrimSpace(scanner.Text()); line != "" {
			list = append(list, line)
		}
	}
	return list, scanner.Err()
}

func PostReads(ctx context.Context, addresses []string, tabs int, space, out string, wait int) []PageRead {
	reads := make([]PageRead, len(addresses))
	jobs := make(chan int)
	var group sync.WaitGroup
	for range min(tabs, len(addresses)) {
		group.Add(1)
		go func() {
			defer group.Done()
			for index := range jobs {
				read := PageRead{URL: addresses[index]}
				var answer struct {
					Final string `json:"final"`
					Title string `json:"title"`
					Text  string `json:"text"`
				}
				if err := CallInto(ctx, "tab.read", map[string]any{"url": addresses[index], "space": space, "wait": wait * 1000}, &answer); err != nil {
					read.Error = err.Error()
				} else {
					read.Final, read.Title, read.Bytes = answer.Final, answer.Title, len(answer.Text)
					read.File = filepath.Join(out, readFileName(index, addresses[index]))
					if err := os.WriteFile(read.File, []byte(answer.Text), 0o600); err != nil {
						read.Error = err.Error()
					}
				}
				reads[index] = read
			}
		}()
	}
	for index := range addresses {
		jobs <- index
	}
	close(jobs)
	group.Wait()
	return reads
}

func newTabContentCreate() *cobra.Command {
	var tabs, wait int
	var space, out, file string
	create := &cobra.Command{
		Use:         "create [url]...",
		Short:       "Read the text of a list of urls in N background tabs at once and write one text file per url",
		Example:     "slyb tab content create --file urls.txt --tabs 4 --out ./text\nslyb tab content create https://a.example https://b.example --workspace <workspace_id>",
		Annotations: map[string]string{cli.AnnotationMCP: "write"},
		RunE: func(cmd *cobra.Command, args []string) error {
			addresses := args
			if file != "" {
				list, err := readURLList(file)
				if err != nil {
					return err
				}
				addresses = append(addresses, list...)
			}
			if len(addresses) == 0 {
				return cli.Rejected("name the urls, or pass --file with one url per line", "slyb tab content create https://a.example")
			}
			if tabs < 1 {
				return cli.Rejected("--tabs is at least 1", "")
			}
			if err := os.MkdirAll(out, 0o700); err != nil {
				return err
			}
			return printValue(cmd, PostReads(cmd.Context(), addresses, tabs, space, out, wait))
		},
	}
	create.Flags().IntVar(&tabs, "tabs", 4, "How many tabs read at the same time")
	create.Flags().StringVar(&space, "workspace", "", "Read with this workspace's login")
	create.Flags().StringVar(&out, "out", ".", "Folder the text files are written to")
	create.Flags().StringVar(&file, "file", "", "A file with one url per line")
	create.Flags().IntVar(&wait, "wait", 0, "Seconds to wait after a page loads, for pages that fill in late")
	return create
}

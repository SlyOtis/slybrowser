package slyb

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/nimling/nimbody/cli"
	"github.com/spf13/cobra"
)

const (
	DownloadDirect = "direct"
	DownloadPage   = "yt-dlp"
)

type Download struct {
	URL    string `json:"url"`
	Path   string `json:"path"`
	Title  string `json:"title"`
	Source string `json:"source"`
	Bytes  int64  `json:"bytes"`
}

func PostDownload(cmd *cobra.Command, address, folder string) (Download, error) {
	ctx := cmd.Context()
	parsed, err := url.Parse(address)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return Download{}, cli.Rejected("a download takes an http or https address", "slyb download create https://www.youtube.com/watch?v=<id>")
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return Download{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return Download{}, err
	}
	request.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:140.0) Gecko/20100101 Firefox/140.0")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return Download{}, err
	}
	defer response.Body.Close()
	kind := response.Header.Get("Content-Type")
	if response.StatusCode == http.StatusOK && (strings.HasPrefix(kind, "video/") || strings.HasPrefix(kind, "audio/")) {
		name := path.Base(parsed.Path)
		if name == "" || name == "." || name == "/" {
			name = parsed.Host
		}
		if filepath.Ext(name) == "" {
			name += "." + strings.TrimPrefix(strings.SplitN(strings.SplitN(kind, ";", 2)[0], "/", 2)[1], "x-")
		}
		stem, ext := strings.TrimSuffix(name, filepath.Ext(name)), filepath.Ext(name)
		target := filepath.Join(folder, name)
		for i := 1; ; i++ {
			if _, err := os.Stat(target); os.IsNotExist(err) {
				break
			}
			target = filepath.Join(folder, fmt.Sprintf("%s-%d%s", stem, i, ext))
		}
		file, err := os.Create(target + ".part")
		if err != nil {
			return Download{}, err
		}
		size, err := io.Copy(file, response.Body)
		if closed := file.Close(); err == nil {
			err = closed
		}
		if err == nil {
			err = os.Rename(target+".part", target)
		}
		if err != nil {
			os.Remove(target + ".part")
			return Download{}, err
		}
		return Download{URL: address, Path: target, Title: strings.TrimSuffix(filepath.Base(target), ext), Source: DownloadDirect, Bytes: size}, nil
	}
	response.Body.Close()
	tool, err := exec.LookPath("yt-dlp")
	if err != nil {
		return Download{}, cli.Refused("the address is a page, not a video file, and pages are read with yt-dlp, which is not installed", "brew install yt-dlp")
	}
	out, err := exec.CommandContext(ctx, tool, "--no-playlist", "--no-progress", "--quiet", "--no-warnings", "--merge-output-format", "mp4",
		"-P", folder, "-o", "%(title).120B [%(id)s].%(ext)s", "--print", "after_move:%(title)s", "--print", "after_move:%(filepath)s", address).CombinedOutput()
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil || len(lines) < 2 {
		return Download{}, cli.Refused("yt-dlp could not download "+address+": "+lines[len(lines)-1], "yt-dlp -U")
	}
	target := lines[len(lines)-1]
	info, err := os.Stat(target)
	if err != nil {
		return Download{}, err
	}
	return Download{URL: address, Path: target, Title: lines[len(lines)-2], Source: DownloadPage, Bytes: info.Size()}, nil
}

func NewDownloadCommand() *cobra.Command {
	download := &cobra.Command{Use: "download", Short: "Videos saved from an address to a folder on this machine"}
	var folder string
	create := &cobra.Command{
		Use:   "create <url>",
		Short: "Download the video at an address: a video file as it is, a page of YouTube or any other site through yt-dlp",
		Long: "An address that answers with a video or audio file is saved as that file. Any other address is a page, and the\n" +
			"video on it is read with yt-dlp in its best quality as mp4, one video and never a playlist. The file lands in\n" +
			"--out, ~/Downloads when empty, and a name already there gets a number.",
		Example:     "slyb download create https://www.youtube.com/watch?v=dQw4w9WgXcQ\nslyb download create https://example.org/clip.mp4 --out ~/Movies",
		Args:        cobra.ExactArgs(1),
		Annotations: map[string]string{cli.AnnotationMCP: "write"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if folder == "" {
				home, err := os.UserHomeDir()
				if err != nil {
					return err
				}
				folder = filepath.Join(home, "Downloads")
			}
			if strings.HasPrefix(folder, "~/") {
				home, err := os.UserHomeDir()
				if err != nil {
					return err
				}
				folder = filepath.Join(home, folder[2:])
			}
			finish := step("download", "Downloading "+args[0])
			made, err := PostDownload(cmd, args[0], folder)
			finish(err)
			if err != nil {
				return err
			}
			return printValue(cmd, made)
		},
	}
	create.Flags().StringVar(&folder, "out", "", "The folder the file lands in, ~/Downloads when empty")
	download.AddCommand(create)
	return download
}

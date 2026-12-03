package slyb

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/go-faster/city"
	"github.com/nimling/nimbody/cli"
	"github.com/spf13/cobra"
)

const browserName = "Slyb"

const browserBundle = "no.slytech.slyb"

const browserPath = "/Applications/Slyb.app"

const browserExecutable = "slyb"

var unusedFiles = []string{"Contents/MacOS/updater.app", "Contents/Resources/updater.ini", "Contents/Resources/precomplete", "Contents/Resources/removed-files"}

const updateAgent = "no.slytech.slyb.update"

const zenTeam = "9V5K9TP787"

const zenRelease = "https://api.github.com/repos/zen-browser/desktop/releases/latest"

const zenAsset = "zen.macos-universal.dmg"

const brandImages = "chrome/browser/content/branding/"

const registerTool = "/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"

type Browser struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Bundle  string `json:"bundle"`
	Version string `json:"version"`
	Staged  string `json:"staged"`
	Latest  string `json:"latest,omitempty"`
	Running bool   `json:"running"`
}

type zenBuild struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name   string `json:"name"`
		Digest string `json:"digest"`
		URL    string `json:"browser_download_url"`
	} `json:"assets"`
}

func stagedPath() (string, error) {
	home, err := Home()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "app", browserName+".app"), nil
}

func bundleVersion(bundle string) string {
	out, err := exec.Command("plutil", "-extract", "CFBundleShortVersionString", "raw", filepath.Join(bundle, "Contents", "Info.plist")).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func browserRunning() bool {
	return exec.Command("pgrep", "-f", browserPath+"/Contents/MacOS/").Run() == nil
}

func GetBrowser() (Browser, error) {
	staged, err := stagedPath()
	if err != nil {
		return Browser{}, err
	}
	return Browser{
		Name:    browserName,
		Path:    browserPath,
		Bundle:  browserBundle,
		Version: bundleVersion(browserPath),
		Staged:  bundleVersion(staged),
		Running: browserRunning(),
	}, nil
}

func getZenBuild(ctx context.Context) (zenBuild, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, zenRelease, nil)
	if err != nil {
		return zenBuild{}, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "slyb")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return zenBuild{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return zenBuild{}, fmt.Errorf("the Zen release list answered %s", response.Status)
	}
	var build zenBuild
	if err := json.NewDecoder(response.Body).Decode(&build); err != nil {
		return zenBuild{}, err
	}
	if build.Tag == "" {
		return zenBuild{}, fmt.Errorf("the Zen release list names no release")
	}
	return build, nil
}

func fileDigest(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return "sha256:" + hex.EncodeToString(hash.Sum(nil)), nil
}

func getZenImage(ctx context.Context, build zenBuild) (string, error) {
	home, err := Home()
	if err != nil {
		return "", err
	}
	var url, digest string
	for _, asset := range build.Assets {
		if asset.Name == zenAsset {
			url, digest = asset.URL, asset.Digest
		}
	}
	if url == "" {
		return "", fmt.Errorf("Zen %s has no %s", build.Tag, zenAsset)
	}
	if !strings.HasPrefix(digest, "sha256:") {
		return "", cli.Refused("Zen "+build.Tag+" publishes no sha256 for "+zenAsset+", so the download cannot be checked", "")
	}
	cache := filepath.Join(home, "cache", "zen")
	if err := os.MkdirAll(cache, 0o700); err != nil {
		return "", err
	}
	image := filepath.Join(cache, build.Tag+".dmg")
	if found, err := fileDigest(image); err == nil && found == digest {
		return image, nil
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("User-Agent", "slyb")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the download of Zen %s answered %s", build.Tag, response.Status)
	}
	part := image + ".part"
	file, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(file, response.Body)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", err
	}
	found, err := fileDigest(part)
	if err != nil {
		return "", err
	}
	if found != digest {
		return "", cli.Refused("the download of Zen "+build.Tag+" has "+found+", the release names "+digest, "")
	}
	return image, os.Rename(part, image)
}

func tool(ctx context.Context, name string, args ...string) error {
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %s", name, strings.Join(args, " "), strings.TrimSpace(string(out)))
	}
	return nil
}

const signIdentity = "slyb code signing"

const identityRequest = `[req]
distinguished_name = dn
x509_extensions = ext
prompt = no
[dn]
CN = ` + signIdentity + `
[ext]
basicConstraints = critical, CA:false
keyUsage = critical, digitalSignature
extendedKeyUsage = critical, codeSigning
`

func putIdentity(ctx context.Context) error {
	found, err := exec.CommandContext(ctx, "security", "find-identity", "-p", "codesigning").Output()
	if err != nil {
		return err
	}
	if strings.Contains(string(found), `"`+signIdentity+`"`) {
		return nil
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "slyb-identity")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	request := filepath.Join(work, "request.cnf")
	if err := os.WriteFile(request, []byte(identityRequest), 0o600); err != nil {
		return err
	}
	key, certificate, bundle := filepath.Join(work, "key.pem"), filepath.Join(work, "cert.pem"), filepath.Join(work, "identity.p12")
	if err := tool(ctx, "/usr/bin/openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-keyout", key, "-out", certificate, "-days", "3650", "-config", request); err != nil {
		return err
	}
	if err := tool(ctx, "/usr/bin/openssl", "pkcs12", "-export", "-inkey", key, "-in", certificate, "-name", signIdentity, "-out", bundle, "-passout", "pass:"+signIdentity); err != nil {
		return err
	}
	return tool(ctx, "security", "import", bundle, "-k", filepath.Join(userHome, "Library", "Keychains", "login.keychain-db"), "-P", signIdentity, "-T", "/usr/bin/codesign")
}

func postStaged(ctx context.Context, assets fs.FS, image, staged string) error {
	mount := filepath.Join(filepath.Dir(image), "mount")
	if err := os.MkdirAll(mount, 0o700); err != nil {
		return err
	}
	if err := tool(ctx, "hdiutil", "attach", "-nobrowse", "-readonly", "-noautoopen", "-mountpoint", mount, image); err != nil {
		return err
	}
	defer exec.Command("hdiutil", "detach", mount, "-force").Run()
	bundles, err := filepath.Glob(filepath.Join(mount, "*.app"))
	if err != nil {
		return err
	}
	if len(bundles) != 1 {
		return fmt.Errorf("%s holds %d apps, one expected", image, len(bundles))
	}
	source := bundles[0]
	if err := os.RemoveAll(staged); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(staged), 0o700); err != nil {
		return err
	}
	verified := make(chan error, 1)
	go func() {
		verified <- tool(ctx, "codesign", "--verify", "--deep", source)
	}()
	copied := tool(ctx, "ditto", source, staged)
	if err := <-verified; err != nil {
		os.RemoveAll(staged)
		return cli.Refused("the Zen in "+image+" does not carry a valid signature", err.Error())
	}
	if copied != nil {
		return copied
	}
	signed, err := exec.CommandContext(ctx, "codesign", "-dv", source).CombinedOutput()
	if err != nil {
		return err
	}
	if !strings.Contains(string(signed), "TeamIdentifier="+zenTeam+"\n") {
		os.RemoveAll(staged)
		return cli.Refused("the Zen in "+image+" is not signed by the Zen team "+zenTeam, "")
	}
	if err := tool(ctx, "xattr", "-cr", staged); err != nil {
		return err
	}
	for _, unused := range unusedFiles {
		if err := os.RemoveAll(filepath.Join(staged, unused)); err != nil {
			return err
		}
	}
	plist := filepath.Join(staged, "Contents", "Info.plist")
	icon, err := exec.CommandContext(ctx, "plutil", "-extract", "CFBundleIconFile", "raw", plist).Output()
	if err != nil {
		return err
	}
	executable, err := exec.CommandContext(ctx, "plutil", "-extract", "CFBundleExecutable", "raw", plist).Output()
	if err != nil {
		return err
	}
	macOS := filepath.Join(staged, "Contents", "MacOS")
	if err := os.Rename(filepath.Join(macOS, strings.TrimSpace(string(executable))), filepath.Join(macOS, browserExecutable)); err != nil {
		return err
	}
	for key, value := range map[string]string{
		"CFBundleName":          browserName,
		"CFBundleDisplayName":   browserName,
		"CFBundleIdentifier":    browserBundle,
		"CFBundleExecutable":    browserExecutable,
		"CFBundleGetInfoString": browserName + " " + bundleVersion(staged),
	} {
		if err := tool(ctx, "plutil", "-replace", key, "-string", value, plist); err != nil {
			return err
		}
	}
	if _, err := putPlistBrand(ctx, plist); err != nil {
		return err
	}
	if _, err := putBundleNames(ctx, staged); err != nil {
		return err
	}
	resources := filepath.Join(staged, "Contents", "Resources")
	icns, err := fs.ReadFile(assets, "app/slyb.icns")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(resources, strings.TrimSpace(string(icon))), icns, 0o644); err != nil {
		return err
	}
	policies, err := fs.ReadFile(assets, "app/policies.json")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(resources, "distribution"), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(resources, "distribution", "policies.json"), policies, 0o644); err != nil {
		return err
	}
	browserBrand, rootBrand := make(chan error, 1), make(chan error, 1)
	go func() {
		texts, images, err := putBrand(filepath.Join(resources, "browser", "omni.ja"), assets)
		if err == nil && (texts == 0 || images == 0) {
			err = fmt.Errorf("browser/omni.ja gave %d brand texts and %d brand images, both expected", texts, images)
		}
		browserBrand <- err
	}()
	go func() {
		texts, _, err := putBrand(filepath.Join(resources, "omni.ja"), assets)
		if err == nil && texts == 0 {
			err = fmt.Errorf("omni.ja gave no brand texts")
		}
		rootBrand <- err
	}()
	entitlements, err := fs.ReadFile(assets, "app/entitlements.plist")
	if err != nil {
		return err
	}
	granted := filepath.Join(filepath.Dir(staged), "entitlements.plist")
	if err := os.WriteFile(granted, entitlements, 0o600); err != nil {
		return err
	}
	if err := putIdentity(ctx); err != nil {
		return err
	}
	helpers, err := filepath.Glob(filepath.Join(macOS, "*.app"))
	if err != nil {
		return err
	}
	for _, helper := range helpers {
		changed, err := putHelperBrand(ctx, helper)
		if err != nil {
			return err
		}
		if !changed {
			continue
		}
		if err := tool(ctx, "codesign", "--force", "--sign", signIdentity, "--options", "runtime", "--entitlements", granted, helper); err != nil {
			return err
		}
	}
	if err := errors.Join(<-browserBrand, <-rootBrand); err != nil {
		return err
	}
	if err := tool(ctx, "codesign", "--force", "--sign", signIdentity, "--options", "runtime", "--entitlements", granted, staged); err != nil {
		return err
	}
	return tool(ctx, "codesign", "--verify", "--strict", staged)
}

var brandWord = regexp.MustCompile(`\bZen(CP| Browser)?\b`)

const creditFile = "localization/en-US/browser/aboutDialog.ftl"

const buildConfigFile = "chrome/toolkit/content/global/buildconfig.html"

const creditLine = `community-2 = { -brand-short-name } stands on <label data-l10n-name="community-mozillaLink">Firefox and its Gecko engine</label>, by way of Zen Browser from the { -vendor-short-name }: a <label data-l10n-name="community-creditsLink">global community</label> whose work is what lets a browser enter the AI era without becoming yet another wrapper app.`

func creditText(text string) string {
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		if strings.HasPrefix(line, "community-2 = ") {
			lines[index] = creditLine
		}
	}
	return strings.Join(lines, "\n")
}

func brandText(text string) string {
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		if !strings.Contains(strings.ToLower(line), "vendor") {
			lines[index] = brandWord.ReplaceAllString(line, browserName)
		}
	}
	return strings.Join(lines, "\n")
}

func putBrand(archive string, assets fs.FS) (int, int, error) {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return 0, 0, err
	}
	defer reader.Close()
	branded := archive + ".part"
	out, err := os.OpenFile(branded, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return 0, 0, err
	}
	defer out.Close()
	writer := zip.NewWriter(out)
	texts, images := 0, 0
	for _, file := range reader.File {
		var content []byte
		locale := strings.HasPrefix(file.Name, "localization/") || strings.Contains(file.Name, "/locale/")
		switch {
		case strings.HasPrefix(file.Name, brandImages):
			image, err := fs.ReadFile(assets, "app/branding/"+strings.TrimPrefix(file.Name, brandImages))
			if err == nil {
				content = image
				images++
			}
		case file.Name == buildConfigFile || locale && (path.Ext(file.Name) == ".ftl" || path.Ext(file.Name) == ".properties"):
			source, err := file.Open()
			if err != nil {
				return 0, 0, err
			}
			raw, err := io.ReadAll(source)
			source.Close()
			if err != nil {
				return 0, 0, err
			}
			text := brandText(string(raw))
			if file.Name == creditFile {
				text = creditText(text)
			}
			if text != string(raw) {
				content = []byte(text)
				texts++
			}
		}
		if content == nil {
			if err := writer.Copy(file); err != nil {
				return 0, 0, err
			}
			continue
		}
		entry, err := writer.CreateHeader(&zip.FileHeader{Name: file.Name, Method: zip.Store, Modified: file.Modified})
		if err != nil {
			return 0, 0, err
		}
		if _, err := entry.Write(content); err != nil {
			return 0, 0, err
		}
	}
	if err := writer.Close(); err != nil {
		return 0, 0, err
	}
	return texts, images, os.Rename(branded, archive)
}

func putPlistBrand(ctx context.Context, plist string) (bool, error) {
	if err := tool(ctx, "plutil", "-convert", "xml1", plist); err != nil {
		return false, err
	}
	raw, err := os.ReadFile(plist)
	if err != nil {
		return false, err
	}
	text := brandText(string(raw))
	if text == string(raw) {
		return false, nil
	}
	if err := os.WriteFile(plist, []byte(text), 0o644); err != nil {
		return false, err
	}
	return true, tool(ctx, "plutil", "-lint", plist)
}

func putBundleNames(ctx context.Context, bundle string) (bool, error) {
	names, err := filepath.Glob(filepath.Join(bundle, "Contents", "Resources", "*.lproj", "InfoPlist.strings"))
	if err != nil {
		return false, err
	}
	changed := false
	for _, name := range names {
		branded, err := putPlistBrand(ctx, name)
		if err != nil {
			return false, err
		}
		changed = changed || branded
	}
	return changed, nil
}

func putHelperBrand(ctx context.Context, helper string) (bool, error) {
	plist := filepath.Join(helper, "Contents", "Info.plist")
	executable, err := exec.CommandContext(ctx, "plutil", "-extract", "CFBundleExecutable", "raw", plist).Output()
	if err != nil {
		return false, err
	}
	name := strings.TrimSpace(string(executable))
	branded := brandWord.ReplaceAllString(name, browserName)
	changed := branded != name
	if changed {
		macOS := filepath.Join(helper, "Contents", "MacOS")
		if err := os.Rename(filepath.Join(macOS, name), filepath.Join(macOS, branded)); err != nil {
			return false, err
		}
		if err := os.Symlink(branded, filepath.Join(macOS, name)); err != nil {
			return false, err
		}
		if err := tool(ctx, "plutil", "-replace", "CFBundleExecutable", "-string", branded, plist); err != nil {
			return false, err
		}
	}
	named, err := putBundleNames(ctx, helper)
	return changed || named, err
}

func PutBrowser(ctx context.Context, assets fs.FS, force bool) (Browser, error) {
	browser, err := GetBrowser()
	if err != nil {
		return Browser{}, err
	}
	staged, err := stagedPath()
	if err != nil {
		return Browser{}, err
	}
	if browser.Staged == "" || force {
		finish := step("release", "Read the latest Zen release")
		build, err := getZenBuild(ctx)
		finish(err)
		if err != nil {
			return Browser{}, err
		}
		browser.Latest = build.Tag
		if force || build.Tag != browser.Version {
			finish = step("download", "Download and check Zen "+build.Tag)
			image, err := getZenImage(ctx, build)
			finish(err)
			if err != nil {
				return Browser{}, err
			}
			finish = step("build", "Build "+browserName+" from Zen "+build.Tag)
			err = postStaged(ctx, assets, image, staged)
			if err != nil {
				os.RemoveAll(staged)
			}
			finish(err)
			if err != nil {
				return Browser{}, err
			}
			browser.Staged = bundleVersion(staged)
		}
	}
	if browser.Staged != "" && !browser.Running {
		if err := os.RemoveAll(browserPath); err != nil {
			return Browser{}, err
		}
		if err := os.Rename(staged, browserPath); err != nil {
			return Browser{}, err
		}
		if err := tool(ctx, registerTool, "-f", browserPath); err != nil {
			return Browser{}, err
		}
		browser.Version, browser.Staged = browser.Staged, ""
	}
	return browser, nil
}

func installHash(bundle string) string {
	units := utf16.Encode([]rune(filepath.Join(bundle, "Contents", "MacOS")))
	raw := make([]byte, 0, len(units)*2)
	for _, unit := range units {
		raw = append(raw, byte(unit), byte(unit>>8))
	}
	return fmt.Sprintf("%016X", city.CH64(raw))
}

func putSection(path, section string, lines []string) error {
	file, err := os.Open(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var kept []string
	if err == nil {
		scanner := bufio.NewScanner(file)
		skipping := false
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(strings.TrimSpace(line), "[") {
				skipping = strings.TrimSpace(line) == section
			}
			if !skipping {
				kept = append(kept, line)
			}
		}
		file.Close()
		if err := scanner.Err(); err != nil {
			return err
		}
	}
	for len(kept) > 0 && strings.TrimSpace(kept[len(kept)-1]) == "" {
		kept = kept[:len(kept)-1]
	}
	if len(kept) > 0 {
		kept = append(kept, "")
	}
	kept = append(kept, section)
	kept = append(kept, lines...)
	return os.WriteFile(path, []byte(strings.Join(kept, "\n")+"\n\n"), 0o644)
}

func PutBrowserProfile(zen, profile, bundle string) error {
	chosen := profile
	if relative, err := filepath.Rel(zen, profile); err == nil && !strings.HasPrefix(relative, "..") {
		chosen = relative
	}
	hash := installHash(bundle)
	lines := []string{"Default=" + chosen, "Locked=1"}
	if err := putSection(filepath.Join(zen, "profiles.ini"), "[Install"+hash+"]", lines); err != nil {
		return err
	}
	return putSection(filepath.Join(zen, "installs.ini"), "["+hash+"]", lines)
}

func PostRaycast(assets fs.FS) (string, error) {
	home, err := Home()
	if err != nil {
		return "", err
	}
	root := filepath.Join(home, "raycast")
	if err := os.RemoveAll(root); err != nil {
		return "", err
	}
	err = fs.WalkDir(assets, "raycast", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(assets, path)
		if err != nil {
			return err
		}
		target := filepath.Join(root, strings.TrimPrefix(path, "raycast/"))
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		mode := os.FileMode(0o600)
		if strings.HasSuffix(path, ".sh") || strings.HasPrefix(path, "raycast/bin/") {
			mode = 0o700
		}
		return os.WriteFile(target, content, mode)
	})
	return root, err
}

const launcherPlist = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key>
	<string>%[1]s</string>
	<key>CFBundleDisplayName</key>
	<string>%[1]s</string>
	<key>CFBundleIdentifier</key>
	<string>%[2]s</string>
	<key>CFBundleExecutable</key>
	<string>run</string>
	<key>CFBundleIconFile</key>
	<string>slyb</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleShortVersionString</key>
	<string>%[3]s</string>
	<key>LSUIElement</key>
	<true/>
</dict>
</plist>
`

func PostLaunchers(assets fs.FS, raycast, root string) ([]string, error) {
	icns, err := fs.ReadFile(assets, "app/slyb.icns")
	if err != nil {
		return nil, err
	}
	scripts, err := fs.Glob(assets, "raycast/*.sh")
	if err != nil {
		return nil, err
	}
	if err := os.RemoveAll(root); err != nil {
		return nil, err
	}
	launchers := []string{}
	for _, script := range scripts {
		content, err := fs.ReadFile(assets, script)
		if err != nil {
			return nil, err
		}
		title := ""
		for _, line := range strings.Split(string(content), "\n") {
			if rest, found := strings.CutPrefix(line, "# @raycast.title "); found {
				title = strings.TrimSpace(rest)
			}
		}
		if title == "" {
			return nil, fmt.Errorf("%s has no @raycast.title", script)
		}
		slug := strings.TrimSuffix(filepath.Base(script), ".sh")
		name := title
		if !strings.Contains(title, browserName) {
			name = browserName + " " + title
		}
		bundle := filepath.Join(root, name+".app")
		if err := os.MkdirAll(filepath.Join(bundle, "Contents", "MacOS"), 0o755); err != nil {
			return nil, err
		}
		if err := os.MkdirAll(filepath.Join(bundle, "Contents", "Resources"), 0o755); err != nil {
			return nil, err
		}
		plist := fmt.Sprintf(launcherPlist, name, browserBundle+"."+slug, GetVersion())
		if err := os.WriteFile(filepath.Join(bundle, "Contents", "Info.plist"), []byte(plist), 0o644); err != nil {
			return nil, err
		}
		run := "#!/bin/bash\nSLYB_LAUNCHER=1 exec \"" + filepath.Join(raycast, filepath.Base(script)) + "\"\n"
		if err := os.WriteFile(filepath.Join(bundle, "Contents", "MacOS", "run"), []byte(run), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(bundle, "Contents", "Resources", "slyb.icns"), icns, 0o644); err != nil {
			return nil, err
		}
		launchers = append(launchers, bundle)
	}
	return launchers, nil
}

const agentPlist = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%[1]s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%[2]s</string>
		<string>browser</string>
		<string>update</string>
	</array>
	<key>StartInterval</key>
	<integer>21600</integer>
	<key>StandardOutPath</key>
	<string>%[3]s</string>
	<key>StandardErrorPath</key>
	<string>%[3]s</string>
</dict>
</plist>
`

func PutUpdateAgent(ctx context.Context, executable string) (string, error) {
	home, err := Home()
	if err != nil {
		return "", err
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	agents := filepath.Join(userHome, "Library", "LaunchAgents")
	if err := os.MkdirAll(agents, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(agents, updateAgent+".plist")
	plist := fmt.Sprintf(agentPlist, updateAgent, executable, filepath.Join(home, "update.log"))
	if err := os.WriteFile(path, []byte(plist), 0o644); err != nil {
		return "", err
	}
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	exec.CommandContext(ctx, "launchctl", "bootout", domain+"/"+updateAgent).Run()
	deadline := time.Now().Add(5 * time.Second)
	for {
		err = tool(ctx, "launchctl", "bootstrap", domain, path)
		if err == nil || time.Now().After(deadline) {
			return path, err
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func NewBrowserCommand(assets fs.FS) *cobra.Command {
	browser := &cobra.Command{Use: "browser", Short: "The Slyb app: the official Zen release under its own name, icon and bundle id"}

	get := &cobra.Command{
		Use:         "get",
		Short:       "Show the Slyb app, the Zen version it was built from, a staged build and whether it runs",
		Example:     "slyb browser get",
		Args:        cobra.NoArgs,
		Annotations: map[string]string{cli.AnnotationMCP: "read"},
		RunE: func(cmd *cobra.Command, args []string) error {
			found, err := GetBrowser()
			if err != nil {
				return err
			}
			return printValue(cmd, found)
		},
	}

	var force bool
	update := &cobra.Command{
		Use:   "update",
		Short: "Build Slyb from the latest Zen release when it is newer, and put it in place when Slyb is not running",
		Long: "Read the latest Zen release, download its disk image, check it against the published sha256 and the Zen\n" +
			"team's signature, copy it under the Slyb name, icon, bundle id and brand strings with Zen's own updater turned off, and\n" +
			"sign the copy with the self-signed identity \"slyb code signing\", made once in the login keychain so macOS permissions survive a rebuild. The build is staged in ~/.slyb/app and moved to /Applications/Slyb.app\n" +
			"only while Slyb is not running; a staged build moves in on the next run that finds it closed.",
		Example:     "slyb browser update\nslyb browser update --force",
		Args:        cobra.NoArgs,
		Annotations: map[string]string{cli.AnnotationMCP: cli.AccessNone},
		RunE: func(cmd *cobra.Command, args []string) error {
			updated, err := PutBrowser(cmd.Context(), assets, force)
			if err != nil {
				return err
			}
			return printValue(cmd, updated)
		},
	}
	update.Flags().BoolVar(&force, "force", false, "Build again even when Slyb already is the latest Zen release")

	browser.AddCommand(get, update)
	return browser
}

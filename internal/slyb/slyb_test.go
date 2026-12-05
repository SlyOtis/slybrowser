package slyb

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/nimling/nimbody/cli"
	"github.com/nimling/nimflow/graph"
	slybrowser "github.com/slyotis/slybrowser"
)

func TestNormalURL(t *testing.T) {
	cases := map[string]string{
		"https://GitHub.com/SlyOtis/lcp/?tab=1#readme": "https://github.com/SlyOtis/lcp",
		"https://example.com/openapi.json":             "",
		"https://git.example.com/api/v3/$1":            "",
		"http://localhost:4600/page/overview.":         "http://localhost:4600/page/overview",
		"http://schemas.datacontract.org/2004/07":      "",
	}
	for raw, want := range cases {
		if got := normalURL(raw); got != want {
			t.Errorf("normalURL(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestPutPrefsReplacesBlock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.js")
	if err := os.WriteFile(path, []byte("user_pref(\"a\", 1);\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := putPrefs(path); err != nil {
			t.Fatal(err)
		}
	}
	raw, _ := os.ReadFile(path)
	text := string(raw)
	if strings.Count(text, prefsStart) != 1 || !strings.HasPrefix(text, "user_pref(\"a\", 1);\n") {
		t.Fatalf("user.js not kept with one block:\n%s", text)
	}
	if !strings.Contains(text, `user_pref("identity.fxaccounts.enabled", false);`) {
		t.Fatal("account sign in is not turned off")
	}
}

func TestGetDiaSpace(t *testing.T) {
	dir := t.TempDir()
	bookmarks := `{"roots":{"bookmark_bar":{"children":[{"type":"folder","name":"Personal","children":[
		{"type":"url","name":"Photos","url":"https://photos.google.com/"},
		{"type":"folder","name":"AI","children":[{"type":"url","name":"Claude","url":"https://claude.ai/"},
			{"type":"folder","name":"LLMs","children":[{"type":"url","name":"Ollama","url":"https://ollama.com/"}]}]}]}]},
		"other":{"children":[{"type":"url","name":"News","url":"https://nrk.no/"}]},"synced":{"children":[]}}}`
	if err := os.WriteFile(filepath.Join(dir, "Bookmarks"), []byte(bookmarks), 0o600); err != nil {
		t.Fatal(err)
	}
	sessions := filepath.Join(dir, "Sessions")
	if err := os.MkdirAll(sessions, 0o700); err != nil {
		t.Fatal(err)
	}
	data := append([]byte("SNSS"), 3, 0, 0, 0)
	data = append(data, snssCommand(snssUpdateTabNavigation, snssNavigation(1, 0, "https://zen.dev", "Zen"))...)
	if err := os.WriteFile(filepath.Join(sessions, "Session_1"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	space, err := GetDiaSpace(DiaProfile{Dir: dir, Name: "Personal"}, "Personal")
	if err != nil {
		t.Fatal(err)
	}
	if len(space.Tabs) != 1 || space.Tabs[0].Title != "Photos" {
		t.Fatalf("pinned = %+v", space.Tabs)
	}
	labels := []string{}
	for _, folder := range space.Folders {
		labels = append(labels, folder.Label)
	}
	if strings.Join(labels, "|") != "AI|AI / LLMs|Other bookmarks" {
		t.Fatalf("folders = %v", labels)
	}
	if len(space.Loose) != 1 || space.Loose[0].URL != "https://zen.dev" {
		t.Fatalf("open tabs = %+v", space.Loose)
	}
}

func snssCommand(id byte, payload []byte) []byte {
	size := len(payload) + 1
	return append([]byte{byte(size), byte(size >> 8), id}, payload...)
}

func snssNavigation(tab int32, index int32, url, title string) []byte {
	body := binary.LittleEndian.AppendUint32(nil, uint32(tab))
	body = binary.LittleEndian.AppendUint32(body, uint32(index))
	body = binary.LittleEndian.AppendUint32(body, uint32(len(url)))
	body = append(body, url...)
	for len(body)%4 != 0 {
		body = append(body, 0)
	}
	units := utf16.Encode([]rune(title))
	body = binary.LittleEndian.AppendUint32(body, uint32(len(units)))
	for _, unit := range units {
		body = binary.LittleEndian.AppendUint16(body, unit)
	}
	for len(body)%4 != 0 {
		body = append(body, 0)
	}
	return append(binary.LittleEndian.AppendUint32(nil, uint32(len(body))), body...)
}

func TestGetSessionTabs(t *testing.T) {
	pair := func(a, b int32) []byte {
		return binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint32(nil, uint32(a)), uint32(b))
	}
	data := append([]byte("SNSS"), 3, 0, 0, 0)
	data = append(data, snssCommand(snssUpdateTabNavigation, snssNavigation(1, 0, "https://old.dev", "Old"))...)
	data = append(data, snssCommand(snssUpdateTabNavigation, snssNavigation(1, 1, "https://zen.dev", "Zen æøå"))...)
	data = append(data, snssCommand(snssSetSelectedNavIndex, pair(1, 1))...)
	data = append(data, snssCommand(snssSetPinnedState, append(binary.LittleEndian.AppendUint32(nil, 1), 1, 0, 0, 0))...)
	data = append(data, snssCommand(snssUpdateTabNavigation, snssNavigation(2, 0, "https://closed.dev", "Closed"))...)
	data = append(data, snssCommand(snssTabClosed, append(binary.LittleEndian.AppendUint32(nil, 2), make([]byte, 8)...))...)
	path := filepath.Join(t.TempDir(), "Session_1")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	tabs, err := GetSessionTabs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(tabs) != 1 || tabs[0].URL != "https://zen.dev" || tabs[0].Title != "Zen æøå" || !tabs[0].Pinned {
		t.Fatalf("tabs = %+v", tabs)
	}
}

func TestGetArcSpaces(t *testing.T) {
	sidebar := `{"sidebar":{"containers":[{"global":{}},{
		"topAppsContainerIDs":[{"default":true},"top"],"spaces":["s1",{"id":"s1","title":"Work","containerIDs":["unpinned","u1","pinned","p1"],"customInfo":{"iconType":{"emoji_v2":"💼"}}}],
		"items":["top",{"id":"top","childrenIds":["m1"],"data":{"itemContainer":{}}},"m1",{"id":"m1","title":null,"childrenIds":[],"data":{"tab":{"savedURL":"https://mail.google.com","savedTitle":"Mail"}}},"u1",{"id":"u1","childrenIds":["h1"],"data":{"itemContainer":{}}},"h1",{"id":"h1","title":null,"childrenIds":[],"data":{"tab":{"savedURL":"https://news.ycombinator.com","savedTitle":"HN"}}},"p1",{"id":"p1","childrenIds":["t1","f1"],"data":{"itemContainer":{}}},
			"t1",{"id":"t1","title":null,"childrenIds":[],"data":{"tab":{"savedURL":"https://github.com","savedTitle":"GitHub"}}},
			"f1",{"id":"f1","title":"Docs","childrenIds":["t2"],"data":{"list":{}}},
			"t2",{"id":"t2","title":"Go","childrenIds":[],"data":{"tab":{"savedURL":"https://go.dev","savedTitle":"The Go Language"}}}]}]}}`
	path := filepath.Join(t.TempDir(), "StorableSidebar.json")
	if err := os.WriteFile(path, []byte(sidebar), 0o600); err != nil {
		t.Fatal(err)
	}
	imported, err := GetArcSpaces(path)
	if err != nil {
		t.Fatal(err)
	}
	spaces := imported.Spaces
	if len(imported.Essentials) != 1 || imported.Essentials[0].URL != "https://mail.google.com" {
		t.Fatalf("essentials = %+v", imported.Essentials)
	}
	if len(spaces[0].Loose) != 1 || spaces[0].Loose[0].URL != "https://news.ycombinator.com" {
		t.Fatalf("loose = %+v", spaces[0].Loose)
	}
	if len(spaces) != 1 || spaces[0].Name != "Work" || spaces[0].Icon != "💼" {
		t.Fatalf("spaces = %+v", spaces)
	}
	work := spaces[0]
	if len(work.Tabs) != 1 || work.Tabs[0].Title != "GitHub" || len(work.Folders) != 1 || work.Folders[0].Label != "Docs" || work.Folders[0].Tabs[0].Title != "Go" {
		t.Fatalf("work = %+v", work)
	}
}

func TestMatchRules(t *testing.T) {
	store := RuleStore{Rules: []Rule{
		{Name: "acme space", Scope: ScopeSpace, Space: "acme-space", Script: `text := import("text"); result = text.has_suffix(host, "example.com")`},
		{ID: "r2", Name: "acme", Scope: ScopeGroup, Space: "acme-space", Group: "platform", Script: `text := import("text"); result = text.has_suffix(host, "git.example.com")`},
		{Name: "docs", Scope: ScopeSection, Space: "acme-space", Group: "platform", Section: "Docs", Script: `text := import("text"); result = text.contains(path, "/docs")`},
	}}
	match, err := MatchRules(t.Context(), store, Page{URL: "https://git.example.com/platform/hooks"})
	if err != nil {
		t.Fatal(err)
	}
	if match.Space != "acme-space" || match.Group != "platform" || match.Section != "" || match.Rule != "acme" || match.ID != "r2" {
		t.Fatalf("match = %+v", match)
	}
	none, err := MatchRules(t.Context(), store, Page{URL: "https://example.org/"})
	if err != nil || none.Space != "" {
		t.Fatalf("none = %+v, %v", none, err)
	}
	if _, err := MatchRules(t.Context(), RuleStore{Rules: []Rule{{Name: "broken", Scope: ScopeSpace, Script: "result = "}}}, Page{URL: "https://a.b/"}); err == nil {
		t.Fatal("a broken rule must fail")
	}
}

func TestJourneySince(t *testing.T) {
	from, err := journeySince(Profile{JourneyStart: "06:30"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if from.Hour() != 6 || from.Minute() != 30 || from.After(time.Now()) {
		t.Fatalf("day start = %v", from)
	}
	picked, err := journeySince(Profile{}, "2026-10-26T09:00")
	if err != nil || picked.Day() != 26 || picked.Hour() != 9 {
		t.Fatalf("picked = %v, %v", picked, err)
	}
	if _, err := journeySince(Profile{}, "yesterday"); err == nil {
		t.Fatal("an unreadable time must be refused")
	}
}

func TestProjectSpace(t *testing.T) {
	ties := SpaceTies{Spaces: map[string]SpaceTie{
		"work":  {Folders: []string{"/home/u/Projects"}},
		"acme":  {Folders: []string{"/home/u/Projects/acme"}},
		"other": {Folders: []string{"/home/u/Projects-old"}},
	}}
	rules := RuleStore{Rules: []Rule{{Name: "acme email", Scope: ScopeSpace, Space: "acme", Script: `text := import("text"); result = text.has_suffix(email, "@example.com")`}}}
	cases := map[string]Project{
		"acme":  {Path: "/home/u/Projects/acme/platform"},
		"work":  {Path: "/home/u/Projects/work"},
		"other": {Path: "/home/u/Projects-old/x"},
	}
	for want, project := range cases {
		if got := projectSpace(t.Context(), project, ties, rules, GroupStore{}); got != want {
			t.Fatalf("%s went to %q, want %q", project.Path, got, want)
		}
	}
	if got := projectSpace(t.Context(), Project{Path: "/elsewhere/repo", Email: "me@example.com"}, ties, rules, GroupStore{}); got != "acme" {
		t.Fatalf("email rule placed it in %q", got)
	}
}

func TestGetSiteFacts(t *testing.T) {
	history := []Visit{{URL: "https://www.youtube.com/", Title: "YouTube", Visits: 2, LastVisit: "2026-10-27T23:14:15Z"}}
	spans := []FocusSpan{
		{Start: "2026-10-27T20:00:00Z", End: "2026-10-27T20:40:00Z", URL: "https://www.youtube.com/watch?v=a", Title: "Godot 4 in an hour"},
		{Start: "2026-10-27T21:00:00Z", End: "2026-10-27T21:10:00Z", URL: "http://localhost:5173/", Title: "Components", DevTools: true},
	}
	sites := GetSiteFacts(history, spans)
	tube := sites["youtube.com"]
	if tube == nil || tube.Visits != 2 || tube.Pages != 2 || tube.Minutes != 40 || tube.Top[0] != "Godot 4 in an hour" || tube.First != "2026-10-27T20:00:00Z" {
		t.Fatalf("youtube = %+v", tube)
	}
	if local := sites["localhost"]; local == nil || local.DevTools != 10 || local.Minutes != 10 {
		t.Fatalf("localhost = %+v", local)
	}
}

func TestGitCommits(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) {
		command := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		if out, err := command.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "a.txt")
	git("commit", "-q", "-m", "add a")
	commits := gitCommits(t.Context(), root, "t@example.com", "https://github.com/o/r", time.Now().Add(-time.Hour))
	if len(commits) != 1 || commits[0].Subject != "add a" || commits[0].Added != 2 || commits[0].Files != 1 || !strings.HasPrefix(commits[0].URL, "https://github.com/o/r/commit/") {
		t.Fatalf("commits = %+v", commits)
	}
	if other := gitCommits(t.Context(), root, "someone@else.no", "", time.Now().Add(-time.Hour)); len(other) != 0 {
		t.Fatalf("another author's commits = %+v", other)
	}
}

func TestRelatesTo(t *testing.T) {
	cases := map[string]bool{"example.com": true, "login.example.com": true, "git.example.com": true, "python.org": false, "olavexample.com": false, "no": false}
	for host, want := range cases {
		if got := relatesTo(host, "example.com"); got != want {
			t.Fatalf("relatesTo(%q) = %v, want %v", host, got, want)
		}
	}
	if normalDomain("https://www.Example.com/about") != "example.com" || normalDomain("example.com") != "example.com" {
		t.Fatal("domains are normalized to their host")
	}
}

func TestDiscardPages(t *testing.T) {
	pages := []sortCandidate{
		{ID: "1", Title: "Pull request #36", URL: "https://github.com/o/r/pull/36", Tab: true},
		{ID: "2", Title: "Pull requests", URL: "https://github.com/o/r/pulls", Tab: true},
		{ID: "3", Title: "o/r", URL: "https://github.com/o/r", Tab: true},
		{ID: "4", Title: "Pull request #36", URL: "https://www.github.com/o/r/pull/36#top", Tab: true},
		{ID: "5", Title: "Sign in to your account", URL: "https://login.microsoftonline.com/common/oauth2/authorize", Tab: true},
		{ID: "6", Title: "Portal", URL: "https://login.microsoftonline.com/portal/home", Tab: true},
		{ID: "7", Title: "Page not found", URL: "https://example.org/x", Tab: true},
		{ID: "8", Title: "Slack", URL: "https://app.slack.com/client/T1", Tab: true},
	}
	kept, discarded := discardPages(pages)
	ids := []string{}
	for _, page := range kept {
		ids = append(ids, page.ID)
	}
	if strings.Join(ids, ",") != "1,2,6,8" {
		t.Fatalf("kept %v, discarded %+v", ids, discarded)
	}
	reasons := map[string]string{}
	for _, entry := range discarded {
		reasons[entry.Tab] = entry.Reason
	}
	if reasons["4"] != "duplicate" || reasons["7"] != "error page" || !strings.HasPrefix(reasons["3"], "a step") || reasons["5"] != "a sign-in that led on" {
		t.Fatalf("reasons = %v", reasons)
	}
}

func TestPutGroupsDropsRepeatedEndpoints(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if sortKey("https://lcp.dugr.no/api/auth/login?cli_challenge=a&cli_state=b") != sortKey("https://lcp.dugr.no/api/auth/login?cli_challenge=c") {
		t.Fatal("a sign-in endpoint is one page whatever its query")
	}
	if sortKey("http://127.0.0.1:56373/callback?code=a") != sortKey("http://127.0.0.1:61281/callback?code=b") {
		t.Fatal("a loopback callback is one page whatever its port")
	}
	if sortKey("http://localhost:4200/") == sortKey("http://localhost:5173/") || sortKey("https://youtube.com/watch?v=a") == sortKey("https://youtube.com/watch?v=b") || sortKey("https://portal.azure.com/#@t/resource/a") == sortKey("https://portal.azure.com/#@t/resource/b") {
		t.Fatal("pages that differ are kept apart")
	}
	store := GroupStore{Groups: []Group{{ID: "g1", Title: "Samna", Space: "w", Sections: []GroupSection{
		{ID: "a", Label: "", Kind: KindSection, Pages: []GroupPage{
			{URL: "https://lcp.dugr.no/api/auth/login?cli_challenge=a", AddedAt: "2026-11-01T00:00:00Z"},
			{URL: "https://lcp.dugr.no/api/auth/login?cli_challenge=b", AddedAt: "2026-11-02T00:00:00Z"},
			{URL: "https://lcp.dugr.no/", AddedAt: "2026-11-01T00:00:00Z"},
		}},
		{ID: "b", Label: "Auth", Kind: KindSection, Pages: []GroupPage{
			{URL: "https://lcp.dugr.no/api/auth/login", Verified: true, AddedAt: "2026-10-01T00:00:00Z"},
			{URL: "https://lcp.dugr.no/?utm_source=x", AddedAt: "2026-11-03T00:00:00Z"},
		}},
	}}}, Spaces: []Space{}}
	if err := PutGroups(t.Context(), store); err != nil {
		t.Fatal(err)
	}
	got, err := GetGroups()
	if err != nil {
		t.Fatal(err)
	}
	sections := got.Groups[0].Sections
	if len(sections[0].Pages) != 0 || len(sections[1].Pages) != 2 {
		t.Fatalf("repeated endpoints kept: %+v", sections)
	}
	if !sections[1].Pages[0].Verified || sections[1].Pages[0].URL != "https://lcp.dugr.no/api/auth/login" || sections[1].Pages[1].URL != "https://lcp.dugr.no/?utm_source=x" {
		t.Fatalf("the verified page, then the newest, is kept in its own section: %+v", sections[1].Pages)
	}
}

func TestBuildPrefixes(t *testing.T) {
	if got := catalogPrefix("https://github.com/acme/widgets/pull/3"); got != "github.com/acme/widgets" {
		t.Fatalf("code host prefix = %q", got)
	}
	if got := catalogPrefix("https://www.app.tst.example.com/rooms"); got != "app.tst.example.com" {
		t.Fatalf("site prefix = %q", got)
	}
	cases := map[string]bool{
		"https://github.com/acme/widgets":             true,
		"https://github.com/acme/widgets/pull/3":      true,
		"https://github.com/acme/widgets-extra":       false,
		"https://auth.tst.example.com/login":          true,
		"https://example.org/github.com/acme/widgets": false,
	}
	for address, want := range cases {
		prefix := "github.com/acme/widgets"
		if strings.Contains(address, "example.com") {
			prefix = "tst.example.com"
		}
		if got := underPrefix(address, prefix); got != want {
			t.Fatalf("underPrefix(%q, %q) = %v", address, prefix, got)
		}
	}
}

func TestGroupUpdateSpace(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	store := GroupStore{
		Groups: []Group{{ID: "g1", Title: "one", Space: "w", SpaceID: "s1"}},
		Spaces: []Space{{ID: "s1", Name: "Space", Workspace: "w"}, {ID: "s2", Name: "Other", Workspace: "x"}},
	}
	if err := PutGroups(t.Context(), store); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) error {
		command := NewGroupCommand()
		command.SetArgs(append([]string{"update"}, args...))
		command.SetOut(io.Discard)
		command.SetErr(io.Discard)
		return command.Execute()
	}
	if err := run("g1", "--space", "Library"); err != nil {
		t.Fatal(err)
	}
	got, err := GetGroups()
	if err != nil {
		t.Fatal(err)
	}
	library := got.SpaceNamed("w", "Library")
	if library == nil || got.Groups[0].SpaceID != library.ID {
		t.Fatalf("group not moved into a new Library space: %+v", got)
	}
	if err := run("g1", "--space", "s2"); err != nil {
		t.Fatal(err)
	}
	if got, _ := GetGroups(); got.Groups[0].SpaceID == "s2" {
		t.Fatal("moved into a space of another workspace")
	}
	if err := run("g1", "--space", "s1"); err != nil {
		t.Fatal(err)
	}
	if got, _ := GetGroups(); got.Groups[0].SpaceID != "s1" {
		t.Fatalf("not moved back by id: %+v", got.Groups[0])
	}
}

func TestRuleUpdate(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := PutRules(t.Context(), RuleStore{Rules: []Rule{{ID: "r1", Name: "old", Scope: ScopeSpace, Space: "s", Script: "result = false"}}}); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) error {
		command := NewRuleCommand()
		command.SetArgs(append([]string{"update"}, args...))
		command.SetOut(io.Discard)
		command.SetErr(io.Discard)
		return command.Execute()
	}
	if err := run("r1", "--name", "new", "--script", `result = host == "a.b"`); err != nil {
		t.Fatal(err)
	}
	store, err := GetRules()
	if err != nil || store.Rules[0].Name != "new" || store.Rules[0].Script != `result = host == "a.b"` {
		t.Fatalf("rules = %+v, %v", store, err)
	}
	if err := run("r1"); err == nil {
		t.Fatal("an update with nothing to change must fail")
	}
	if err := run("missing", "--name", "x"); err == nil {
		t.Fatal("an unknown rule must fail")
	}
	if err := run("r1", "--script", "result = "); err == nil {
		t.Fatal("a broken script must fail")
	}
}

func TestLiveCommands(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	run := func(args ...string) (string, error) {
		var out strings.Builder
		command := NewLiveCommand()
		command.SetArgs(append(args, "--json"))
		AddFlags(command)
		command.SetOut(&out)
		command.SetErr(io.Discard)
		err := command.Execute()
		return out.String(), err
	}
	page := "https://mail.example.test/inbox"
	if _, err := run("create", page, "--every", "15"); err != nil {
		t.Fatal(err)
	}
	if _, err := run("create", page); cli.ExitCode(err) != cli.ExitRejected {
		t.Fatalf("a second create must be rejected, got %v", err)
	}
	if _, err := run("create", "about:blank"); cli.ExitCode(err) != cli.ExitRejected {
		t.Fatalf("a page that is not http must be rejected, got %v", err)
	}
	store, err := GetLive()
	if err != nil || len(store.Items) != 1 || store.Items[0].Source != LiveTitle || store.Items[0].Every != 15 || store.Items[0].SyncedAt == "" {
		t.Fatalf("live = %+v, %v", store, err)
	}
	if _, err := run("update", page); cli.ExitCode(err) != cli.ExitRejected {
		t.Fatalf("an update with nothing to change must be rejected, got %v", err)
	}
	if _, err := run("update", page, "--every", "0"); err != nil {
		t.Fatal(err)
	}
	out, err := run("get", page)
	if err != nil || !strings.Contains(out, `"every": 0`) || !strings.Contains(out, `"source": "title"`) {
		t.Fatalf("get = %s, %v", out, err)
	}
	if _, err := run("delete", "https://other.example.test"); cli.ExitCode(err) != cli.ExitRejected {
		t.Fatalf("deleting an unknown item must be rejected, got %v", err)
	}
	if _, err := run("delete", page); err != nil {
		t.Fatal(err)
	}
	if store, _ := GetLive(); len(store.Items) != 0 {
		t.Fatalf("not deleted: %+v", store)
	}
	if getLiveSource("https://github.com/SlyOtis/quillborne") != LiveGitHub || getLiveSource("https://github.com/SlyOtis/quillborne/pulls") != LiveTitle {
		t.Fatal("only a repository page reads from GitHub")
	}
}

func TestRemoteCommands(t *testing.T) {
	home, err := os.MkdirTemp("/tmp", "slyb")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(home) })
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, ".slyb"), 0o755); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("unix", filepath.Join(home, ".slyb", "browser.sock"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	methods := make(chan string, 8)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			var call request
			_ = json.NewDecoder(conn).Decode(&call)
			methods <- call.Method
			_, _ = conn.Write([]byte(`{"result":{"available":true,"host":"127.0.0.1","port":9222,"session":false,"started":"runtime"}}`))
			conn.Close()
		}
	}()
	command := NewRemoteCommand()
	for name, want := range map[string]string{"get": "read", "create": "write", "serve": cli.AccessNone, "delete": "destructive"} {
		leaf, _, err := command.Find([]string{name})
		if err != nil || cli.Access(leaf) != want {
			t.Fatalf("remote %s access = %q, want %q (%v)", name, cli.Access(leaf), want, err)
		}
	}
	for name, method := range map[string]string{"get": "remote.get", "create": "remote.create", "delete": "remote.delete"} {
		var out strings.Builder
		command := NewRemoteCommand()
		command.SetArgs([]string{name, "--json"})
		AddFlags(command)
		command.SetOut(&out)
		command.SetErr(io.Discard)
		if err := command.Execute(); err != nil {
			t.Fatal(err)
		}
		if got := <-methods; got != method {
			t.Fatalf("remote %s called %s, want %s", name, got, method)
		}
		if !strings.Contains(out.String(), `"port": 9222`) || !strings.Contains(out.String(), `"host": "127.0.0.1"`) {
			t.Fatalf("remote %s printed %s", name, out.String())
		}
	}
	var out strings.Builder
	command = NewRemoteCommand()
	command.SetArgs([]string{"create", "extra"})
	command.SetOut(&out)
	command.SetErr(io.Discard)
	if cli.ExitCode(command.Execute()) == cli.ExitOK {
		t.Fatal("create takes no argument")
	}
}

func TestActionCommands(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	run := func(args ...string) (string, error) {
		var out strings.Builder
		command := NewActionCommand()
		command.SetArgs(append(args, "--json"))
		AddFlags(command)
		command.SetOut(&out)
		command.SetErr(io.Discard)
		err := command.Execute()
		return out.String(), err
	}
	read := func(out string, into any) {
		t.Helper()
		if err := json.Unmarshal([]byte(out), into); err != nil {
			t.Fatalf("%v in %s", err, out)
		}
	}
	out, err := run("create", "Board", "--workspace", "w1", "--trigger", "page.loaded")
	if err != nil {
		t.Fatal(err)
	}
	made := Action{}
	read(out, &made)
	if made.Scope.Kind != ScopeWorkspace || made.Scope.ID != "w1" || len(made.Nodes) != 1 || made.Nodes[0].Node != NodeTrigger {
		t.Fatalf("made = %+v", made)
	}
	if _, err := run("create", "Both", "--workspace", "w1", "--group", "g1"); cli.ExitCode(err) != cli.ExitRejected {
		t.Fatalf("two scopes must be rejected, got %v", err)
	}
	if _, err := run("node", "create", made.ID, "--kind", "condition", "--code", "return ="); cli.ExitCode(err) != cli.ExitRejected {
		t.Fatalf("code that does not compile must be rejected, got %v", err)
	}
	if _, err := run("node", "create", made.ID, "--node", "missing"); cli.ExitCode(err) != cli.ExitRejected {
		t.Fatalf("an unknown catalogue node must be rejected, got %v", err)
	}
	out, err = run("node", "create", made.ID, "--kind", "condition", "--name", "Is a board", "--code", `return text.contains(data.path, "/board")`)
	if err != nil {
		t.Fatal(err)
	}
	board := ActionNode{}
	read(out, &board)
	out, err = run("node", "create", made.ID, "--node", NodeEventEmit, "--input", `{"name":"board.seen"}`)
	if err != nil {
		t.Fatal(err)
	}
	emits := ActionNode{}
	read(out, &emits)
	if _, err := run("link", "create", made.ID, made.Nodes[0].ID, board.ID); err != nil {
		t.Fatal(err)
	}
	out, err = run("link", "create", made.ID, board.ID, emits.ID)
	if err != nil {
		t.Fatal(err)
	}
	link := ActionLink{}
	read(out, &link)
	if link.Type != "true" {
		t.Fatalf("a link out of a condition is true by default, got %q", link.Type)
	}
	if _, err := run("link", "create", made.ID, emits.ID, board.ID, "--type", "object"); cli.ExitCode(err) != cli.ExitRejected {
		t.Fatalf("a link that closes a cycle must be rejected, got %v", err)
	}
	out, err = run("create", "Heard", "--trigger", "board.seen")
	if err != nil {
		t.Fatal(err)
	}
	heard := Action{}
	read(out, &heard)
	out, err = run("node", "create", heard.ID, "--kind", "transformer", "--code", `return data.url`)
	if err != nil {
		t.Fatal(err)
	}
	said := ActionNode{}
	read(out, &said)
	if _, err := run("link", "create", heard.ID, heard.Nodes[0].ID, said.ID); err != nil {
		t.Fatal(err)
	}
	out, err = run("run", "page.loaded", "--data", `{"url":"https://a.example.test/board/7","workspace":"w1"}`)
	if err != nil {
		t.Fatal(err)
	}
	result := TriggerResult{}
	read(out, &result)
	if len(result.Runs) != 2 || result.Runs[0].Status != RunSucceeded || result.Runs[1].Action != heard.ID || len(result.Effects) != 1 || result.Effects[0]["kind"] != EffectEmit {
		t.Fatalf("result = %s", out)
	}
	if result.Runs[1].Nodes[0].Result == nil && result.Runs[1].Nodes[1].Result == nil {
		t.Fatalf("the emitted event carried no data: %s", out)
	}
	out, _ = run("run", "page.loaded", "--data", `{"url":"https://a.example.test/other","workspace":"w1"}`)
	read(out, &result)
	if len(result.Runs) != 1 || len(result.Effects) != 0 {
		t.Fatalf("a page that is no board must not emit: %s", out)
	}
	out, _ = run("run", "page.loaded", "--data", `{"url":"https://a.example.test/board/7","workspace":"w2"}`)
	read(out, &result)
	if len(result.Runs) != 0 {
		t.Fatalf("an action of another workspace must not run: %s", out)
	}
	out, _ = run("run", "page.loaded", "--dry", "--data", `{"url":"https://a.example.test/board/7","workspace":"w1"}`)
	read(out, &result)
	if len(result.Runs) != 1 || len(result.Effects) != 0 {
		t.Fatalf("a dry run must carry out no effect: %s", out)
	}
	if runs, _ := GetActionRuns(made.ID); len(runs) != 2 {
		t.Fatalf("two runs are recorded, a dry run is not: %d", len(runs))
	}
	if _, err := run("update", made.ID, "--status", "paused"); err != nil {
		t.Fatal(err)
	}
	out, _ = run("run", "page.loaded", "--data", `{"url":"https://a.example.test/board/7","workspace":"w1"}`)
	read(out, &result)
	if len(result.Runs) != 0 {
		t.Fatalf("a paused action must not run: %s", out)
	}
	if _, err := run("node", "delete", made.ID, board.ID); err != nil {
		t.Fatal(err)
	}
	if left, _ := GetAction(made.ID); len(left.Nodes) != 2 || len(left.Links) != 0 || len(left.Problems) == 0 {
		t.Fatalf("left = %+v", left)
	}
	if _, err := run("delete", made.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := run("get", made.ID); cli.ExitCode(err) != cli.ExitRejected {
		t.Fatalf("a deleted action must be gone, got %v", err)
	}
}

func TestActionImport(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	rules := RuleStore{Rules: []Rule{
		{ID: "r1", Name: "acme", Scope: ScopeSpace, Space: "w1", Script: `text := import("text"); result = text.has_suffix(host, "example.test")`, CreatedAt: "2026-01-01T00:00:00Z"},
		{ID: "r2", Name: "git", Scope: ScopeGroup, Space: "w1", Group: "g1", Script: "text := import(\"text\")\nresult = host == \"git.example.test\"", CreatedAt: "2026-01-02T00:00:00Z"},
	}}
	if err := writeJSONFile(filepath.Join(home, ".slyb", "rules.json"), rules); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(filepath.Join(home, ".slyb", "groups.json"), GroupStore{Groups: []Group{{ID: "g1", Title: "Git", Space: "w1", SpaceID: "s1", Sections: []GroupSection{}}}, Spaces: []Space{{ID: "s1", Name: "Work", Workspace: "w1"}}}); err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(filepath.Join(home, ".slyb", "live.json"), LiveStore{Items: []LiveItem{{URL: "https://mail.example.test/inbox", Source: LiveTitle, Every: 5}}}); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := PostActionImport(); err != nil {
			t.Fatal(err)
		}
	}
	actions, err := GetActions()
	if err != nil || len(actions) != 4 {
		t.Fatalf("two rules, one live item and the loose action make four actions, got %d, %v", len(actions), err)
	}
	for _, action := range actions {
		if len(action.Problems) != 0 {
			t.Fatalf("%s has problems: %v", action.Name, action.Problems)
		}
	}
	stored, err := GetRules()
	if err != nil || len(stored.Rules) != 2 || stored.Rules[1].ID != "r2" || stored.Rules[1].Space != "w1" || stored.Rules[1].Group != "g1" || stored.Rules[1].Script != `result = host == "git.example.test"` {
		t.Fatalf("rules = %+v, %v", stored, err)
	}
	result, err := PostTrigger(t.Context(), TriggerCall{Trigger: TriggerPageOutside, Data: map[string]any{"url": "https://git.example.test/platform", "title": "Platform"}})
	if err != nil || len(result.Effects) != 2 || result.Effects[0]["group"] != "g1" || result.Effects[0]["space"] != "w1" || result.Effects[1]["scope"] != ScopeSpace {
		t.Fatalf("the group rule places first, then the workspace rule: %+v, %v", result.Effects, err)
	}
	match, err := MatchRules(t.Context(), stored, Page{URL: "https://git.example.test/platform"})
	if err != nil || match.ID != "r2" || match.Group != "g1" {
		t.Fatalf("match = %+v, %v", match, err)
	}
	organized, err := PostTrigger(t.Context(), TriggerCall{Trigger: TriggerOrganizeDone, Data: map[string]any{"workspace": "w1", "unplaced": []any{
		map[string]any{"url": "https://www.reddit.com/r/a", "title": "A"},
		map[string]any{"url": "https://www.reddit.com/r/b", "title": "B"},
		map[string]any{"url": "https://clay.global/", "title": "Clay"},
	}}})
	if err != nil || len(organized.Runs) != 1 || organized.Runs[0].Status != RunSucceeded {
		t.Fatalf("organized = %+v, %v", organized, err)
	}
	groups, _ := GetGroups()
	loose := groups.SpaceNamed("w1", "Loose")
	if loose == nil {
		t.Fatal("the Loose space was not made")
	}
	titles := map[string]int{}
	for _, group := range groups.Groups {
		if group.SpaceID == loose.ID {
			titles[group.Title] = len(group.Sections[0].Pages)
		}
	}
	if titles["Reddit"] != 2 || titles["Clay"] != 1 || len(titles) != 2 {
		t.Fatalf("loose groups = %v", titles)
	}
	nothing, err := PostTrigger(t.Context(), TriggerCall{Trigger: TriggerOrganizeDone, Data: map[string]any{"workspace": "w1", "unplaced": []any{}}})
	if err != nil || len(nothing.Effects) != 0 {
		t.Fatalf("nothing left makes no group: %+v, %v", nothing, err)
	}
	timed, err := PostTrigger(t.Context(), TriggerCall{Trigger: TriggerInterval})
	if err != nil || len(timed.Runs) != 0 {
		t.Fatalf("a title item never runs on the interval: %+v, %v", timed, err)
	}
}

func TestInstallHash(t *testing.T) {
	if got := installHash("/Applications/Zen.app"); got != "6ED35B3CA1B5D3AF" {
		t.Fatalf("installHash = %s", got)
	}
}

func TestPutBrowserProfile(t *testing.T) {
	zen := t.TempDir()
	ini := "[General]\nStartWithLastProfile=1\n\n[Profile0]\nName=Default\nIsRelative=1\nPath=Profiles/a.Default\n\n[Install6ED35B3CA1B5D3AF]\nDefault=Profiles/a.Default\nLocked=1\n\n"
	if err := os.WriteFile(filepath.Join(zen, "profiles.ini"), []byte(ini), 0o644); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := PutBrowserProfile(zen, filepath.Join(zen, "Profiles", "a.Default"), browserPath); err != nil {
			t.Fatal(err)
		}
	}
	hash := installHash(browserPath)
	profiles, _ := os.ReadFile(filepath.Join(zen, "profiles.ini"))
	want := ini + "[Install" + hash + "]\nDefault=Profiles/a.Default\nLocked=1\n\n"
	if string(profiles) != want {
		t.Fatalf("profiles.ini = %q, want %q", profiles, want)
	}
	installs, _ := os.ReadFile(filepath.Join(zen, "installs.ini"))
	if string(installs) != "["+hash+"]\nDefault=Profiles/a.Default\nLocked=1\n\n" {
		t.Fatalf("installs.ini = %q", installs)
	}
	found, err := GetProfile(zen)
	if err != nil || found != filepath.Join(zen, "Profiles", "a.Default") {
		t.Fatalf("GetProfile = %q, %v", found, err)
	}
}

func TestPostRaycastAndLaunchers(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	raycast, err := PostRaycast(slybrowser.Assets)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"slyb-search.sh", "slyb-open-tab.sh", "slyb-close-tab.sh", "slyb-lookup-tab.sh", "slyb-workspace.sh", "slyb-space.sh", "slyb-group.sh", "slyb-organize.sh"} {
		info, err := os.Stat(filepath.Join(raycast, name))
		if err != nil || info.Mode().Perm()&0o100 == 0 {
			t.Fatalf("%s is not an executable script: %v", name, err)
		}
	}
	for _, name := range []string{"lib/slyb.sh", "slyb.png"} {
		if _, err := os.Stat(filepath.Join(raycast, name)); err != nil {
			t.Fatal(err)
		}
	}
	root := filepath.Join(home, "Applications", browserName)
	launchers, err := PostLaunchers(slybrowser.Assets, raycast, root)
	if err != nil || len(launchers) != 8 {
		t.Fatalf("launchers = %v, %v", launchers, err)
	}
	bundle := filepath.Join(root, "Slyb Open Tab.app")
	run, err := os.ReadFile(filepath.Join(bundle, "Contents", "MacOS", "run"))
	if err != nil || string(run) != "#!/bin/bash\nSLYB_LAUNCHER=1 exec \""+filepath.Join(raycast, "slyb-open-tab.sh")+"\"\n" {
		t.Fatalf("run = %q, %v", run, err)
	}
	plist, _ := os.ReadFile(filepath.Join(bundle, "Contents", "Info.plist"))
	if !strings.Contains(string(plist), "<string>no.slytech.slyb.slyb-open-tab</string>") || !strings.Contains(string(plist), "<string>Slyb Open Tab</string>") {
		t.Fatalf("Info.plist = %s", plist)
	}
	if _, err := os.Stat(filepath.Join(bundle, "Contents", "Resources", "slyb.icns")); err != nil {
		t.Fatal(err)
	}
}

func TestSkillTree(t *testing.T) {
	var out strings.Builder
	command := cli.SkillTreeCommand("slyb", slybrowser.SkillTree)
	command.SetArgs([]string{"get"})
	command.SetOut(&out)
	command.SetErr(io.Discard)
	if err := command.Execute(); err != nil || out.String() != slybrowser.Skill {
		t.Fatalf("skill get printed %d bytes, want the bundled SKILL.md (%v)", out.Len(), err)
	}
	command = cli.SkillTreeCommand("slyb", slybrowser.SkillTree)
	command.SetArgs([]string{"get", "missing.md"})
	command.SetOut(io.Discard)
	command.SetErr(io.Discard)
	if cli.ExitCode(command.Execute()) != cli.ExitRejected {
		t.Fatal("skill get of a missing file is not rejected")
	}
}

func TestBrowserCommands(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	command := NewBrowserCommand(slybrowser.Assets)
	for name, want := range map[string]string{"get": "read", "update": cli.AccessNone} {
		leaf, _, err := command.Find([]string{name})
		if err != nil || cli.Access(leaf) != want {
			t.Fatalf("browser %s access = %q, want %q (%v)", name, cli.Access(leaf), want, err)
		}
	}
	update, _, _ := command.Find([]string{"update"})
	if update.Flags().Lookup("force") == nil {
		t.Fatal("browser update has no --force")
	}
	var out strings.Builder
	command.SetArgs([]string{"get", "--json"})
	AddFlags(command)
	command.SetOut(&out)
	command.SetErr(io.Discard)
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"name": "Slyb"`, `"path": "/Applications/Slyb.app"`, `"bundle": "no.slytech.slyb"`, `"staged": ""`} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("browser get printed %s, want %s", out.String(), want)
		}
	}
	command = NewBrowserCommand(slybrowser.Assets)
	command.SetArgs([]string{"update", "extra"})
	command.SetOut(io.Discard)
	command.SetErr(io.Discard)
	if cli.ExitCode(command.Execute()) == cli.ExitOK {
		t.Fatal("update takes no argument")
	}
}

func TestBrandText(t *testing.T) {
	got := brandText("-brand-short-name = Zen\n-brand-full-name = Zen Browser\n-vendor-short-name = Zen OSS Team\nzen-mods-title = Zen Mods\nzen-url = https://zen-browser.app\n")
	want := "-brand-short-name = Slyb\n-brand-full-name = Slyb\n-vendor-short-name = Zen OSS Team\nzen-mods-title = Slyb Mods\nzen-url = https://zen-browser.app\n"
	if got != want {
		t.Fatalf("brandText = %q, want %q", got, want)
	}
}

func TestPalette(t *testing.T) {
	spec := `{"title":"Go to","rows":[` +
		`{"id":"t1","title":"Example Domain","subtitle":"example.com","section":"Open tabs"},` +
		`{"id":"t2","title":"Pull requests","subtitle":"github.com/acme","section":"Open tabs"},` +
		`{"id":"g1","title":"Design references","section":"Groups"}],` +
		`"actions":[{"id":"open","label":"Open","key":"return"},{"id":"close","label":"Close tab","key":"cmd+delete"}],` +
		`"typed":{"id":"typed","title":"Open %@"}}`
	cases := []struct {
		script, id, action, query string
		exit                      int
	}{
		{"return", "t1", "open", "", 0},
		{"down,down,return", "g1", "open", "", 0},
		{"down,up,up,return", "t1", "open", "", 0},
		{"cmd+2", "t2", "open", "", 0},
		{"type:des,return", "g1", "open", "des", 0},
		{"type:github,return", "t2", "open", "github", 0},
		{"type:pull,cmd+delete", "t2", "close", "pull", 0},
		{"type:xyzzy,return", "typed", "open", "xyzzy", 0},
		{"type:des,down,return", "typed", "open", "des", 0},
		{"esc", "", "", "", 1},
	}
	for _, test := range cases {
		command := exec.Command(filepath.Join("..", "..", "raycast", "bin", "slyb-palette"))
		command.Stdin = strings.NewReader(spec)
		command.Env = append(os.Environ(), "SLYB_PALETTE_SCRIPT="+test.script)
		out, err := command.Output()
		code := 0
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatalf("the palette did not run, build it with just palette: %v", err)
		}
		if code != test.exit {
			t.Fatalf("%s exited %d, want %d", test.script, code, test.exit)
		}
		if test.exit != 0 {
			continue
		}
		var chosen struct{ ID, Action, Query string }
		if err := json.Unmarshal(out, &chosen); err != nil {
			t.Fatalf("%s printed %q: %v", test.script, out, err)
		}
		if chosen.ID != test.id || chosen.Action != test.action || chosen.Query != test.query {
			t.Fatalf("%s chose %+v, want %s %s %q", test.script, chosen, test.id, test.action, test.query)
		}
	}
}

func TestCreditText(t *testing.T) {
	got := creditText("community-exp = kept\ncommunity-2 = { -brand-short-name } is designed by someone\nhelpus = kept\n")
	if got != "community-exp = kept\n"+creditLine+"\nhelpus = kept\n" {
		t.Fatalf("creditText = %q", got)
	}
	for _, name := range []string{"community-mozillaLink", "community-creditsLink", "Firefox", "Gecko", "Zen Browser", "-vendor-short-name"} {
		if !strings.Contains(creditLine, name) {
			t.Fatalf("the credit line lost %s", name)
		}
	}
}

func TestSortedCarriesMovedGroups(t *testing.T) {
	raw, err := json.Marshal(Sorted{Moved: []string{}, Removed: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"moved_groups":[]`) || !strings.Contains(string(raw), `"removed_spaces":[]`) {
		t.Fatalf("sorted = %s", raw)
	}
	var schema struct {
		Required []string `json:"required"`
	}
	if err := json.Unmarshal([]byte(sortSchema), &schema); err != nil {
		t.Fatal(err)
	}
	if strings.Join(schema.Required, ",") != "placements,renames,moves" {
		t.Fatalf("required = %v", schema.Required)
	}
	if !strings.Contains(sidebarLevels, "never names a space") {
		t.Fatalf("levels = %s", sidebarLevels)
	}
}

func TestDownloadCommands(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/clip.mp4" {
			w.Header().Set("Content-Type", "video/mp4")
			w.Write([]byte("video"))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<html></html>"))
	}))
	defer server.Close()
	folder := t.TempDir()
	run := func(args ...string) (string, error) {
		var out strings.Builder
		command := NewDownloadCommand()
		command.SetArgs(append(args, "--json"))
		AddFlags(command)
		command.SetOut(&out)
		command.SetErr(io.Discard)
		err := command.Execute()
		return out.String(), err
	}
	for _, name := range []string{"clip.mp4", "clip-1.mp4"} {
		out, err := run("create", server.URL+"/clip.mp4?s=1", "--out", folder)
		if err != nil {
			t.Fatal(err)
		}
		var made Download
		if err := json.Unmarshal([]byte(out), &made); err != nil {
			t.Fatalf("%v in %s", err, out)
		}
		if made.Path != filepath.Join(folder, name) || made.Source != DownloadDirect || made.Bytes != 5 || made.Title != strings.TrimSuffix(name, ".mp4") {
			t.Fatalf("download = %+v", made)
		}
	}
	if _, err := run("create", server.URL+"/watch", "--out", folder); cli.ExitCode(err) != cli.ExitRefused {
		t.Fatalf("a page without yt-dlp must be refused, got %v", err)
	}
	if _, err := run("create", "about:blank", "--out", folder); cli.ExitCode(err) != cli.ExitRejected {
		t.Fatalf("an address that is not http must be rejected, got %v", err)
	}
}

func TestActionWatch(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	run := func(args ...string) (string, error) {
		var out strings.Builder
		command := NewActionCommand()
		command.SetArgs(append(args, "--json"))
		AddFlags(command)
		command.SetOut(&out)
		command.SetErr(io.Discard)
		err := command.Execute()
		return out.String(), err
	}
	page := "https://git.example.test/pulls/review-requested"
	if _, err := run("create", "Reviews", "--watch", page); cli.ExitCode(err) != cli.ExitRejected {
		t.Fatalf("--watch without --workspace must be rejected, got %v", err)
	}
	if _, err := run("create", "Reviews", "--watch", "about:blank", "--workspace", "w1"); cli.ExitCode(err) != cli.ExitRejected {
		t.Fatalf("a page that is not http must be rejected, got %v", err)
	}
	if _, err := run("create", "Reviews", "--watch", page, "--workspace", "w1"); err == nil {
		t.Fatal("a page cannot be read while the browser is not running")
	}
	if key := watchKey(page + "?q=is:open"); key != "page.git.example.test.pulls.review-requested.q.is.open" {
		t.Fatalf("key = %s", key)
	}
	if pageMoved(page, page+"/?page=2") || pageMoved(page, "https://git.example.test/pulls/reviews") {
		t.Fatal("a page that stays on its site with no way back in the address has not moved")
	}
	if !pageMoved(page, "https://git.example.test/login?return_to=https%3A%2F%2Fgit.example.test%2Fpulls%2Freview-requested") || !pageMoved(page, "https://login.example.test/") {
		t.Fatal("a sign in page is another page")
	}
	out, err := run("create", "Reviews", "--workspace", "w1", "--trigger", "interval")
	if err != nil {
		t.Fatal(err)
	}
	made := Action{}
	if err := json.Unmarshal([]byte(out), &made); err != nil {
		t.Fatalf("%v in %s", err, out)
	}
	ids := []string{made.Nodes[0].ID}
	for _, args := range [][]string{
		{"--kind", "transformer", "--code", `return data.items`},
		{"--node", NodeAttention, "--input", `{"title":"Reviews"}`},
		{"--node", NodeBadge},
	} {
		out, err := run(append([]string{"node", "create", made.ID}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		placed := ActionNode{}
		if err := json.Unmarshal([]byte(out), &placed); err != nil {
			t.Fatalf("%v in %s", err, out)
		}
		if _, err := run("link", "create", made.ID, ids[len(ids)-1], placed.ID); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, placed.ID)
	}
	pull := func(number string) string { return "https://git.example.test/acme/platform/pull/" + number }
	send := func(items string) TriggerResult {
		t.Helper()
		out, err := run("run", "interval", "--action", made.ID, "--data", `{"items":`+items+`}`)
		result := TriggerResult{}
		if err != nil || json.Unmarshal([]byte(out), &result) != nil || len(result.Runs) != 1 || result.Runs[0].Status != RunSucceeded {
			t.Fatalf("run = %s, %v", out, err)
		}
		return result
	}
	pages := func() []GroupPage {
		t.Helper()
		store, err := GetGroups()
		if err != nil || len(store.Groups) != 1 || store.Groups[0].Title != "Reviews" || store.SpaceOf(store.Groups[0].SpaceID).Name != SpaceAttention {
			t.Fatalf("groups = %+v, %v", store, err)
		}
		return store.Groups[0].Sections[0].Pages
	}
	badge := func() int {
		store, _ := GetLive()
		return store.Badges["w1"][made.ID]
	}
	result := send(`[{"url":"` + pull("1") + `","title":"One"},{"url":"` + pull("2") + `","title":"Two"}]`)
	if len(result.Effects) != 2 || result.Effects[0]["kind"] != EffectAttention || result.Effects[1]["kind"] != EffectBadge || badge() != 2 {
		t.Fatalf("effects = %+v, badge %d", result.Effects, badge())
	}
	send(`[{"url":"` + pull("3") + `","title":"Three"},{"url":"` + pull("2") + `","title":"Two","seen":true}]`)
	listed := pages()
	if len(listed) != 3 || listed[0].URL != pull("3") || listed[1].URL != pull("2") || listed[1].SeenAt == "" || listed[2].URL != pull("1") || listed[2].HandledAt == "" || badge() != 1 {
		t.Fatalf("pages = %+v, badge %d", listed, badge())
	}
	send(`[{"url":"` + pull("1") + `","title":"One"}]`)
	listed = pages()
	if len(listed) != 3 || listed[0].URL != pull("1") || listed[0].HandledAt != "" || listed[1].HandledAt == "" || listed[2].HandledAt == "" || badge() != 1 {
		t.Fatalf("an item that comes back waits again: %+v, badge %d", listed, badge())
	}
}

func TestWatchRows(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	pull := map[string]any{"url": "https://git.example.test/acme/platform/pull/1", "title": "One"}
	if !rowsFormed(nil) || !rowsFormed([]map[string]any{pull}) {
		t.Fatal("no rows and whole rows are formed")
	}
	if rowsFormed([]map[string]any{{"url": "", "title": "One"}}) || rowsFormed([]map[string]any{{"url": "javascript:void(0)", "title": "One"}}) || rowsFormed([]map[string]any{pull, {"url": "", "title": ""}, {"url": "", "title": ""}}) {
		t.Fatal("rows without a link or a title are not formed")
	}
	written := watchSelectors{Row: `li[data-id]`, URL: `a[data-testid="title"]@href`, Title: "a"}
	if err := checkNodeCode("transformer", written.code()); err != nil {
		t.Fatal(err)
	}
	action := Action{ID: "a1", Name: "Reviews", Status: ActionActive, Nodes: []ActionNode{{ID: "6f1c0b1e-8a55-4a3e-9d0b-2f4f6f0c9a11", Node: NodeTrigger, Name: "On an interval", Input: map[string]any{"trigger": TriggerInterval}}}}
	root, _ := actionsDir()
	if err := putActionFiles(root, action); err != nil {
		t.Fatal(err)
	}
	host := &actionHost{action: action}
	if err := host.putNodeAttention(&host.action.Nodes[0], "the selectors read no item"); err != nil {
		t.Fatal(err)
	}
	flagged, err := GetAction("a1")
	if err != nil || flagged.Nodes[0].Attention == "" || len(flagged.Problems) == 0 || !strings.Contains(flagged.Problems[0], "needs attention") {
		t.Fatalf("flagged = %+v, %v", flagged, err)
	}
	if err := host.putNodeAttention(&host.action.Nodes[0], ""); err != nil {
		t.Fatal(err)
	}
	if cleared, _ := GetAction("a1"); cleared.Nodes[0].Attention != "" {
		t.Fatalf("cleared = %+v", cleared)
	}
}

func TestPutAttention(t *testing.T) {
	store := GroupStore{Groups: []Group{}, Spaces: []Space{{ID: "s1", Name: "Work", Workspace: "w1"}}}
	pull := func(repo, number string) string { return "https://git.example.test/acme/" + repo + "/pull/" + number }
	_, waiting, unseen := store.PutAttention("w1", "Reviews", []AttentionItem{
		{URL: pull("api", "1"), Title: "One", Section: "api"},
		{URL: pull("web", "2"), Title: "Two", Section: "web"},
		{URL: pull("api", "3"), Title: "Three", Section: "api"},
	})
	reviews := store.Groups[0]
	if waiting != 3 || unseen != 3 || len(reviews.Sections) != 2 || reviews.Sections[0].Label != "api" || len(reviews.Sections[0].Pages) != 2 || reviews.Sections[1].Label != "web" {
		t.Fatalf("reviews = %+v", reviews)
	}
	if store.DefaultSpace("w1").ID != "s1" {
		t.Fatal("the Attention space must not become the workspace's first space")
	}
	_, waiting, _ = store.PutAttention("w1", "Notifications", []AttentionItem{
		{URL: pull("api", "1") + "?notification_referrer_id=n1#issuecomment-9", Title: "One", Section: "api"},
		{URL: pull("docs", "7"), Title: "Seven", Section: "docs"},
		{URL: pull("docs", "7") + "#discussion", Title: "Seven", Section: "docs"},
	})
	if notes := store.Groups[1]; waiting != 1 || len(notes.Sections) != 1 || notes.Sections[0].Label != "docs" || len(notes.Sections[0].Pages) != 1 {
		t.Fatalf("an item another Attention group lists must not be listed twice: %+v", notes)
	}
	api := reviews.Sections[0].ID
	_, waiting, _ = store.PutAttention("w1", "Reviews", []AttentionItem{{URL: pull("web", "2"), Title: "Two", Section: "web"}})
	reviews = store.Groups[0]
	if waiting != 1 || reviews.Sections[0].Label != "web" || reviews.Sections[1].Label != "api" || reviews.Sections[1].ID != api || reviews.Sections[1].Pages[0].HandledAt == "" {
		t.Fatalf("a section with nothing waiting goes last and keeps its id: %+v", reviews)
	}
	store.PutAttention("w1", "Reviews", []AttentionItem{
		{URL: pull("api", "3"), Title: "Three", Section: "api"},
		{URL: pull("web", "2"), Title: "Two", Section: "web"},
		{URL: pull("api", "1"), Title: "One", Section: "api"},
	})
	store.PutAttention("w1", "Reviews", []AttentionItem{
		{URL: pull("api", "1"), Title: "One", Section: "api"},
		{URL: pull("api", "4"), Title: "Four", Section: "api"},
		{URL: pull("api", "3"), Title: "Three", Section: "api"},
		{URL: pull("web", "2"), Title: "Two", Section: "web"},
	})
	reviews = store.Groups[0]
	if pages := reviews.Sections[1].Pages; reviews.Sections[0].Label != "web" || len(pages) != 3 || pages[0].Title != "Four" || pages[1].Title != "One" || pages[2].Title != "Three" {
		t.Fatalf("sections and pages keep the order they have, new items first: %+v", reviews)
	}
}

func TestPutAttentionEarlierGroupKeeps(t *testing.T) {
	store := GroupStore{Groups: []Group{}, Spaces: []Space{}}
	pull := "https://git.example.test/acme/api/pull/1"
	store.PutAttention("w1", "Reviews", nil)
	store.PutAttention("w1", "Notifications", []AttentionItem{{URL: pull + "?notification_referrer_id=n1", Title: "One", Section: "api"}})
	_, waiting, _ := store.PutAttention("w1", "Reviews", []AttentionItem{{URL: pull, Title: "One", Section: "api"}})
	if waiting != 1 {
		t.Fatalf("the earlier group lists an item a later group holds, got %d", waiting)
	}
	_, waiting, _ = store.PutAttention("w1", "Notifications", []AttentionItem{{URL: pull + "?notification_referrer_id=n1", Title: "One", Section: "api"}})
	if waiting != 0 || len(store.Groups[1].Sections) != 0 {
		t.Fatalf("the later group lets it go without history: %+v", store.Groups[1])
	}
}

func TestWatchLearned(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := putCatalogueNode(CatalogueNode{Key: watchKey("https://git.example.test/notifications"), Kind: "transformer", Code: "return []", Version: &NodeVersion{Selector: "meta@content"}}); err != nil {
		t.Fatal(err)
	}
	own := "https://git.tenant.test/notifications?query=reason%3Aapproval-requested"
	found, err := getWatchLearned(own, watchKey(own))
	if err != nil || found == nil || found.Key != "page.git.example.test.notifications" {
		t.Fatalf("the same page on another host lends its selectors, got %+v, %v", found, err)
	}
	if found, _ := getWatchLearned("https://git.tenant.test/pulls", watchKey("https://git.tenant.test/pulls")); found != nil {
		t.Fatalf("another page lends nothing, got %+v", found)
	}
}

func TestPutAttentionHandledElsewhere(t *testing.T) {
	store := GroupStore{Groups: []Group{}, Spaces: []Space{}}
	pull := "https://git.example.test/acme/api/pull/2"
	note := []AttentionItem{{URL: pull + "?notification_referrer_id=n2", Title: "Two", Section: "api"}}
	store.PutAttention("w1", "Reviews", nil)
	store.PutAttention("w1", "Notifications", note)
	store.Groups[1].Sections[0].Pages[0].AddedAt = "2026-11-01T00:00:00Z"
	store.PutAttention("w1", "Reviews", []AttentionItem{{URL: pull, Title: "Two", Section: "api"}})
	store.PutAttention("w1", "Reviews", nil)
	if store.Groups[0].Sections[0].Pages[0].HandledAt == "" {
		t.Fatal("a review no longer requested is handled")
	}
	_, waiting, _ := store.PutAttention("w1", "Notifications", note)
	if waiting != 0 || store.Groups[1].Sections[0].Pages[0].HandledAt == "" {
		t.Fatalf("a notification of an item handled in another group is handled too: %+v", store.Groups[1])
	}
}

func TestWatchSelectorsDone(t *testing.T) {
	plain := watchSelectors{Row: "li", URL: "a@href", Title: "a"}
	if plain.code() != `return query(input.url, {row: "li", url: "a@href", title: "a"})` {
		t.Fatalf("code = %s", plain.code())
	}
	done := watchSelectors{Row: "li", URL: "a@href", Title: "a", Done: `script[data-target="react-app.embeddedData"]`, Pattern: `"state":"(MERGED|CLOSED)"`}
	if err := checkNodeCode(string(graph.KindTransformer), done.code()); err != nil {
		t.Fatalf("%v\n%s", err, done.code())
	}
	if !strings.Contains(done.code(), `len(read(row.url, {row: "script[data-target=\"react-app.embeddedData\"]"}, "\"state\":\"(MERGED|CLOSED)\"")) == 0`) {
		t.Fatalf("code = %s", done.code())
	}
}

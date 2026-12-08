package ui

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"elereader/internal/door32"
	"elereader/internal/jam"
)

func TestReplyDefaults(t *testing.T) {
	if got := defaultTo(jam.AreaEcho, ""); got != "All" {
		t.Fatal(got)
	}
	if got := replySubject("Welcome"); got != "Re: Welcome" {
		t.Fatal(got)
	}
	if got := replySubject("Re: Welcome"); got != "Re: Welcome" {
		t.Fatal(got)
	}
	if got := validateReply(jam.AreaEmail, "sysop", "Hi", ""); got == "" {
		t.Fatal("email without @ was accepted")
	}
	if got := validateReply(jam.AreaEmail, "a@b.c", "Hi", ""); got != "" {
		t.Fatal(got)
	}
	if got := validateReply(jam.AreaNetmail, "All", "Hi", "1:2/3"); got == "" {
		t.Fatal("netmail to All was accepted")
	}
	if got := validateReply(jam.AreaNetmail, "Martin", "Hi", ""); got == "" {
		t.Fatal("netmail without an address was accepted")
	}
	if got := validateReply(jam.AreaNetmail, "Martin", "Hi", "1:2/3"); got != "" {
		t.Fatal(got)
	}
	if got := defaultNewTo(jam.AreaEcho); got != "All" {
		t.Fatal(got)
	}
	if got := defaultNewTo(jam.AreaNetmail); got != "" {
		t.Fatal(got)
	}
	if !replyPrivate(jam.AreaLocal, "Martin") || replyPrivate(jam.AreaLocal, "All") {
		t.Fatal("local privacy")
	}
}

func TestFromNameUsesAreaHandleSetting(t *testing.T) {
	a := &App{
		user:  door32.Drop{RealName: "Martin", Alias: "Marty"},
		areas: []Area{{Kind: jam.AreaEcho}},
	}
	if got := a.fromName(); got != "Martin" {
		t.Fatalf("echo area default From %q, want real name", got)
	}
	a.areas[0].UseHandle = true
	if got := a.fromName(); got != "Marty" {
		t.Fatalf("handle area From %q, want alias", got)
	}
	a.user.Alias = ""
	if got := a.fromName(); got != "Martin" {
		t.Fatalf("missing handle fallback From %q, want real name", got)
	}
}

func TestLocalRecipient(t *testing.T) {
	if got := capitalizeName("martin kazmaier"); got != "Martin Kazmaier" {
		t.Fatal(got)
	}
	if got := capitalizeName("mcDonald"); got != "McDonald" {
		t.Fatal(got)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "users.bbs")
	rec := make([]byte, userRec)
	putUser(rec, userNameAt, "Martin Kazmaier")
	putUser(rec, userHandAt, "Marty")
	gone := make([]byte, userRec)
	putUser(gone, userNameAt, "Gone User")
	gone[userAttrAt] = 1
	if err := os.WriteFile(path, append(rec, gone...), 0644); err != nil {
		t.Fatal(err)
	}
	if ok, err := knownUser(path, "martin kazmaier"); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if ok, err := knownUser(path, "MARTY"); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if ok, err := knownUser(path, "Gone User"); err != nil || ok {
		t.Fatal(ok, err)
	}
	if ok, err := knownUser(path, "Nobody"); err != nil || ok {
		t.Fatal(ok, err)
	}

	a := &App{
		areas:    []Area{{Kind: jam.AreaLocal, Users: path}},
		replyTo:  "martin kazmaier",
		replySub: "Hi",
	}
	if msg := a.replyOK(); msg != "" || a.replyTo != "Martin Kazmaier" {
		t.Fatalf("%q to %q", msg, a.replyTo)
	}
	a.replyTo = "all users"
	if msg := a.replyOK(); msg != "" || a.replyTo != "All" {
		t.Fatalf("all %q to %q", msg, a.replyTo)
	}
	a.replyTo = "nobody"
	if msg := a.replyOK(); msg == "" {
		t.Fatal("unknown user accepted")
	}
}

func putUser(rec []byte, at int, name string) {
	rec[at] = byte(len(name))
	copy(rec[at+1:], name)
}

func TestAllIsReplaced(t *testing.T) {
	var buf bytes.Buffer
	a := &App{
		scr:        &Screen{w: &buf},
		user:       door32.Drop{Emulation: door32.EmuANSI, Started: time.Now()},
		areas:      []Area{{Name: "General", Kind: jam.AreaLocal}},
		mode:       modeReply,
		replyTo:    "All",
		replyFld:   0,
		replyEdit:  true,
		replyBuf:   "All",
		replyFresh: true,
	}
	if got := a.fieldText(0); !strings.HasPrefix(got, "_All") {
		t.Fatalf("cursor %q", got)
	}
	a.onEdit(Event{Kind: KindByte, Ch: 'm'})
	if a.replyBuf != "M" || a.replyFresh {
		t.Fatalf("buf %q fresh %v", a.replyBuf, a.replyFresh)
	}

	a.replyBuf = "Martin Kazmaier"
	a.replyFresh = a.freshTo()
	a.onEdit(Event{Kind: KindByte, Ch: 's'})
	if a.replyBuf != "S" {
		t.Fatalf("name %q", a.replyBuf)
	}

	a.areas[0].Kind = jam.AreaEcho
	a.replyFresh = false
	a.replyBuf = ""
	for _, ch := range "martin" {
		a.onEdit(Event{Kind: KindByte, Ch: byte(ch)})
	}
	if a.replyBuf != "Martin" {
		t.Fatalf("echo %q", a.replyBuf)
	}
}

func TestEditorCommand(t *testing.T) {
	got, err := editorArgs(`c:\bbs\editor.exe`, "1", "38400", "45", "60")
	if err != nil || got != `c:\bbs\editor.exe 1 38400 45 60` {
		t.Fatal(got, err)
	}
	if _, err := editorArgs(" ", "1", "0", "1440", "60"); err == nil {
		t.Fatal("empty editor was accepted")
	}
}

func TestSubjectAsksUpload(t *testing.T) {
	var buf bytes.Buffer
	a := &App{
		scr:       &Screen{w: &buf},
		user:      door32.Drop{Emulation: door32.EmuANSI, Started: time.Now()},
		areas:     []Area{{Name: "General"}},
		mode:      modeReply,
		replyTo:   "All",
		replyFld:  1,
		replyEdit: true,
		replyBuf:  "Hello",
	}
	a.onReply(Event{Kind: KindEnter})
	if a.mode != modeUpAsk {
		t.Fatalf("mode %d", a.mode)
	}
	a.onUpAsk(Event{Kind: KindEsc})
	if a.mode != modeReply {
		t.Fatalf("Esc went to mode %d", a.mode)
	}
}

func TestNewMsgID(t *testing.T) {
	now := time.Unix(0x6ab8d746, 0)
	if got := newMsgID("21:2/148", 0, now); got != "21:2/148 6ab8d746" {
		t.Fatal(got)
	}
	if newMsgID("21:2/148", 1, now) == newMsgID("21:2/148", 2, now) {
		t.Fatal("nodes share a serial")
	}
	if got := newMsgID(" ", 1, now); got != "" {
		t.Fatal(got)
	}
}

func TestUploadedText(t *testing.T) {
	dir := t.TempDir()
	small := filepath.Join(dir, "a.txt")
	big := filepath.Join(dir, "b.txt")
	_ = os.WriteFile(small, []byte("hi"), 0644)
	_ = os.WriteFile(big, []byte("Hello there\r\n\x1a\x1a\x1a"), 0644)
	if got := string(uploadedText([]string{small, big})); got != "Hello there\r\n" {
		t.Fatalf("%q", got)
	}
}

func TestQuoteKeepsBreaks(t *testing.T) {
	got := quoteLines([]string{"", "Hi there.", "", "", "Second para", "line two", ""})
	want := []string{"> Hi there.", "", "> Second para", "> line two"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("%q", got)
	}
}

func TestQuoteKeepsOrigin(t *testing.T) {
	got := quoteLines([]string{"Thanks.", "--- Mystic", " * Origin: board (1:2/3)"})
	want := []string{"> Thanks.", "> --- Mystic", ">  * Origin: board (1:2/3)"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("%q", got)
	}
}

func TestQuoteKeepsLongMessages(t *testing.T) {
	lines := make([]string, 80)
	for i := range lines {
		lines[i] = "line"
	}
	lines[len(lines)-1] = "last line"

	got := quoteLines(lines)
	if len(got) != len(lines) {
		t.Fatalf("got %d quoted lines, want %d", len(got), len(lines))
	}
	if got[len(got)-1] != "> last line" {
		t.Fatalf("last quoted line %q", got[len(got)-1])
	}
}

func TestPostTextDropsReplyOrigin(t *testing.T) {
	in := []byte("> Thanks.\r\n> --- Mystic\r\n>  * Origin: board (1:2/3)\r\n\r\nHello\r\n---\r\n * Origin: mine (21:2/148)\r\n")
	want := "> Thanks.\r> --- Mystic\r>  * Origin: board (1:2/3)\r\rHello\r"
	if got := string(postText(in, jam.AreaEcho)); got != want {
		t.Fatalf("%q", got)
	}
	if got := string(postText(in, jam.AreaNetmail)); got != want {
		t.Fatalf("netmail %q", got)
	}
	if got := string(postText(in, jam.AreaLocal)); got != string(normalizeNewlines(in)) {
		t.Fatalf("local %q", got)
	}
}

func TestTZUTC(t *testing.T) {
	for in, want := range map[string]string{"-0600": "-0600", "+1300": "1300", " 0000 ": "0000", "": ""} {
		if got := tzutc(in); got != want {
			t.Fatalf("%q gave %q", in, got)
		}
	}
}

func TestKludgeQuote(t *testing.T) {
	a := &App{}
	got := a.kludgeQuote(jam.Header{Kludges: []string{"MSGID: 21:1/101 7b71e2df", "TID: Mystic", "SEEN-BY: 1/2 3", "PATH: 1/101"}})
	want := []string{"> @MSGID: 21:1/101 7b71e2df", "> @TID: Mystic", "> SEEN-BY: 1/2 3", "> @PATH: 1/101"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("%q", got)
	}
	for _, ln := range got {
		if strings.ContainsRune(ln, 1) {
			t.Fatalf("live kludge in %q", ln)
		}
	}
}

func TestMsgInf(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "msginf")
	if err := writeMsgInf(path, "Martin", "All", "Hello", "12", "General", false); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "Martin\r\nAll\r\nHello\r\n12\r\nGeneral\r\nNO\r\n" {
		t.Fatalf("%q", b)
	}
}

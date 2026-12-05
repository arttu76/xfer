package session

import (
	"net"
	"time"
)

type Mode int

const (
	ModeNavigate Mode = iota
	ModeConfirmTransfer
	ModeTransferFile
	ModeView
	ModeEnterURL
	ModeUploadProtocol  // user picked [P]ut, choosing protocol
	ModeEnterUploadName // XMODEM upload: collecting destination filename
)

// AfterTransfer says what happens once a download finishes successfully.
// The user picks it with a "!" or "!!" suffix on the file number.
type AfterTransfer int

const (
	AfterNone       AfterTransfer = iota // return to the listing (plain "3")
	AfterDisconnect                      // "3!": close the connection
	AfterMove                            // "3!!": delete the source file, then close
)

type Context struct {
	Mode Mode
	Path string
	Conn net.Conn

	// TermWidth/TermHeight are the client's terminal dimensions, populated
	// once at connect time by DetectTerminalSize. Always non-zero — the
	// detector falls back to the default when the probe fails.
	TermWidth  int
	TermHeight int

	// RequestedFile is the full path (for local files) or URL (for URL
	// downloads) of the selected source — used for logs and for the
	// protocol prompt header.
	RequestedFile string

	// RequestedName is the short display name shown to the user in the
	// "Ready to download …" banner and used as the filename advertised
	// to ZMODEM/Kermit receivers. Set by the navigator or URL handler.
	RequestedName string

	// RequestedBody holds the file contents to transfer. Populated by
	// the navigator when selecting a local file, or by the URL handler
	// after a successful download. Transfer handlers read from this
	// slice — they never re-open the source — so every path that
	// returns to the listing must clear the buffer.
	RequestedBody []byte

	// View holds opaque per-connection state while Mode == ModeView.
	// The session package never inspects it; the viewer package owns the type.
	View any

	// NavState holds opaque per-connection navigator state — currently the
	// directory-listing pager so it can resume across reads while the user
	// answers "[M]ore, [S]earch". The session package never inspects it.
	NavState any

	// UploadName is the destination filename collected from the user during
	// an XMODEM upload (the protocol carries no filename of its own). Cleared
	// each time the navigator returns to the listing.
	UploadName string

	// AfterTransfer is the post-download action chosen with the "!"/"!!"
	// suffix. Cleared each time the navigator returns to the listing.
	AfterTransfer AfterTransfer
}

type Config struct {
	SecureMode bool
	NoURL      bool
	NoUpload   bool

	// AllowDelete enables the "N!!" shortcut, which deletes the source
	// file after a successful download. Set by --allow-delete.
	AllowDelete bool

	// TermDetect enables the connect-time ANSI cursor-position probe. When
	// false, TermWidth/TermHeight are used directly with no probe and no
	// "Detecting…/Terminal size:" lines on the wire.
	TermDetect bool
	// TermWidth/TermHeight are the fallback dimensions used when detection
	// is disabled or fails. Validated against constants.TermMin/Max bounds
	// at startup.
	TermWidth  int
	TermHeight int

	// TermDetectTimeout bounds how long DetectTerminalSize waits for the
	// terminal's reply. Zero falls back to DefaultDetectTimeout.
	TermDetectTimeout time.Duration

	// ForcedProtocol pins every transfer to one wire protocol and bypasses
	// the protocol-selection prompt in both directions. Zero means no
	// forcing (normal prompt). Valid non-zero values are 'x', 'z', 'k'.
	// When set, the [V]iew option is unreachable since it lived only on
	// the confirm prompt that we now skip.
	ForcedProtocol byte
}

// Write/Writeln send text to the client terminal. Writeln appends CRLF since
// the receiving side is typically a serial/telnet terminal expecting it.
func (c *Context) Write(s string) error {
	_, err := c.Conn.Write([]byte(s))
	return err
}

func (c *Context) Writeln(s string) error {
	_, err := c.Conn.Write([]byte(s + "\r\n"))
	return err
}

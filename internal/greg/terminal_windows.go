package greg

import "os"

// plainTerminal reports whether the terminal understands colors. The old console of Windows does
// not without preparation.
func plainTerminal() bool { return os.Getenv("WT_SESSION") != "" || os.Getenv("TERM") != "" }

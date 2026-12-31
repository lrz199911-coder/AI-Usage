package main

// enterEditChrome rejects re-entrant restyle. SetWindowTheme and
// SetWindowPos(SWP_FRAMECHANGED) can send WM_THEMECHANGED synchronously
// to a subclassed EDIT; applying chrome again from that message used to
// recurse until the process vanished (闪退) the moment Settings opened.
func enterEditChrome() bool {
	if editChromeDepth > 0 {
		return false
	}
	editChromeDepth++
	return true
}

func leaveEditChrome() {
	if editChromeDepth > 0 {
		editChromeDepth--
	}
}

var editChromeDepth int

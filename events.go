package mygo

import (
	"slices"
	"sync"
)

// Preventable is embedded in events whose default action listeners can
// cancel.
type Preventable struct {
	prevented bool
}

// PreventDefault cancels the default action of the event.
func (p *Preventable) PreventDefault() { p.prevented = true }

// DefaultPrevented reports whether PreventDefault was called.
func (p *Preventable) DefaultPrevented() bool { return p.prevented }

// CloseEvent is passed to Window.OnClose listeners. Preventing it keeps the
// window open.
type CloseEvent struct {
	Preventable
	Window *Window
}

// QuitEvent is passed to Application.OnBeforeQuit and OnWillQuit listeners.
// Preventing it cancels the quit, unless SessionEnding is set.
type QuitEvent struct {
	Preventable
	// SessionEnding is true when the OS ends the session (logout, restart,
	// shutdown) on Windows and macOS: the quit cannot be canceled, and the
	// process may end once the quit listeners return, so they must do
	// their work synchronously (see Application.OnBeforeQuit).
	SessionEnding bool
	// Relaunch is true when the quit is App.Relaunch's: the app starts
	// again once it ends (an update, a setting). A listener that prevents
	// it can call Relaunch again later, as one that waits for work to
	// finish before an update's relaunch.
	Relaunch bool
}

// NavigateEvent is passed to Page.OnWillNavigate listeners. Preventing it
// cancels the navigation.
type NavigateEvent struct {
	Preventable
	URL string
	// UserInitiated is true when the navigation was triggered by a user
	// gesture such as clicking a link, or a click whose handler sets
	// location.href. It is false for a page's script navigating on its
	// own, as from a timer.
	UserInitiated bool
}

// TitleEvent is passed to Page.OnPageTitleUpdated listeners. Preventing
// it keeps the native window title unchanged.
type TitleEvent struct {
	Preventable
	Title string
}

// FileDropEvent is passed to Window.OnFileDrop listeners, and to the
// page's onFileDrop listeners.
type FileDropEvent struct {
	// Paths of the dropped files and directories.
	Paths []string `json:"paths"`
	// X and Y are where the files were dropped, in CSS pixels from the
	// top-left corner of the page's viewport, like a DOM event's clientX
	// and clientY.
	X int `json:"x"`
	Y int `json:"y"`
}

// fileDropEvent is the name of the page event of dropped files. Names
// starting with "mygo:" are MyGo's own.
const fileDropEvent = "mygo:file-drop"

// listeners is a goroutine safe list of event listeners of type F, which
// listen adds to and listening returns. It has no methods, and holds them
// without their type: a package that only mentions a Window or the App would
// compile the methods of every type of listener they have.
type listeners[F any] struct{ list listenerList }

// listen registers fn and returns a function that removes it again.
func listen[F any](l *listeners[F], fn F, once bool) func() { return l.list.add(fn, once) }

// listening returns the current listeners, dropping once-listeners from the
// list, so they can be called without holding the lock.
func listening[F any](l *listeners[F]) []F {
	all := l.list.snapshot()
	if len(all) == 0 {
		return nil
	}
	fns := make([]F, len(all))
	for i, e := range all {
		fns[i] = e.fn.(F)
	}
	return fns
}

// listenerList is a listeners without its type.
type listenerList struct {
	mu   sync.Mutex
	next uint64
	list []listener
}

type listener struct {
	id   uint64
	fn   any
	once bool
}

func (l *listenerList) add(fn any, once bool) func() {
	l.mu.Lock()
	l.next++
	id := l.next
	l.list = append(l.list, listener{id: id, fn: fn, once: once})
	l.mu.Unlock()
	return func() { l.remove(id) }
}

func (l *listenerList) remove(id uint64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, e := range l.list {
		if e.id == id {
			l.list = append(l.list[:i:i], l.list[i+1:]...)
			return
		}
	}
}

// snapshot returns the listeners, dropping once-listeners from the list.
// What it returns is not changed after.
func (l *listenerList) snapshot() []listener {
	l.mu.Lock()
	defer l.mu.Unlock()
	all := l.list[:len(l.list):len(l.list)]
	if slices.ContainsFunc(all, func(e listener) bool { return e.once }) {
		l.list = nil
		for _, e := range all {
			if !e.once {
				l.list = append(l.list, e)
			}
		}
	}
	return all
}

func (l *listenerList) len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.list)
}

func (l *listenerList) clear() {
	l.mu.Lock()
	l.list = nil
	l.mu.Unlock()
}

// fire calls listeners of an event without arguments.
func fire(l *listeners[func()]) {
	for _, fn := range listening(l) {
		fn()
	}
}

// fire1 calls listeners of an event with one argument.
func fire1[A any](l *listeners[func(A)], a A) {
	for _, fn := range listening(l) {
		fn(a)
	}
}

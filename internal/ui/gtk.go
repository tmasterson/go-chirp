package ui

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"

	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"

	"github.com/tmasterson/go-chirp/internal/app"
)

type Shell struct {
	Application *gtk.Application
	Service     *app.Service
	Path        string

	mu       sync.Mutex
	document app.Document
	model    *EditorModel
	window   *gtk.ApplicationWindow
	status   *gtk.Label
	progress *gtk.ProgressBar
	list     *gtk.ListBox
	name     *gtk.Entry
	save     *gtk.Button
	validate *gtk.Button
	cancel   *gtk.Button
	stopJob  context.CancelFunc
}

func NewShell(service *app.Service, path string) *Shell {
	shell := &Shell{
		Application: gtk.NewApplication("org.chirp.GoChirp", gio.ApplicationFlagsNone),
		Service:     service,
		Path:        path,
	}
	if service != nil {
		service.Progress = func(event app.ProgressEvent) {
			glib.MainContextDefault().InvokeFull(int(glib.PriorityDefault), func() bool {
				if shell.status != nil {
					shell.status.SetText(event.Message)
				}
				if shell.progress != nil {
					shell.progress.SetFraction(event.Progress)
				}
				return false
			})
		}
	}
	return shell
}

func (s *Shell) Run() int {
	s.Application.ConnectActivate(func() {
		s.activate()
	})
	return s.Application.Run(nil)
}

func (s *Shell) activate() {
	if s.window != nil {
		s.window.Present()
		return
	}
	s.window = gtk.NewApplicationWindow(s.Application)
	s.window.SetTitle("CHIRP Go")
	s.window.SetDefaultSize(900, 600)
	s.window.SetShowMenubar(true)
	s.installActions()
	s.window.SetChild(s.buildContent())
	s.window.Present()
	if s.Path != "" {
		s.openAsync(s.Path)
	}
}

func (s *Shell) installActions() {
	open := gio.NewSimpleAction("open", nil)
	open.ConnectActivate(func(_ *glib.Variant) {
		s.status.SetText("Use `chirp FILE` to open a document.")
	})
	save := gio.NewSimpleAction("save", nil)
	save.ConnectActivate(func(_ *glib.Variant) { s.saveAsync() })
	validate := gio.NewSimpleAction("validate", nil)
	validate.ConnectActivate(func(_ *glib.Variant) { s.validateDocument() })
	cancel := gio.NewSimpleAction("cancel", nil)
	cancel.ConnectActivate(func(_ *glib.Variant) { s.cancelJob() })
	s.Application.AddAction(open)
	s.Application.AddAction(save)
	s.Application.AddAction(validate)
	s.Application.AddAction(cancel)
	s.Application.SetAccelsForAction("app.save", []string{"<Control>s"})
	s.Application.SetAccelsForAction("app.validate", []string{"F6"})
	s.Application.SetAccelsForAction("app.cancel", []string{"Escape"})

	menu := gio.NewMenu()
	menu.Append("Open", "app.open")
	menu.Append("Save", "app.save")
	menu.Append("Validate", "app.validate")
	recent := gio.NewMenu()
	recent.Append("No recent files", "app.open")
	menu.AppendSubmenu("Recent Files", recent)
	s.Application.SetMenubar(menu)
}

func (s *Shell) buildContent() *gtk.Box {
	root := gtk.NewBox(gtk.OrientationVertical, 8)
	root.SetMarginTop(12)
	root.SetMarginBottom(12)
	root.SetMarginStart(12)
	root.SetMarginEnd(12)

	header := gtk.NewBox(gtk.OrientationHorizontal, 8)
	title := gtk.NewLabel("CHIRP Go memory editor")
	title.SetHExpand(true)
	header.Append(title)
	open := gtk.NewButtonWithLabel("Open")
	open.SetTooltipText("Open a document supplied on the command line")
	open.ConnectClicked(func() {
		s.status.SetText("Use `chirp FILE` to open a document.")
	})
	header.Append(open)
	s.save = gtk.NewButtonWithLabel("Save")
	s.save.SetSensitive(false)
	s.save.SetTooltipText("Save the current document")
	s.save.ConnectClicked(func() { s.saveAsync() })
	header.Append(s.save)
	s.validate = gtk.NewButtonWithLabel("Validate")
	s.validate.SetSensitive(false)
	s.validate.ConnectClicked(func() { s.validateDocument() })
	header.Append(s.validate)
	s.cancel = gtk.NewButtonWithLabel("Cancel")
	s.cancel.SetActionName("app.cancel")
	s.cancel.SetSensitive(false)
	s.cancel.SetTooltipText("Cancel the active file operation")
	s.cancel.ConnectClicked(func() {
		s.cancelJob()
	})
	header.Append(s.cancel)
	root.Append(header)

	radioLabel := gtk.NewLabel("Radio: auto-detect (pilot drivers)")
	radioLabel.SetHAlign(gtk.AlignStart)
	root.Append(radioLabel)

	s.list = gtk.NewListBox()
	s.list.SetSelectionMode(gtk.SelectionSingle)
	s.list.SetShowSeparators(true)
	s.list.ConnectRowSelected(func(row *gtk.ListBoxRow) {
		if row == nil || s.model == nil {
			return
		}
		s.model.Move(row.Index() - s.model.Selected())
		s.syncName()
	})
	scroll := gtk.NewScrolledWindow()
	scroll.SetVExpand(true)
	scroll.SetChild(s.list)
	root.Append(scroll)

	s.name = gtk.NewEntry()
	s.name.SetPlaceholderText("Memory name")
	s.name.SetTooltipText("Edit the selected memory name")
	s.name.ConnectActivate(func() { s.commitName() })
	root.Append(s.name)

	s.progress = gtk.NewProgressBar()
	s.progress.SetShowText(true)
	root.Append(s.progress)
	s.status = gtk.NewLabel("Ready")
	s.status.SetHAlign(gtk.AlignStart)
	root.Append(s.status)
	return root
}

func (s *Shell) openAsync(path string) {
	s.status.SetText("Opening " + filepath.Base(path) + "…")
	ctx, cancel := context.WithCancel(context.Background())
	s.setJob(cancel)
	go func() {
		document, err := s.Service.Open(ctx, path)
		glib.MainContextDefault().InvokeFull(int(glib.PriorityDefault), func() bool {
			s.clearJob()
			if err != nil {
				if ctx.Err() != nil {
					s.status.SetText("Open cancelled.")
				} else {
					s.status.SetText("Open failed: " + err.Error())
				}
				return false
			}
			s.document = document
			s.model = NewEditorModel(document.Memories)
			s.refreshList()
			s.save.SetSensitive(true)
			s.validate.SetSensitive(true)
			s.status.SetText(fmt.Sprintf("Opened %s (%d memories)", document.DriverID, len(document.Memories)))
			return false
		})
	}()
}

func (s *Shell) refreshList() {
	s.list.RemoveAll()
	if s.model == nil {
		return
	}
	for _, memory := range s.model.Memories() {
		row := gtk.NewLabel(fmt.Sprintf("%d  %-16s  %d Hz  %s", memory.Number, memory.Name, memory.FrequencyHz, memory.Mode))
		row.SetHAlign(gtk.AlignStart)
		row.SetMarginTop(6)
		row.SetMarginBottom(6)
		s.list.Append(row)
	}
	s.list.SelectRow(s.list.RowAtIndex(s.model.Selected()))
	s.syncName()
}

func (s *Shell) syncName() {
	if s.model == nil {
		return
	}
	if memory, ok := s.model.SelectedMemory(); ok {
		s.name.SetText(memory.Name)
	}
}

func (s *Shell) commitName() {
	if s.model == nil {
		return
	}
	if err := s.model.SetName(s.name.Text()); err != nil {
		s.status.SetText("Edit failed: " + err.Error())
		return
	}
	memories := s.model.Memories()
	if s.document.Memories != nil {
		s.document.Memories = memories
		s.document.Dirty = true
	}
	s.refreshList()
	s.status.SetText("Memory updated; press Save to write the image.")
}

func (s *Shell) validateDocument() {
	if s.model != nil {
		s.document.Memories = s.model.Memories()
	}
	messages := s.Service.Validate(context.Background(), s.document)
	if len(messages) == 0 {
		s.status.SetText("Validation passed.")
		return
	}
	s.status.SetText(fmt.Sprintf("Validation found %d issue(s): %s", len(messages), messages[0].Message))
}

func (s *Shell) saveAsync() {
	if s.document.Path == "" {
		s.status.SetText("Save requires a document path.")
		return
	}
	if s.model != nil {
		s.document.Memories = s.model.Memories()
	}
	s.save.SetSensitive(false)
	s.setJob(nil)
	s.progress.SetFraction(0)
	s.status.SetText("Saving…")
	ctx, cancel := context.WithCancel(context.Background())
	s.setJob(cancel)
	go func() {
		err := s.Service.Save(ctx, &s.document, s.document.Path, true)
		glib.MainContextDefault().InvokeFull(int(glib.PriorityDefault), func() bool {
			s.clearJob()
			s.save.SetSensitive(true)
			if err != nil {
				if ctx.Err() != nil {
					s.status.SetText("Save cancelled.")
				} else {
					s.status.SetText("Save failed: " + err.Error())
				}
				return false
			}
			s.progress.SetFraction(1)
			s.status.SetText("Saved " + filepath.Base(s.document.Path))
			return false
		})
	}()
}

func (s *Shell) setJob(cancel context.CancelFunc) {
	s.mu.Lock()
	s.stopJob = cancel
	s.mu.Unlock()
	if s.cancel != nil {
		s.cancel.SetSensitive(cancel != nil)
	}
}

func (s *Shell) clearJob() {
	s.setJob(nil)
}

func (s *Shell) cancelJob() {
	s.mu.Lock()
	stop := s.stopJob
	s.mu.Unlock()
	if stop != nil {
		stop()
	}
}

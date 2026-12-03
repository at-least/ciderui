package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/need"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

// ConsoleViewerID is the viewer's id, for a page's commandfor and script.
//
// @invariant: one viewer shows each of a page's pictures, so its id is the
// kit's, not the page's
const ConsoleViewerID = "cui-console-viewer"

// ConsoleViewer is a picture shown whole over the page, fit to the window
// (Quick Look), its label under it and a close button in a row above it. The
// page opens it as a <dialog> (showModal() or a button's command="show-modal");
// Src and Label are the picture and the words it opens with, its script free to
// set others before each opening, so one viewer shows each of many pictures.
// Everything outside a modal dialog is inert, so the page's own controls for it
// (its ‹ › through many pictures) are Children, written inside the dialog after
// the label's <p>.
type ConsoleViewer struct {
	AriaLabel      string
	CloseAriaLabel string
	// Src: the picture the viewer opens with; empty draws the at-rest viewer
	// the page's script fills.
	Src   string
	Label string
	// Children: the page's own controls inside the dialog; nil draws nothing.
	Children g.Node
}

func (v ConsoleViewer) Render(w io.Writer) error {
	need.Field("console.ConsoleViewer", "an AriaLabel", v.AriaLabel)
	need.Field("console.ConsoleViewer", "a CloseAriaLabel", v.CloseAriaLabel)
	return h.Dialog(h.Class("cui-console-viewer"), h.ID(ConsoleViewerID), h.Aria("label", v.AriaLabel),
		h.Form(h.Method("dialog"), h.Class("cui-console-viewer-close"),
			viewerCloseButton(v.CloseAriaLabel),
		),
		h.Img(h.Class("cui-console-viewer-image"), g.If(v.Src != "", h.Src(v.Src)), h.Alt("")),
		h.P(h.Class("cui-console-viewer-label"), g.Text(v.Label)),
		v.Children,
	).Render(w)
}

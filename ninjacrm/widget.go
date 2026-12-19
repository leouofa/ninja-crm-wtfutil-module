package ninjacrm

import (
	"fmt"
	"strings"

	"github.com/rivo/tview"
	"github.com/wtfutil/wtf/view"
)

// Widget is the container for NinjaCRM lead summary data.
type Widget struct {
	view.TextWidget

	settings *Settings
}

// NewWidget creates a new instance of the NinjaCRM widget.
func NewWidget(tviewApp *tview.Application, redrawChan chan bool, pages *tview.Pages, settings *Settings) *Widget {
	widget := &Widget{
		TextWidget: view.NewTextWidget(tviewApp, redrawChan, pages, settings.Common),

		settings: settings,
	}

	return widget
}

// Refresh fetches leads from NinjaCRM and updates the widget display.
func (widget *Widget) Refresh() {
	if widget.Disabled() {
		return
	}

	leads, err := FetchLeads(widget.settings.remoteURL, widget.settings.endpoint)
	if err != nil {
		widget.Redraw(func() (string, string, bool) {
			return widget.CommonSettings().Title, fmt.Sprintf("[red]Error:[white] %v", err), false
		})
		return
	}

	categoryNames, _ := FetchCategories(widget.settings.remoteURL)
	summaries, total := SummarizeLeads(leads, categoryNames)
	content := formatSummaries(summaries, total)

	widget.Redraw(func() (string, string, bool) {
		return widget.CommonSettings().Title, content, false
	})
}

func formatSummaries(summaries []CategorySummary, total int) string {
	var b strings.Builder

	fmt.Fprintf(&b, "[yellow]Total Leads:[white] %d\n", total)
	if len(summaries) == 0 {
		b.WriteString("\nNo leads found.\n")
		return b.String()
	}

	for _, cat := range summaries {
		fmt.Fprintf(&b, "\n[green]%s[white] (%d)\n", cat.Category, cat.Total)
		for i, s := range cat.Stages {
			branch := "├─"
			if i == len(cat.Stages)-1 {
				branch = "└─"
			}
			fmt.Fprintf(&b, "  %s %s: [cyan]%d[white]\n", branch, s.Stage, s.Count)
		}
	}

	return b.String()
}

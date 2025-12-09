package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	colorGreen       = "#10B981"
	colorBlue        = "#3B82F6"
	colorYellow      = "#F59E0B"
	colorRed         = "#EF4444"
	colorPurple      = "#8B5CF6"
	colorGray        = "#6B7280"
	colorThemePurple = "#7C3AED"
	colorBackground  = "#374151"
	colorDetailGray  = "#9CA3AF"
	colorFooterText  = "#000000"
	colorWhite       = "#FFFFFF"
)

var methodColors = map[string]lipgloss.Color{
	"GET":     colorGreen,
	"POST":    colorBlue,
	"PUT":     colorYellow,
	"DELETE":  colorRed,
	"PATCH":   colorPurple,
	"HEAD":    colorGray,
	"OPTIONS": colorGray,
	"TRACE":   colorGray,
}

func (m Model) renderEndpoints() string {
	var s strings.Builder

	// Calculate available content height and width
	contentHeight := calculateContentHeight(m.height)
	contentWidth := calculateContentWidth(m.width)

	eps := m.getActiveEndpoints()

	startIdx := m.scrollOffset
	endIdx := min(m.scrollOffset+contentHeight, len(eps))

	// Add scroll indicator for items above
	if m.scrollOffset > 0 {
		indicator := lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorGray)).
			Render("⬆ More items above...")
		s.WriteString(indicator)
		s.WriteString("\n")
	}

	for i := startIdx; i < endIdx; i++ {
		ep := eps[i]
		style := lipgloss.NewStyle()

		methodColor := methodColors[ep.method]
		if methodColor == "" {
			methodColor = colorGray
		}

		methodStyle := lipgloss.NewStyle().
			Foreground(methodColor).
			Bold(true).
			Width(7)

		if i == m.cursor {
			style = style.Background(lipgloss.Color(colorBackground))
			methodStyle = methodStyle.Background(lipgloss.Color(colorBackground))
		}

		foldIcon := "▶"
		if !ep.folded {
			foldIcon = "▼"
		}

		var line strings.Builder
		line.WriteString(style.Render(foldIcon + " "))
		line.WriteString(methodStyle.Render(ep.method))
		line.WriteString(style.Render(" " + ep.path))
		line.WriteString(style.Render(strings.Repeat(" ", contentWidth)))

		s.WriteString(style.Render(line.String()))
		s.WriteString("\n")

		if !ep.folded {
			details := formatEndpointDetails(ep)
			detailStyle := lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(lipgloss.Color(colorDetailGray))
			s.WriteString(detailStyle.Render(details))
			s.WriteString("\n")
		}
	}

	// Add scroll indicator for items below
	if endIdx < len(eps) {
		indicator := lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorGray)).
			Render("⬇ More items below...")
		s.WriteString(indicator)
		s.WriteString("\n")
	}

	return s.String()
}

func (m Model) renderComponents() string {
	var s strings.Builder

	componentColors := map[string]lipgloss.Color{
		"Schema":         colorGreen,
		"RequestBody":    colorBlue,
		"Response":       colorYellow,
		"Parameter":      colorPurple,
		"Header":         colorRed,
		"SecurityScheme": colorGray,
	}

	// Calculate available content height and width
	contentHeight := calculateContentHeight(m.height)
	contentWidth := calculateContentWidth(m.width)

	comps := m.getActiveComponents()

	startIdx := m.scrollOffset
	endIdx := min(m.scrollOffset+contentHeight, len(comps))

	// Add scroll indicator for items above
	if m.scrollOffset > 0 {
		indicator := lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorGray)).
			Render("⬆ More items above...")
		s.WriteString(indicator)
		s.WriteString("\n")
	}

	for i := startIdx; i < endIdx; i++ {
		comp := comps[i]
		style := lipgloss.NewStyle()

		componentColor := componentColors[comp.compType]
		if componentColor == "" {
			componentColor = colorGray
		}

		typeStyle := lipgloss.NewStyle().
			Foreground(componentColor).
			Bold(true).
			Width(16)

		if i == m.cursor {
			style = style.Background(lipgloss.Color(colorBackground))
			typeStyle = typeStyle.Background(lipgloss.Color(colorBackground))
		}

		foldIcon := "▶"
		if !comp.folded {
			foldIcon = "▼"
		}

		var line strings.Builder
		line.WriteString(style.Render(foldIcon + " "))
		line.WriteString(typeStyle.Render(comp.compType + ":"))
		line.WriteString(style.Render(comp.name + " "))
		line.WriteString(style.Render(strings.Repeat(" ", contentWidth)))

		if comp.description != "" {
			line.WriteString(style.Render(" - " + comp.description))
		}

		s.WriteString(style.Render(line.String()))
		s.WriteString("\n")

		if !comp.folded {
			detailStyle := lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(lipgloss.Color(colorDetailGray))
			s.WriteString(detailStyle.Render(comp.details))
			s.WriteString("\n")
		}
	}

	// Add scroll indicator for items below
	if endIdx < len(comps) {
		indicator := lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorGray)).
			Render("⬇ More items below...")
		s.WriteString(indicator)
		s.WriteString("\n")
	}

	return s.String()
}

func (m Model) renderWebhooks() string {
	var s strings.Builder

	// Calculate available content height and width
	contentHeight := calculateContentHeight(m.height)
	contentWidth := calculateContentWidth(m.width)

	hooks := m.getActiveWebhooks()

	startIdx := m.scrollOffset
	endIdx := min(m.scrollOffset+contentHeight, len(hooks))

	// Add scroll indicator for items above
	if m.scrollOffset > 0 {
		indicator := lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorGray)).
			Render("⬆ More items above...")
		s.WriteString(indicator)
		s.WriteString("\n")
	}

	for i := startIdx; i < endIdx; i++ {
		hook := hooks[i]
		style := lipgloss.NewStyle()

		methodColor := methodColors[hook.method]
		if methodColor == "" {
			methodColor = colorGray
		}

		methodStyle := lipgloss.NewStyle().
			Foreground(methodColor).
			Bold(true).
			Width(7)

		if i == m.cursor {
			style = style.Background(lipgloss.Color(colorBackground))
			methodStyle = methodStyle.Background(lipgloss.Color(colorBackground))
		}

		foldIcon := "▶"
		if !hook.folded {
			foldIcon = "▼"
		}

		var line strings.Builder
		line.WriteString(style.Render(foldIcon + " "))
		line.WriteString(methodStyle.Render(hook.method + " "))
		line.WriteString(style.Render(hook.name + " "))
		line.WriteString(style.Render(strings.Repeat(" ", contentWidth)))

		s.WriteString(style.Render(line.String()))
		s.WriteString("\n")

		if !hook.folded {
			details := formatWebhookDetails(hook)
			detailStyle := lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(lipgloss.Color(colorDetailGray))
			s.WriteString(detailStyle.Render(details))
			s.WriteString("\n")
		}
	}

	// Add scroll indicator for items below
	if endIdx < len(hooks) {
		indicator := lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorGray)).
			Render("⬇ More items below...")
		s.WriteString(indicator)
		s.WriteString("\n")
	}

	return s.String()
}

func (m Model) renderHeader() string {
	// If in search mode, show search input
	if m.searchMode {
		searchStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorWhite)).
			Bold(true)
		searchPrompt := searchStyle.Render("/") + " " + m.searchInput.View()
		return searchPrompt + "\n\n"
	}

	// Button styles for navigation
	buttonStyle := lipgloss.NewStyle().
		Padding(0, 1).
		Foreground(lipgloss.Color(colorGray))

	activeButtonStyle := buttonStyle.
		Background(lipgloss.Color(colorThemePurple)).
		Foreground(lipgloss.Color(colorWhite)).
		Bold(true)

	// App title style for right side
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color(colorThemePurple))

	// Build navigation buttons
	var buttons []string

	// Endpoints button
	if m.mode == viewEndpoints {
		buttons = append(buttons, activeButtonStyle.Render("Requests"))
	} else {
		buttons = append(buttons, buttonStyle.Render("Requests"))
	}

	// Webhooks button (only if available)
	if m.hasWebhooks() {
		if m.mode == viewWebhooks {
			buttons = append(buttons, activeButtonStyle.Render("Webhooks"))
		} else {
			buttons = append(buttons, buttonStyle.Render("Webhooks"))
		}
	}

	// Components button
	if m.mode == viewComponents {
		buttons = append(buttons, activeButtonStyle.Render("Components"))
	} else {
		buttons = append(buttons, buttonStyle.Render("Components"))
	}

	// Join buttons with separators
	navSection := strings.Join(buttons, " │ ")

	// App title for right side
	appTitle := titleStyle.Render("oq - OpenAPI Spec Viewer")

	// Calculate total width for proper spacing
	navWidth := lipgloss.Width(navSection)
	titleWidth := lipgloss.Width(appTitle)
	totalContentWidth := navWidth + titleWidth

	// Create the header line with proper spacing
	var headerLine string
	if m.width > totalContentWidth+4 { // 4 for some padding
		spacingWidth := m.width - totalContentWidth
		spacing := strings.Repeat(" ", spacingWidth)
		headerLine = navSection + spacing + appTitle
	} else {
		// If not enough space, just show navigation and truncate title if needed
		headerLine = navSection
	}

	// Return header with one empty line below
	return headerLine + "\n\n"
}

func (m Model) renderFooter() string {
	schemaInfo := fmt.Sprintf("%s v%s", m.doc.Info.Title, m.doc.Info.Version)

	helpText := "Press '?' for help | '/' to search"
	if m.showHelp {
		helpText = ""
	}

	footerStyle := lipgloss.NewStyle().
		Background(lipgloss.Color(colorGray)).
		Foreground(lipgloss.Color(colorFooterText)).
		Padding(0, 1).
		Width(m.width).
		Align(lipgloss.Left)

	availableWidth := m.width - len(schemaInfo) - 4
	if len(helpText) > availableWidth {
		helpText = ""
	}

	footerContent := fmt.Sprintf("%s%s%s",
		helpText,
		strings.Repeat(" ", m.width-len(helpText)-len(schemaInfo)-2),
		schemaInfo)

	return "\n" + footerStyle.Render(footerContent)
}

func (m Model) renderHelpModal() string {
	keyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorBlue)).
		Bold(true)

	textStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorWhite))

	helpData := [][]string{
		{"↑/k", "Move up"},
		{"↓/j", "Move down"},
		{"gg", "Move to the top"},
		{"G", "Move to the bottom"},
		{"Ctrl-U", "Scroll up by half a screen"},
		{"Ctrl-D", "Scroll down by half a screen"},
		{"Tab/L", "Cycle forward through views"},
		{"Shift+Tab/H", "Cycle backward through views"},
		{"/", "Search"},
		{"r", "Generate command (curl/HTTPie/REST)"},
		{"t", "Cycle transformer (in modal)"},
		{"y", "Copy to clipboard (in modal)"},
		{"Enter/Space", "Toggle details"},
		{"?", "Toggle help"},
		{"Esc/q", "Close help"},
		{"Ctrl+C", "Quit"},
	}

	// Find max width for first column
	maxKeyWidth := 0
	for _, row := range helpData {
		if len(row[0]) > maxKeyWidth {
			maxKeyWidth = len(row[0])
		}
	}

	var helpItems []string
	for _, row := range helpData {
		key := keyStyle.Render(fmt.Sprintf("%-*s", maxKeyWidth, row[0]))
		desc := textStyle.Render(" " + row[1])
		helpItems = append(helpItems, key+desc)
	}

	helpContent := strings.Join(helpItems, "\n")

	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(colorThemePurple)).
		Padding(1, 2).
		Width(45)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color(colorThemePurple)).
		Align(lipgloss.Center).
		Width(28)

	title := titleStyle.Render("Help")
	modal := modalStyle.Render(title + "\n\n" + helpContent)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, modal)
}

func (m Model) renderTransformModal() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color(colorThemePurple)).
		Align(lipgloss.Center)

	transformerNameStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorYellow)).
		Bold(true).
		Align(lipgloss.Center)

	contentStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorWhite)).
		Padding(1, 0)

	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(colorThemePurple)).
		Padding(1, 2).
		Width(min(m.width-4, 100))

	instructionStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(colorGray)).
		Italic(true)

	title := titleStyle.Render("Generated Command")
	transformerName := transformerNameStyle.Render("[" + m.transformers.Current().Name() + "]")
	instruction := instructionStyle.Render("Press t to cycle transformer • Press y to copy • Press Esc to close")
	content := contentStyle.Render(m.transformOutput)

	modal := modalStyle.Render(title + "\n" + transformerName + "\n\n" + content + "\n\n" + instruction)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, modal)
}

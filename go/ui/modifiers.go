package ui

import "github.com/anomalyco/rune/go"

// Dimensions and spacing use logical points.
func (e Element) Width(v float32) Element         { return e.set("w", v) }
func (e Element) Height(v float32) Element        { return e.set("h", v) }
func (e Element) Size(w, h float32) Element       { return e.Width(w).Height(h) }
func (e Element) MinWidth(v float32) Element      { return e.set("min_w", v) }
func (e Element) MinHeight(v float32) Element     { return e.set("min_h", v) }
func (e Element) MaxWidth(v float32) Element      { return e.set("max_w", v) }
func (e Element) MaxHeight(v float32) Element     { return e.set("max_h", v) }
func (e Element) WidthFraction(v float32) Element { return e.set("w_frac", v) }
func (e Element) FullWidth() Element              { return e.set("w_full", true) }
func (e Element) FullHeight() Element             { return e.set("h_full", true) }
func (e Element) FullSize() Element               { return e.FullWidth().FullHeight() }
func (e Element) NaturalWidth() Element           { return e.set("w_full", false) }
func (e Element) NaturalHeight() Element          { return e.set("h_full", false) }
func (e Element) Grow(v float32) Element          { return e.set("grow", v) }
func (e Element) Shrink(v float32) Element        { return e.set("shrink", v) }
func (e Element) Padding(v float32) Element       { return e.set("pad", v) }
func (e Element) PaddingX(v float32) Element      { return e.set("px", v) }
func (e Element) PaddingY(v float32) Element      { return e.set("py", v) }
func (e Element) PaddingTop(v float32) Element    { return e.set("pt", v) }
func (e Element) PaddingBottom(v float32) Element { return e.set("pb", v) }
func (e Element) PaddingLeft(v float32) Element   { return e.set("pl", v) }
func (e Element) PaddingRight(v float32) Element  { return e.set("pr", v) }
func (e Element) MarginTop(v float32) Element     { return e.set("mt", v) }
func (e Element) MarginBottom(v float32) Element  { return e.set("mb", v) }
func (e Element) MarginLeft(v float32) Element    { return e.set("ml", v) }
func (e Element) MarginRight(v float32) Element   { return e.set("mr", v) }
func (e Element) MarginX(v float32) Element       { return e.MarginLeft(v).MarginRight(v) }
func (e Element) Gap(v float32) Element           { return e.set("gap", v) }
func (e Element) Wrap() Element                   { return e.set("flex_wrap", true) }
func (e Element) Absolute(x, y float32) Element   { return e.set("absolute", [2]float32{x, y}) }
func (e Element) Offset(x, y float32) Element     { return e.set("offset", [2]float32{x, y}) }

type Alignment string

const (
	Start   Alignment = "start"
	Center  Alignment = "center"
	End     Alignment = "end"
	Stretch Alignment = "stretch"
	Between Alignment = "between"
)

func (e Element) Align(a Alignment) Element     { return e.set("align_items", a) }
func (e Element) AlignSelf(a Alignment) Element { return e.set("align_self", a) }
func (e Element) Justify(a Alignment) Element   { return e.set("justify", a) }
func (e Element) Center() Element               { return e.Align(Center).Justify(Center) }

func (e Element) Background(color string) Element  { return e.set("fill", color) }
func (e Element) Gradient(from, to string) Element { return e.set("gradient", [2]string{from, to}) }
func (e Element) Radius(v float32) Element         { return e.set("radius", v) }
func (e Element) Border(width float32, color string) Element {
	return e.set("border_width", width).set("border_color", color)
}
func (e Element) NoBorder() Element { return e.set("border_width", float32(0)) }
func (e Element) ClipRounded(radius float32) Element {
	return e.set("clip", rune.Props{"mode": "rounded", "radius": radius})
}
func (e Element) ClipX() Element                       { return e.set("clip", rune.Props{"mode": "x"}) }
func (e Element) Opacity(v float32) Element            { return e.set("opacity", v) }
func (e Element) Shadow(s rune.Shadow) Element         { return e.set("shadow", s) }
func (e Element) NoShadow() Element                    { return e.set("shadow", nil) }
func (e Element) Motion(s rune.Spring) Element         { return e.set("motion", s) }
func (e Element) Transition(t rune.Transition) Element { return e.set("transition", t) }
func (e Element) HoverBackground(color string) Element { return e.set("hover_fill", color) }
func (e Element) PressBackground(color string) Element { return e.set("press_fill", color) }
func (e Element) PressScale(v float32) Element         { return e.set("press_scale", v) }
func (e Element) ImageFit() Element                    { return e.set("image_fit", "fit") }

// Text modifiers also style a button's caption.
func (e Element) FontSize(size float32) Element         { return e.typography("font_size", size) }
func (e Element) FontWeight(weight int) Element         { return e.typography("font_weight", weight) }
func (e Element) Medium() Element                       { return e.FontWeight(500) }
func (e Element) SemiBold() Element                     { return e.FontWeight(600) }
func (e Element) Bold() Element                         { return e.FontWeight(700) }
func (e Element) Color(color string) Element            { return e.typography("color", color) }
func (e Element) Monospace() Element                    { return e.typography("mono", true) }
func (e Element) LineHeight(v float32) Element          { return e.typography("line_height", v) }
func (e Element) Tracking(v float32) Element            { return e.typography("tracking", v) }
func (e Element) TextAlign(a Alignment) Element         { return e.typography("text_align", a) }
func (e Element) WrapText() Element                     { return e.typography("wrap_text", true) }
func (e Element) Truncate() Element                     { return e.typography("truncate", true) }
func (e Element) MaxLines(n int) Element                { return e.typography("max_lines", n) }
func (e Element) Selectable() Element                   { return e.set("selectable", true) }
func (e Element) Spans(spans []rune.Span) Element       { return e.typography("spans", spans) }
func (e Element) PlaceholderColor(color string) Element { return e.set("placeholder_color", color) }
func (e Element) CaretColor(color string) Element       { return e.set("caret_color", color) }
func (e Element) SelectionColor(color string) Element   { return e.set("selection_color", color) }
func (e Element) SingleLine(v bool) Element             { return e.set("single_line", v) }
func (e Element) ReturnInsertsNewline() Element         { return e.set("return_inserts_newline", true) }
func (e Element) ReadOnly(v bool) Element               { return e.set("read_only", v) }
func (e Element) Secure() Element                       { return e.set("secure", true) }

func (e Element) Label(label string) Element         { return e.set("label", label) }
func (e Element) Heading() Element                   { return e.set("role", "heading") }
func (e Element) Status() Element                    { return e.set("role", "status") }
func (e Element) Switch(checked bool) Element        { return e.set("role", "switch").set("checked", checked) }
func (e Element) Selected(v bool) Element            { return e.set("selected", v) }
func (e Element) Disabled(v bool) Element            { return e.set("disabled", v) }
func (e Element) Modal() Element                     { return e.set("modal", true) }
func (e Element) WindowDrag(v bool) Element          { return e.set("window_drag", v) }
func (e Element) ScrollVertical() Element            { return e.set("scroll", "vertical") }
func (e Element) ScrollHorizontal() Element          { return e.set("scroll", "horizontal") }
func (e Element) StickBottom() Element               { return e.set("scroll", "vertical_stick_bottom") }
func (e Element) VirtualRowHeight(v float32) Element { return e.set("virtual_row_height", v) }
func (e Element) HorizontalDrag() Element            { return e.set("drag_axis", "horizontal") }

// These subscriptions route events to the app's global event handler.
func (e Element) TrackScroll() Element     { return e.set("on_scroll", true) }
func (e Element) TrackFocus() Element      { return e.set("on_focus", true) }
func (e Element) TrackViewport() Element   { return e.set("on_viewport", true) }
func (e Element) TrackLifecycle() Element  { return e.set("on_lifecycle", true) }
func (e Element) TrackBack(v bool) Element { return e.set("on_back", v) }
func (e Element) Shortcuts(keys ...string) Element {
	return e.set("on_key", true).set("shortcuts", keys)
}

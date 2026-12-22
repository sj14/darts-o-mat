package camui

import (
	"context"
	"errors"
	"image"
	"math"
	"net/url"
	"slices"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/cam/camapp"
	"github.com/sj14/darts-o-mat/internal/cam/vision"
	"github.com/sj14/darts-o-mat/internal/common/buildinfo"
	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/common/i18n"
	"github.com/sj14/darts-o-mat/internal/common/update"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
	"github.com/sj14/htmlements/svg"
)

// boardNav is what the pages of a board need to switch between the boards.
type boardNav struct {
	Boards  []camapp.Board // all, in order
	Current int            // ID of the board the page is about
}

// Board returns the current board.
func (n boardNav) Board() camapp.Board {
	i := slices.IndexFunc(n.Boards, func(b camapp.Board) bool { return b.ID == n.Current })
	if i < 0 {
		return camapp.Board{}
	}
	return n.Boards[i]
}

type OverviewModel struct {
	boardNav
	Dir    string // of the configuration
	Status camapp.Status
	// Cameras and Events are the board's own.
	Cameras []CameraModel
	Events  []EventModel // newest first
	// Error is why the last action on the board failed, e.g. the fine calibration.
	Error string
	// SlowJPEG is whether a camera's frames are decoded without libjpeg-turbo.
	SlowJPEG bool
}

type EventModel struct {
	ID      int
	BoardID int
	Time    string
	Takeout bool
	Label   string          // the scored dart
	Board   dartboard.Point // fused position in mm
	Located bool            // whether the cameras found the dart's position (see vision.Event)
	Cameras []CameraPoint   // the cameras that found the dart
	// AllCameras lists every camera, for the images.
	AllCameras []CameraPoint
	// Game is the game the server entered it in, ReportErr why it didn't. While Sending
	// the server hasn't answered yet, ReportErr is then why the last try failed.
	Game      int64
	ReportErr string
	Sending   bool
}

type CameraPoint struct {
	Index int
	Name  string
	Board dartboard.Point
	Label string
	// Radial and Tangential are the camera's resolution at the dart (px/mm), Hidden
	// that it may not see the tip (see vision.Tip).
	Radial, Tangential float64
	Hidden             bool
}

type CheckModel struct {
	Name                       string
	BoardID                    int
	Error                      string
	Matches                    int
	RMS                        float64
	Good, Fair, Poor, Outliers int
	Found, Searched            int  // features found in the image and searched for
	Wrong                      bool // too few features found: the grid doesn't fit
}

type DevicesModel struct {
	// boardNav's current board is the one preselected for new cameras.
	boardNav
	Devices []camapp.Device
	Error   string
}

type SettingsModel struct {
	Boards []camapp.Board // all, as saved, for the tabs
	// Board is what the form shows: its settings as saved, or as entered if they
	// couldn't be saved.
	Board camapp.Board
	Saved bool
	Error string
}

type CameraModel struct {
	Name        string
	BoardID     int
	DeviceName  string
	DeviceModel string
	Device      string // ID of the device in use
	Open        bool
	Calibrated  bool
	OtherSize   string // the frame size it was calibrated on, if that's not the current one
	Problem     string
	Scale       string // pixels per board millimetre, if calibrated
	Size        string // of its frames, if it is open
	Small       bool   // its frames are much smaller than the wanted size
}

type CalibrateModel struct {
	Name      string
	BoardID   int
	Auto      bool // the first click is the one on the double of the 20, not a wire crossing
	Points    int  // clicked so far
	MinPoints int
	Target    *[2]uint8 // the next point to click, nil when all were offered
	Bounds    image.Rectangle
	Error     string
}

// eventFrameURL is the download of a camera's whole frame before or after an event.
func eventFrameURL(id, camera int, kind string) string {
	return "/event/" + strconv.Itoa(id) + "/cam/" + strconv.Itoa(camera) + "/" + kind + ".jpg"
}

func boardURL(id int) string {
	return "/board/" + strconv.Itoa(id)
}

func devicesURL(board int) string {
	return "/devices?board=" + strconv.Itoa(board)
}

func boardActionURL(id int, action string) string {
	return boardURL(id) + "/" + action
}

func camURL(name, suffix string) string {
	return "/cam/" + name + suffix
}

func snapshotURL(id string) string {
	return "/devices/snapshot.jpg?id=" + url.QueryEscape(id)
}

// boardField is the name of a board's field in the settings form.
func boardField(id int, field string) string {
	return "board." + strconv.Itoa(id) + "." + field
}

func sizeValue(w, h int) string {
	return strconv.Itoa(w) + "x" + strconv.Itoa(h)
}

// numberField is an input of the detection's thresholds in the settings.
type numberField struct {
	Name, Label, Unit, Hint, Value, Step string
}

func dec(f float64) string {
	return strconv.FormatFloat(f, 'f', 2, 64)
}

// detectionFields are the detection's thresholds, as fields of the settings form.
func detectionFields(t Texts, o vision.WatchOptions) []numberField {
	d := o.Detect
	return []numberField{
		{"diff_threshold", t.DiffThreshold(), "0–255", t.DiffThresholdHint(), strconv.Itoa(int(d.DiffThreshold)), "1"},
		{"weak_threshold", t.WeakThreshold(), "0–255", t.WeakThresholdHint(), strconv.Itoa(int(d.WeakThreshold)), "1"},
		{"blur", t.Blur(), "mm", t.BlurHint(), dec(d.Blur), "0.01"},
		{"min_area", t.MinArea(), "mm²", t.MinAreaHint(), dec(d.MinArea), "0.01"},
		{"min_speck", t.MinSpeck(), "mm²", t.MinSpeckHint(), dec(d.MinSpeck), "0.01"},
		{"min_elongation", t.MinElongation(), t.LengthToWidth(), t.MinElongationHint(), dec(d.MinElongation), "0.1"},
		{"gap", t.Gap(), "mm", t.GapHint(), dec(d.Gap), "0.01"},
		{"axis_distance", t.AxisDistance(), "mm", t.AxisDistanceHint(), dec(d.AxisDistance), "0.01"},
		{"tip_shift", t.TipShift(), "mm", t.TipShiftHint(), dec(d.TipShift), "0.01"},
		{"sample_step", t.SampleStep(), "mm", t.SampleStepHint(), dec(o.SampleStep), "0.01"},
		{"motion_threshold", t.MotionThreshold(), "0–255", t.MotionThresholdHint(), strconv.Itoa(int(o.MotionThreshold)), "1"},
		{"motion_area", t.MotionArea(), "mm²", t.MotionAreaHint(), dec(o.MotionArea), "0.01"},
		{"stable_frames", t.StableFrames(), t.Frames(), t.StableFramesHint(), strconv.Itoa(o.StableFrames), "1"},
		{"takeout_area", t.TakeoutArea(), "mm²", t.TakeoutAreaHint(), dec(o.TakeoutArea), "0.01"},
	}
}

// statusText says what the detection is doing.
func statusText(t Texts, s camapp.Status) string {
	switch {
	case s.Running:
		return t.DetectionRunning(s.Cameras)
	case errors.Is(s.Err, camapp.ErrNoCalibratedCamera):
		return t.DetectionWaiting()
	case s.Err != nil:
		return t.DetectionStopped(s.Err.Error())
	}
	return t.DetectionOff()
}

// layout is the frame of every page; board is the one the page belongs to, whose pages
// the navigation leads to.
func layout(ctx context.Context, title string, board int, content m.Component) m.Component {
	t := T(ctx)
	var release m.Component = m.Fragment()
	if v, ok := update.Available(); ok {
		release = h.A{
			Href:   buildinfo.ProjectURL + "/releases/latest",
			Class:  "ml-3 font-semibold text-amber-300 hover:text-amber-200",
			Target: "_blank",
			Rel:    "noopener",
			Text:   t.NewVersion(v),
		}
	}
	return m.Fragment(
		h.Doctype(),
		h.HTML{Lang: string(i18n.From(ctx)), Class: "dark"}.With(
			h.Head{}.With(
				h.Meta{Charset: "utf-8"},
				h.Meta{Name: "viewport", Content: "width=device-width, initial-scale=1"},
				h.Title{Text: title + " · darts-o-cam"},
				h.Link{Rel: "icon", Href: "/static/favicon.svg", Type: "image/svg+xml"},
				h.Link{Rel: "stylesheet", Href: "/static/tailwind.css"},
				h.Script{Src: "/static/htmx.min.js"},
				h.Script{Src: "/static/htmx-ext-sse.min.js"},
				h.Script{Src: "/static/calibration.js", Defer: true},
			),
			h.Body{Class: "min-h-screen text-white antialiased"}.With(
				h.Header{Class: "border-b border-white/10 bg-pub-950/80"}.With(
					h.Div{Class: "mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-3"}.With(
						h.A{Href: "/", Class: "font-display text-2xl font-extrabold uppercase tracking-wide"}.With(
							h.Text("📷 darts"),
							h.Span{Class: "text-board-red", Text: "-o-"},
							h.Text("cam"),
						),
						h.Nav{Class: "flex flex-wrap items-center gap-1 text-sm font-semibold"}.With(
							h.A{
								Href:  boardURL(board),
								Class: "rounded-lg px-3 py-1.5 text-white/70 hover:bg-white/10 hover:text-white",
								Text:  t.NavCameras(),
							},
							h.A{
								Href:  devicesURL(board),
								Class: "rounded-lg px-3 py-1.5 text-white/70 hover:bg-white/10 hover:text-white",
								Text:  t.NavAddCamera(),
							},
							h.A{
								Href:  boardActionURL(board, "settings"),
								Class: "rounded-lg px-3 py-1.5 text-white/70 hover:bg-white/10 hover:text-white",
								Text:  t.NavSettings(),
							},
						),
					),
				),
				h.Main{Class: "mx-auto max-w-6xl px-4 py-6 pb-16"}.With(content),
				h.Footer{Class: "mx-auto max-w-6xl px-4 pb-8 text-center text-xs text-white/40"}.With(
					h.A{Href: buildinfo.ProjectURL, Class: "hover:text-white/70", Target: "_blank", Rel: "noopener"}.With(
						h.Text("darts-o-cam "),
						h.Text(buildinfo.Version()),
					),
					release,
				),
			),
		),
	)
}

func title(text string) m.Component {
	return h.H1{
		Class: "mb-3 font-display text-4xl font-extrabold uppercase tracking-wide text-board-cream sm:text-5xl",
		Text:  text,
	}
}

func sectionTitle(text string) m.Component {
	return h.H2{Class: "mt-8 mb-3 font-display text-2xl font-extrabold uppercase tracking-wide text-board-cream", Text: text}
}

func errorAlert(msg string) m.Component {
	if msg != "" {
		return h.Div{
			Class: "mb-4 rounded-2xl border border-board-red/50 bg-board-red/15 px-4 py-3 text-red-200",
			Role:  "alert",
			Text:  msg,
		}
	}
	return m.Fragment()
}

func badge(text, colors string) m.Component {
	return h.Span{
		Class: h.Classes("rounded-full px-2.5 py-0.5 text-xs font-semibold uppercase tracking-wider", colors),
		Text:  text,
	}
}

func backLink(t Texts, href string) m.Component {
	return h.P{Class: "mt-6"}.With(
		h.A{Href: href, Class: linkClass}.With(
			h.Text("← "),
			h.Text(t.Back()),
		),
	)
}

// boardTabs switches between the boards; with only one there is nothing to choose.
func boardTabs(boards []camapp.Board, current int, page string) m.Component {
	if len(boards) > 1 {
		var links []m.Component
		for _, b := range boards {
			links = append(links, h.A{
				Href:  boardURL(b.ID) + page,
				Class: h.Classes(btnSmall, h.ClassIf(b.ID == current, btnPrimary), h.ClassIf(b.ID != current, btnSecondary)),
				Text:  b.Name,
			},
			)
		}
		return h.Nav{Class: "mb-4 flex flex-wrap gap-2"}.With(links...)
	}
	return m.Fragment()
}

func notice(text, colors string) m.Component {
	return h.Div{Class: h.Classes("mb-4 rounded-2xl border px-4 py-3", colors), Role: "status", Text: text}
}

func Overview(model OverviewModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var toggle m.Component
		if model.Status.Running || model.Status.Err != nil {
			toggle = m.Fragment(
				h.Input{Type: h.InputHidden, Name: "on", Value: new("false")},
				h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, btnSmall), Text: t.TurnDetectionOff()},
			)
		} else {
			toggle = m.Fragment(
				h.Input{Type: h.InputHidden, Name: "on", Value: new("true")},
				h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnPrimary, btnSmall), Text: t.TurnDetectionOn()},
			)
		}
		var reporting m.Component
		if model.Status.Reporting {
			reporting = h.Span{Class: "text-white/70"}.With(
				h.Text(t.ThrowsGoTo()),
				h.Text(" "),
				h.Strong{Class: "text-white", Text: model.Board().Server},
				h.Text("."),
			)
		} else {
			reporting = h.Span{Class: "text-white/70"}.With(
				h.Text(t.NotConnectedBefore()),
				h.A{Href: boardActionURL(model.Current, "settings"), Class: linkClass, Text: t.NavSettings()},
				h.Text(t.NotConnectedAfter()),
			)
		}
		var cameraList m.Component
		if len(model.Cameras) == 0 {
			cameraList = notice(t.NoCameras(), "border-amber-400/50 bg-amber-400/10 text-amber-200")
		} else {
			cameraList = m.Fragment(
				h.P{Class: "mb-4 max-w-3xl text-white/60"}.With(
					h.Text(t.CalibrateHintBefore()),
					h.Text(" "),
					h.Strong{Class: "text-white", Text: t.EmptyBoard()},
					h.Text(t.CalibrateHintAfter()+" "),
					h.A{Href: boardURL(model.Current), Class: linkClass, Text: t.RefreshImages()},
				),
				h.Form{
					Method: h.MethodPost,
					Action: boardActionURL(model.Current, "reconnect"),
					Class:  "mb-4 flex flex-wrap items-center gap-3",
				}.With(
					h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, btnSmall), Text: t.Reconnect()},
					h.Span{Class: "text-sm text-white/50", Text: t.ReconnectHint()},
				),
			)
		}
		// The list swaps itself whenever darts-o-cam detects something (Server-Sent Events).
		return layout(ctx, t.NavCameras(), model.Current, m.Fragment(
			boardTabs(model.Boards, model.Current, ""),
			title(t.NavCameras()),
			errorAlert(model.Error),
			h.Div{Class: "mb-6 flex max-w-3xl flex-col gap-3 rounded-3xl border border-white/10 bg-pub-900/80 p-4"}.With(
				h.Div{Class: "flex flex-wrap items-center justify-between gap-3"}.With(
					h.Span{
						Class: h.Classes(
							h.ClassIf(model.Status.Running, "text-emerald-300"),
							h.ClassIf(!model.Status.Running, "text-amber-300"),
						),
						Text: statusText(t, model.Status),
					},
					h.Form{Method: h.MethodPost, Action: boardActionURL(model.Current, "detect")}.With(toggle),
				),
				reporting,
			),
			m.If(model.SlowJPEG, notice(t.SlowJPEG(), "border-amber-400/50 bg-amber-400/10 text-amber-200")),
			cameraList,
			h.Div{Class: "grid gap-6 md:grid-cols-2"}.With(m.For(model.Cameras, func(c CameraModel) m.Component { return cameraCard(t, c) })),
			sectionTitle(t.LatestDetections()),
			h.Div{
				Ext: m.Attrs(
					htmx.Attrs{Ext: "sse"},
					htmx.SSE{Connect: boardActionURL(model.Current, "events/stream"), Swap: "events"},
				),
			}.With(
				eventList(t, model.Events),
			),
			h.P{Class: "mt-8 text-sm text-white/40", Text: t.ConfigHint(model.Dir)},
		))
	})
}

func cameraCard(t Texts, c CameraModel) m.Component {
	var preview m.Component = m.Fragment()
	if c.Open {
		preview = h.Img{Src: camURL(c.Name, "/frame.jpg"), Class: "w-full", Alt: t.ImageOf(c.Name)}
	}
	device := c.DeviceName
	if c.DeviceModel != "" {
		device += " (" + c.DeviceModel + ")"
	}
	if c.Size != "" {
		device += " · " + c.Size
	}
	var calibration m.Component
	if c.Calibrated {
		calibration = h.Span{Class: "flex items-center gap-2"}.With(
			h.Span{Class: "text-sm text-white/40", Title: t.PixelsPerMM(), Text: c.Scale + " px/mm"},
			badge(t.Calibrated(), "bg-board-green/25 text-emerald-300"),
		)
	} else {
		calibration = badge(t.NotCalibrated(), "bg-amber-400/20 text-amber-300")
	}
	var actions m.Component = m.Fragment()
	if c.Open {
		var startLabel m.Component
		if c.Calibrated {
			startLabel = h.Text(t.Recalibrate())
		} else {
			startLabel = h.Text(t.Calibrate())
		}
		var checks m.Component = m.Fragment()
		if c.Calibrated {
			checks = m.Fragment(
				h.A{Href: camURL(c.Name, "/check"), Class: btnSecondary, Text: t.CheckGrid()},
				h.Form{Method: h.MethodPost, Action: camURL(c.Name, "/refine")}.With(
					h.Button{Type: h.ButtonSubmit, Class: btnSecondary, Text: t.RefineOnly()},
				),
			)
		}
		actions = m.Fragment(
			h.Form{Method: h.MethodPost, Action: camURL(c.Name, "/start")}.With(
				h.Button{Type: h.ButtonSubmit, Class: btnPrimary}.With(startLabel),
			),
			checks,
		)
	}
	return h.Div{Class: "overflow-hidden rounded-3xl border border-white/10 bg-pub-900/80 shadow-xl shadow-black/30"}.With(
		preview,
		h.Div{Class: "flex flex-col gap-3 p-4"}.With(
			h.Div{Class: "flex items-center justify-between gap-2"}.With(
				h.Span{}.With(
					h.Span{Class: "font-display text-2xl font-semibold uppercase", Text: c.Name},
					h.Text(" "), h.Span{Class: "text-sm text-white/40", Text: device},
				),
				calibration,
			),
			m.If(c.Problem != "", h.P{Class: "text-sm text-red-300", Text: c.Problem}),
			m.If(c.Small, h.P{Class: "text-sm text-amber-300", Text: t.SmallFrames(c.Size)}),
			m.If(c.OtherSize != "", h.P{Class: "text-sm text-amber-300", Text: t.CalibratedForOtherSize(c.OtherSize)}),
			h.Div{Class: "flex flex-wrap gap-2"}.With(
				actions,
				h.A{Href: camURL(c.Name, "/remove"), Class: btnDanger, Text: t.Remove()},
			),
		),
	)
}

// eventList is the list of the latest detections, newest first.
func eventList(t Texts, events []EventModel) m.Component {
	if len(events) == 0 {
		return h.P{Class: "text-white/50", Text: t.NoEvents()}
	} else {
		var items []m.Component
		for _, e := range events {
			var linkText m.Component
			if e.Takeout {
				linkText = h.Span{Class: "text-white/50", Text: t.DartsPulledOut()}
			} else {
				linkText = h.Span{}.With(
					h.Span{Class: "font-display text-2xl font-extrabold", Text: e.Label},
					h.Text(" "),
					h.Span{Class: "text-sm text-white/40", Text: t.NCameras(len(e.Cameras))},
				)
			}
			items = append(items, h.Li{}.With(
				h.A{
					Href:  "/event/" + strconv.Itoa(e.ID),
					Class: "flex flex-wrap items-center justify-between gap-2 rounded-2xl px-3 py-2 transition hover:bg-white/5",
				}.With(
					h.Span{Class: "tabular-nums text-white/50", Text: e.Time},
					linkText,
					reportResult(t, e),
				),
			))
		}
		return h.Ul{Class: "flex flex-col gap-1"}.With(items...)
	}
}

// reportResult shows what the server did with a detection.
func reportResult(t Texts, e EventModel) m.Component {
	if e.Sending && e.ReportErr != "" {
		return h.Span{Class: "text-sm text-amber-300", Text: t.Resending(e.ReportErr)}
	} else if e.Sending {
		return h.Span{Class: "text-sm text-white/50", Text: t.Sending()}
	} else if e.ReportErr != "" {
		return h.Span{Class: "text-sm text-red-300", Text: t.NotReported(e.ReportErr)}
	} else if e.Game != 0 {
		return h.Span{Class: "text-sm text-emerald-300", Text: t.ReportedInGame(strconv.FormatInt(e.Game, 10))}
	}
	return m.Fragment()
}

func RemovePage(c CameraModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		return layout(ctx, t.RemoveTitle(c.Name), c.BoardID, m.Fragment(
			title(t.RemoveQuestion(c.Name)),
			h.P{Class: "mb-4 max-w-3xl text-white/70", Text: t.RemoveHint()},
			h.Div{Class: "flex items-center gap-3"}.With(
				h.Form{Method: h.MethodPost, Action: camURL(c.Name, "/remove")}.With(
					h.Button{Type: h.ButtonSubmit, Class: btnDanger, Text: t.Remove()},
				),
				h.A{Href: boardURL(c.BoardID), Class: linkClass, Text: t.Cancel()},
			),
		))
	})
}

// clickImage is the camera image to click on: the click goes to the server as the position
// in the image's own pixels (click.x, click.y), whatever size the image is shown in. They
// are worked out from the click and the image's position on the page rather than taken from
// an image input, which in some web views gets them wrong with a scrolled or resized page.
// The image has its full size, so the form scrolls instead.
func clickImage(t Texts, action, src string, bounds image.Rectangle) m.Component {
	return h.Form{
		ID:     "frame",
		Method: h.MethodPost,
		Action: action,
		Class:  "scroll-mt-48 overflow-auto rounded-2xl border border-white/10",
	}.With(
		h.Input{Type: h.InputHidden, Name: "click.x"},
		h.Input{Type: h.InputHidden, Name: "click.y"},
		h.Img{
			Src:    src,
			Width:  new(uint(bounds.Dx())),
			Height: new(uint(bounds.Dy())),
			Class:  "max-w-none cursor-crosshair",
			Alt:    t.ClickImage(),
		},
	)
}

func Calibrate(model CalibrateModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var instructions m.Component
		if model.Auto {
			// One click on the double of the 20 is enough, the rest is found (vision.AutoCalibrate).
			instructions = m.Fragment(
				h.Div{Class: stickyBar}.With(
					h.Div{Class: "mb-3 rounded-2xl border border-sky-400/50 bg-sky-400/10 px-4 py-3"}.With(
						h.Div{Class: "font-semibold", Text: t.AutoTap()},
						h.Div{Class: "text-sm text-white/60", Text: t.AutoTapHint()},
					),
					h.Div{Class: "flex flex-wrap gap-2"}.With(
						h.Form{Method: h.MethodPost, Action: camURL(model.Name, "/manual")}.With(
							h.Button{Type: h.ButtonSubmit, Class: btnSecondary, Text: t.ByHand()},
						),
						h.Form{Method: h.MethodPost, Action: camURL(model.Name, "/start")}.With(
							h.Button{Type: h.ButtonSubmit, Class: btnDanger, Text: t.StartOver()},
						),
						h.A{Href: boardURL(model.BoardID), Class: btnSecondary, Text: t.Cancel()},
					),
				),
				clickImage(t, camURL(model.Name, "/auto"), camURL(model.Name, "/clicked.jpg?n=0"), model.Bounds),
			)
		} else {
			var target m.Component
			if model.Target != nil {
				target = m.Fragment(
					h.Div{Class: "font-semibold"}.With(
						h.Text(t.ClickBefore()+" "),
						h.Span{
							Class: "rounded-md bg-board-cream px-2 font-display text-xl font-extrabold text-pub-950",
							Text:  strconv.Itoa(int(model.Target[0])),
						},
						h.Text(" "),
						h.Text(t.And()+" "),
						h.Span{
							Class: "rounded-md bg-board-cream px-2 font-display text-xl font-extrabold text-pub-950",
							Text:  strconv.Itoa(int(model.Target[1])),
						},
						h.Text(" "+t.ClickAfter()),
					),
					h.Div{Class: "text-sm text-white/60", Text: t.ClickHint()},
				)
			} else {
				target = h.Div{Class: "font-semibold", Text: t.AllPointsDone()}
			}
			var skip m.Component = m.Fragment()
			if model.Target != nil {
				skip = h.Form{Method: h.MethodPost, Action: camURL(model.Name, "/skip")}.With(
					h.Button{Type: h.ButtonSubmit, Class: btnSecondary, Text: t.Skip()},
				)
			}
			instructions = m.Fragment(
				h.Div{Class: stickyBar}.With(
					h.Div{Class: "mb-3 rounded-2xl border border-sky-400/50 bg-sky-400/10 px-4 py-3"}.With(
						target,
						h.Div{Class: "mt-1 text-sm text-white/60", Text: t.PointsSet(model.Points, model.MinPoints)},
					),
					h.Div{Class: "flex flex-wrap gap-2"}.With(
						skip,
						h.Form{Method: h.MethodPost, Action: camURL(model.Name, "/finish")}.With(
							h.Button{Type: h.ButtonSubmit, Class: btnPrimary, Disabled: model.Points < model.MinPoints, Text: t.FinishCalibration()},
						),
						h.Form{Method: h.MethodPost, Action: camURL(model.Name, "/start")}.With(
							h.Button{Type: h.ButtonSubmit, Class: btnDanger, Text: t.StartOver()},
						),
						h.A{Href: boardURL(model.BoardID), Class: btnSecondary, Text: t.Cancel()},
					),
				),
				clickImage(t, camURL(model.Name, "/point"), camURL(model.Name, "/clicked.jpg?n="+strconv.Itoa(model.Points)), model.Bounds),
			)
		}
		return layout(ctx, t.CalibrateTitle(model.Name), model.BoardID, m.Fragment(
			title(t.CalibrateHeading(model.Name)),
			errorAlert(model.Error),
			instructions,
		))
	})
}

func Check(model CheckModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var result m.Component
		if model.Error != "" {
			result = errorAlert(model.Error)
		} else {
			var warning m.Component = m.Fragment()
			if model.Wrong {
				warning = h.Div{
					Class: "mb-4 max-w-3xl rounded-2xl border border-board-red/50 bg-board-red/15 px-4 py-3 text-red-200",
					Role:  "alert",
				}.With(
					h.P{Class: "mb-3"}.With(
						h.Strong{Text: t.GridWrongTitle()},
						h.Text(" "),
						h.Text(t.GridWrong(model.Found, model.Searched)),
						h.Text(" "+t.GridWrongHint()),
					),
					h.Form{Method: h.MethodPost, Action: camURL(model.Name, "/start")}.With(
						h.Button{Type: h.ButtonSubmit, Class: btnPrimary, Text: t.Recalibrate()},
					),
				)
			}
			result = m.Fragment(
				warning,
				h.P{Class: "mb-4 max-w-3xl text-white/70", Text: t.CheckExplanation()},
				h.Div{Class: "mb-4 flex flex-wrap items-center gap-3"}.With(
					h.Span{}.With(
						badge(strconv.Itoa(model.Good), "bg-board-green/25 text-emerald-300"),
						h.Text(" ≤ 1 px"),
					),
					h.Span{}.With(
						badge(strconv.Itoa(model.Fair), "bg-amber-400/20 text-amber-300"),
						h.Text(" ≤ 2 px"),
					),
					h.Span{}.With(
						badge(strconv.Itoa(model.Poor), "bg-board-red/25 text-red-300"),
						h.Text(" "+t.FurtherOff()),
					),
					h.Span{}.With(
						badge(strconv.Itoa(model.Outliers), "bg-board-red/25 text-red-300"),
						h.Text(" "+t.Discarded()),
					),
					h.Span{Class: "text-white/50", Text: t.MeanDeviation(t.Number(model.RMS, 2))},
				),
				h.P{Class: "mb-4 text-sm text-white/50", Text: t.OnlyACheck()},
				h.Div{Class: "overflow-auto rounded-2xl border border-white/10"}.With(
					h.Img{Src: camURL(model.Name, "/features.jpg"), Class: "max-w-none", Alt: t.FoundFeatures()},
				),
			)
		}
		return layout(ctx, t.CheckTitle(model.Name), model.BoardID, m.Fragment(
			title(t.CheckHeading(model.Name)),
			result,
			backLink(t, boardURL(model.BoardID)),
		))
	})
}

func EventPage(model EventModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var heading m.Component
		if model.Takeout {
			heading = h.Text(t.DartsPulledOut())
		} else {
			heading = h.Text(model.Label)
		}
		var trace m.Component = m.Fragment()
		if !model.Takeout {
			// Computed only on request: it costs as much as the detection.
			trace = h.P{Class: "mb-4"}.With(
				h.A{Href: "/event/" + strconv.Itoa(model.ID) + "/trace", Class: h.Classes(btnSecondary, btnSmall)}.With(
					h.Text("🔍 "),
					h.Text(t.TraceTitle()),
				),
			)
		}
		var location m.Component = m.Fragment()
		if !model.Takeout && model.Located {
			var rows []m.Component
			for _, c := range model.Cameras {
				rows = append(rows, h.Tr{}.With(
					h.Td{Class: "py-2"}.With(
						h.Span{Style: &h.Style{Color: cameraColor(c.Index)}, Text: "●"},
						h.Text(" "),
						h.Text(c.Name),
					),
					h.Td{Class: "py-2 text-right"}.With(
						h.Text(t.Number(c.Board.X, 1)),
						h.Text("; "),
						h.Text(t.Number(c.Board.Y, 1)),
					),
					h.Td{Class: "py-2 text-right", Text: t.Number(c.Board.Radius(), 1)},
					h.Td{Class: "py-2 text-right"}.With(
						h.Text(t.Number(c.Radial, 1)),
						h.Text(" "),
						h.Text("/ "),
						h.Text(t.Number(c.Tangential, 1)),
					),
					h.Td{Class: "py-2 pl-3"}.With(
						h.Text(c.Label),
						m.If(c.Hidden, h.Span{Class: "text-white/40", Text: " " + t.Hidden()}),
					),
				))
			}
			location = h.Div{Class: "mb-6 grid items-start gap-6 md:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]"}.With(
				boardSketch(model),
				h.Div{Class: "rounded-3xl border border-white/10 bg-pub-900/80 p-5"}.With(
					h.Table{Class: "w-full text-sm tabular-nums"}.With(
						h.Thead{Class: "text-left text-xs uppercase tracking-wider text-white/50"}.With(
							h.Tr{}.With(
								h.Th{Class: "py-2", Text: t.Camera()},
								h.Th{Class: "py-2 text-right", Text: t.PositionMM()},
								h.Th{Class: "py-2 text-right", Text: t.DistanceToCenter()},
								h.Th{Class: "py-2 text-right", Text: t.Resolution()},
								h.Th{Class: "py-2 pl-3", Text: t.Field()},
							),
						),
						h.Tbody{Class: "divide-y divide-white/5"}.With(
							m.Fragment(rows...),
							h.Tr{Class: "font-bold"}.With(
								h.Td{Class: "py-2", Text: t.Result()},
								h.Td{Class: "py-2 text-right"}.With(
									h.Text(t.Number(model.Board.X, 1)),
									h.Text("; "),
									h.Text(t.Number(model.Board.Y, 1)),
								),
								h.Td{Class: "py-2 text-right", Text: t.Number(model.Board.Radius(), 1)},
								h.Td{},
								h.Td{Class: "py-2 pl-3 text-amber-300", Text: model.Label},
							),
						),
					),
					h.P{Class: "mt-3 text-sm text-white/50", Text: t.EventExplanation()},
				),
			)
		}
		var frames []m.Component
		for _, c := range model.AllCameras {
			frames = append(frames, h.Div{}.With(
				h.Div{Class: "mb-1 flex items-center justify-between gap-2"}.With(
					h.Span{Class: "font-semibold"}.With(
						h.Span{Style: &h.Style{Color: cameraColor(c.Index)}, Text: "●"},
						h.Text(" "),
						h.Text(c.Name),
					),
					h.Span{Class: "flex gap-3 text-sm"}.With(
						h.A{Href: eventFrameURL(model.ID, c.Index, "before"), Class: linkClass, Text: t.Before()},
						h.A{Href: eventFrameURL(model.ID, c.Index, "after"), Class: linkClass, Text: t.After()},
					),
				),
				h.Img{
					Src:   "/event/" + strconv.Itoa(model.ID) + "/cam/" + strconv.Itoa(c.Index) + ".jpg",
					Class: "w-full rounded-2xl border border-white/10",
					Alt:   t.ImageOf(c.Name),
				},
			))
		}
		return layout(ctx, t.DetectionTitle(), model.BoardID, m.Fragment(
			h.H1{Class: "mb-4 font-display text-4xl font-extrabold uppercase tracking-wide text-board-cream sm:text-5xl"}.With(
				h.Span{Class: "text-white/40"}.With(
					h.Text(model.Time),
					h.Text(": "),
				),
				heading,
			),
			trace,
			m.If(!model.Takeout && !model.Located, notice(t.UnlocatedNotice(), "border-white/15 bg-white/5 text-white/70")),
			location,
			h.Div{Class: "grid gap-4 md:grid-cols-3"}.With(frames...),
			backLink(t, boardURL(model.BoardID)),
		))
	})
}

// boardSketch draws the board from the front with the positions seen by each camera
// and the result, zoomed to the area around the dart.
func boardSketch(model EventModel) m.Component {
	stroke := sketchStroke(model)
	var rings []m.Component
	for _, r := range []float64{dartboard.DoubleOuterRadius, dartboard.DoubleInnerRadius, dartboard.TripleOuterRadius, dartboard.TripleInnerRadius, dartboard.BullRadius, dartboard.BullseyeRadius} {
		rings = append(rings, svg.Circle{CX: "0", CY: "0", R: num(r), Fill: "none", Stroke: "#888", StrokeWidth: num(stroke)})
	}
	var segments []m.Component
	for i := range 20 {
		a := (float64(i) + 0.5) * dartboard.SegmentAngle
		p1, p2 := dartboard.Polar(dartboard.BullRadius, a), dartboard.Polar(dartboard.DoubleOuterRadius, a)
		t := dartboard.Polar(185, float64(i)*dartboard.SegmentAngle)
		segments = append(segments, svg.Line{X1: num(p1.X), Y1: num(-p1.Y), X2: num(p2.X), Y2: num(-p2.Y), Stroke: "#888", StrokeWidth: num(stroke)},
			svg.Text{
				X:                num(t.X),
				Y:                num(-t.Y),
				Fill:             "#ccc",
				FontSize:         "14",
				TextAnchor:       "middle",
				DominantBaseline: "middle",
				Text:             strconv.Itoa(int(dartboard.Segments[i])),
			},
		)
	}
	var points []m.Component
	for _, c := range model.Cameras {
		points = append(points, svg.Circle{CX: num(c.Board.X), CY: num(-c.Board.Y), R: num(stroke * 4), Fill: cameraColor(c.Index)})
	}
	s := stroke * 6
	return svg.SVG{ViewBox: sketchViewBox(model), Class: "aspect-square w-full rounded-3xl border border-white/10 bg-pub-900"}.With(
		m.Fragment(rings...),
		m.Fragment(segments...),
		m.Fragment(points...),
		svg.Line{
			X1:          num(model.Board.X - s),
			Y1:          num(-model.Board.Y - s),
			X2:          num(model.Board.X + s),
			Y2:          num(-model.Board.Y + s),
			Stroke:      "#fff",
			StrokeWidth: num(stroke * 1.5),
		},
		svg.Line{
			X1:          num(model.Board.X - s),
			Y1:          num(-model.Board.Y + s),
			X2:          num(model.Board.X + s),
			Y2:          num(-model.Board.Y - s),
			Stroke:      "#fff",
			StrokeWidth: num(stroke * 1.5),
		},
	)
}

// sketchSize is the width of the board area shown, in mm: enough to see the dart's field.
func sketchSize(m EventModel) float64 {
	spread := 0.0
	for _, c := range m.Cameras {
		spread = max(spread, math.Hypot(c.Board.X-m.Board.X, c.Board.Y-m.Board.Y))
	}
	return max(60, 4*spread)
}

func sketchViewBox(m EventModel) string {
	size := sketchSize(m)
	return num(m.Board.X-size/2) + " " + num(-m.Board.Y-size/2) + " " + num(size) + " " + num(size)
}

func sketchStroke(m EventModel) float64 {
	return sketchSize(m) / 300
}

var cameraColors = []string{"#ff5a5a", "#4cc3ff", "#ffd23f", "#8bff6b", "#d78bff"}

func cameraColor(i int) string {
	return cameraColors[i%len(cameraColors)]
}

func num(f float64) string {
	return strconv.FormatFloat(f, 'f', 2, 64)
}

func Devices(model DevicesModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var devices []m.Component
		for _, d := range model.Devices {
			var deviceModel m.Component = m.Fragment()
			if d.Model != "" {
				deviceModel = h.Span{Class: "text-sm text-white/40"}.With(
					h.Text(" ("),
					h.Text(d.Model),
					h.Text(")"),
				)
			}
			var action m.Component
			if d.Camera != "" {
				action = badge(t.OnBoardAs(d.Camera), "bg-board-green/25 text-emerald-300")
			} else {
				var boardChoice m.Component = m.Fragment()
				if len(model.Boards) > 1 {
					var options []m.Component
					for _, b := range model.Boards {
						options = append(options, h.Option{Value: new(strconv.Itoa(b.ID)), Selected: b.ID == model.Current, Text: b.Name})
					}
					boardChoice = h.Select{Name: "board", Class: inputClass, Aria: &h.Aria{Label: t.Board()}}.With(options...)
				} else if len(model.Boards) == 1 {
					boardChoice = h.Input{Type: h.InputHidden, Name: "board", Value: new(strconv.Itoa(model.Boards[0].ID))}
				}
				action = h.Form{Method: h.MethodPost, Action: "/devices/add", Class: "flex items-center gap-2"}.With(
					h.Input{Type: h.InputHidden, Name: "id", Value: new(d.ID)},
					boardChoice,
					h.Button{Type: h.ButtonSubmit, Class: btnPrimary, Text: t.AddDevice()},
				)
			}
			devices = append(devices, h.Div{Class: "overflow-hidden rounded-3xl border border-white/10 bg-pub-900/80 shadow-xl shadow-black/30"}.With(
				h.Img{
					Src:   snapshotURL(d.ID),
					Class: "aspect-video w-full bg-pub-800 object-cover",
					Alt:   t.ImageUnavailable(d.Name),
				},
				h.Div{Class: "flex flex-wrap items-center justify-between gap-3 p-4"}.With(
					h.Span{}.With(
						h.Span{Class: "font-display text-2xl font-semibold uppercase", Text: d.Name},
						deviceModel,
					),
					action,
				),
			))
		}
		return layout(ctx, t.NavAddCamera(), model.Current, m.Fragment(
			title(t.NavAddCamera()),
			h.P{Class: "mb-4 max-w-3xl text-white/60", Text: t.DevicesHint()},
			errorAlert(model.Error),
			h.Form{Method: h.MethodPost, Action: "/devices/refresh", Class: "mb-4 flex flex-wrap items-center gap-3"}.With(
				h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, btnSmall), Text: t.TakeNewImages()},
				h.Span{Class: "text-sm text-white/50", Text: t.WhichIsWhich()},
			),
			m.If(len(model.Devices) == 0 && model.Error == "", notice(t.NoDevices(), "border-amber-400/50 bg-amber-400/10 text-amber-200")),
			h.Div{Class: "grid gap-6 md:grid-cols-2"}.With(devices...),
			backLink(t, "/"),
		))
	})
}

func SettingsPage(model SettingsModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var sizes []m.Component
		for _, size := range Sizes {
			sizes = append(sizes, h.Option{
				Value:    new(sizeValue(size[0], size[1])),
				Selected: size[0] == model.Board.Width && size[1] == model.Board.Height,
			}.With(
				h.Text(strconv.Itoa(size[0])),
				h.Text(" "),
				h.Text("× "),
				h.Text(strconv.Itoa(size[1])),
			))
		}
		var detection []m.Component
		for _, f := range detectionFields(t, model.Board.Detection) {
			detection = append(detection, h.Label{Class: "flex flex-col gap-1"}.With(
				h.Span{Class: "font-semibold"}.With(
					h.Text(f.Label),
					h.Text(" "),
					h.Span{Class: "text-sm font-normal text-white/40"}.With(
						h.Text("("),
						h.Text(f.Unit),
						h.Text(")"),
					),
				),
				h.Input{Type: h.InputNumber, Name: f.Name, Value: new(f.Value), Step: f.Step, Min: "0", Class: inputClass},
				h.Span{Class: "text-sm text-white/50", Text: f.Hint},
			))
		}
		// Belongs to its own form below: Enter in a field submits with the form's first
		// button, which must be the save button, not this one.
		var removeBoard m.Component = m.Fragment()
		if len(model.Boards) > 1 {
			removeBoard = h.Form{Method: h.MethodPost, Action: "/boards/" + strconv.Itoa(model.Board.ID) + "/remove"}.With(
				h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnDanger, btnSmall), Text: t.RemoveBoard()},
			)
		}
		return layout(ctx, t.NavSettings(), model.Board.ID, m.Fragment(
			boardTabs(model.Boards, model.Board.ID, "/settings"),
			title(t.NavSettings()),
			errorAlert(model.Error),
			m.If(model.Saved, notice(t.Saved(), "border-board-green/50 bg-board-green/15 text-emerald-200")),
			h.Form{Method: h.MethodPost, Action: boardActionURL(model.Board.ID, "settings"), Class: "flex max-w-2xl flex-col gap-6"}.With(
				h.Fieldset{Class: "flex flex-col gap-3"}.With(
					h.Legend{
						Class: "mb-2 font-display text-2xl font-extrabold uppercase tracking-wide text-board-cream",
						Text:  "darts-o-mat",
					},
					h.P{Class: "text-white/60", Text: t.ServerHint()},
					h.Label{Class: "flex flex-col gap-1"}.With(
						h.Span{Class: "font-semibold", Text: t.BoardName()},
						h.Input{Type: h.InputText, Name: "name", Value: new(model.Board.Name), Class: inputClass},
					),
					h.Label{Class: "flex flex-col gap-1"}.With(
						h.Span{Class: "font-semibold", Text: t.Server()},
						h.Input{
							Type:        h.InputURL,
							Name:        "server",
							Value:       new(model.Board.Server),
							Placeholder: "http://localhost:3000",
							Class:       inputClass,
						},
					),
					h.Label{Class: "flex flex-col gap-1"}.With(
						h.Span{Class: "font-semibold", Text: t.CameraToken()},
						h.Input{
							Type:         h.InputText,
							Name:         "token",
							Value:        new(model.Board.Token),
							Autocomplete: "off",
							Spellcheck:   new(false),
							Class:        inputClass,
						},
					),
				),
				h.Fieldset{Class: "flex flex-col gap-3"}.With(
					h.Legend{
						Class: "mb-2 font-display text-2xl font-extrabold uppercase tracking-wide text-board-cream",
						Text:  t.NavCameras(),
					},
					h.Label{Class: "flex flex-col gap-1"}.With(
						h.Span{Class: "font-semibold", Text: t.FrameSize()},
						h.Select{Name: "size", Class: inputClass}.With(sizes...),
						h.Span{Class: "text-sm text-white/50", Text: t.FrameSizeHint()},
					),
					h.Label{Class: "flex flex-col gap-1"}.With(
						h.Span{Class: "font-semibold", Text: t.FPS()},
						h.Input{Type: h.InputNumber, Name: "fps", Min: "1", Max: "30", Value: new(strconv.Itoa(model.Board.FPS)), Class: inputClass},
						h.Span{Class: "text-sm text-white/50", Text: t.FPSHint()},
					),
				),
				h.Details{Class: "rounded-2xl border border-white/10 bg-pub-900/60 p-4"}.With(
					h.Summary{
						Class: "cursor-pointer font-display text-2xl font-extrabold uppercase tracking-wide text-board-cream",
						Text:  t.Advanced(),
					},
					h.P{Class: "mt-3 text-white/60", Text: t.AdvancedHint()},
					h.Div{Class: "mt-4 grid gap-4 sm:grid-cols-2"}.With(detection...),
					h.Button{
						Type:  h.ButtonSubmit,
						Form:  "detection-defaults",
						Class: h.Classes(btnSecondary, btnSmall, "mt-4"),
						Text:  t.Defaults(),
					},
				),
				h.Div{Class: "flex items-center gap-3"}.With(
					h.Button{Type: h.ButtonSubmit, Class: btnPrimary, Text: t.Save()},
					h.A{Href: boardURL(model.Board.ID), Class: linkClass, Text: t.Back()},
				),
			),
			h.Form{ID: "detection-defaults", Method: h.MethodPost, Action: boardActionURL(model.Board.ID, "settings/defaults")},
			sectionTitle(t.Boards()),
			h.Div{Class: "flex flex-wrap gap-3"}.With(
				h.Form{Method: h.MethodPost, Action: "/boards/add"}.With(
					h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, btnSmall), Text: t.AddBoard()},
				),
				removeBoard,
			),
		))
	})
}

type TraceModel struct {
	Event   EventModel
	Cameras []TraceCamera
}

// TraceCamera is a camera's detection computed again, as the trace page tells it.
type TraceCamera struct {
	Index, Changed, Pieces, Seed, Area, TipEnd int
	Name                                       string
	Found, Retried                             bool
	Elongation                                 float64
	Err                                        string
}

// TracePage shows how each camera detected a dart, step by step, on its frame and
// enlarged around the tip.
func TracePage(model TraceModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var legend []m.Component
		for _, l := range traceLegend(t) {
			legend = append(legend, h.Li{Class: "flex items-center gap-1.5"}.With(
				h.Span{Class: "inline-block size-3 rounded-sm", Style: &h.Style{BackgroundColor: l.Color}},
				h.Text(l.Text),
			))
		}
		var cameras []m.Component
		for _, c := range model.Cameras {
			cameras = append(cameras, traceCamera(t, model.Event.ID, c))
		}
		return layout(ctx, t.TraceTitle(), model.Event.BoardID, m.Fragment(
			h.H1{Class: "mb-2 font-display text-4xl font-extrabold uppercase tracking-wide text-board-cream"}.With(
				h.Text(t.TraceTitle()),
				h.Text(": "),
				h.Span{Class: "text-white/40", Text: model.Event.Time},
				h.Text(" "),
				h.Text(model.Event.Label),
			),
			h.P{Class: "mb-4 max-w-3xl text-white/60", Text: t.TraceHint()},
			h.Ul{Class: "mb-6 flex flex-wrap gap-x-4 gap-y-1 text-sm"}.With(legend...),
			h.Div{Class: "flex flex-col gap-8"}.With(cameras...),
			h.P{Class: "mt-6"}.With(
				h.A{Href: "/event/" + strconv.Itoa(model.Event.ID), Class: linkClass}.With(
					h.Text("← "),
					h.Text(t.Back()),
				),
			),
		))
	})
}

func traceCamera(t Texts, id int, c TraceCamera) m.Component {
	var seed m.Component = m.Fragment()
	if c.Seed > 0 {
		seed = h.Li{Text: t.TraceDart(c.Seed, c.Area, t.Number(c.Elongation, 1))}
	}
	var frames m.Component = m.Fragment()
	if c.Changed > 0 || c.Found {
		// The zoom changes the size with CSS only (radio buttons, like the keypad of the
		// game page); the image keeps its pixels sharp.
		var zooms []m.Component
		for _, z := range []int{2, 4, 8} {
			zooms = append(zooms, h.Label{Class: "cursor-pointer"}.With(
				h.Input{
					Type:    h.InputRadio,
					Name:    "zoom-" + strconv.Itoa(c.Index),
					Value:   new(strconv.Itoa(z)),
					Checked: z == 4,
					Class:   "peer sr-only",
				},
				h.Span{
					Class: "rounded-lg border border-white/15 px-2 py-0.5 text-white/70 peer-checked:bg-board-cream peer-checked:text-pub-950",
				}.With(
					h.Text(strconv.Itoa(z)),
					h.Text("×"),
				),
			))
		}
		frames = h.Div{Class: "grid items-start gap-4 lg:grid-cols-[auto_minmax(0,1fr)]"}.With(
			h.Div{Class: "group/zoom"}.With(
				h.Div{Class: "mb-2 flex items-center gap-2 text-sm"}.With(
					h.Span{Class: "text-white/50", Text: t.Zoom()},
					m.Fragment(zooms...),
				),
				h.Div{Class: "max-h-[720px] max-w-[min(960px,90vw)] overflow-auto rounded-xl border border-white/10"}.With(
					h.Img{
						Src:   "/event/" + strconv.Itoa(id) + "/trace/" + strconv.Itoa(c.Index) + "/zoom.jpg",
						Class: "max-w-none [image-rendering:pixelated] w-[240px] group-has-[[value='4']:checked]/zoom:w-[480px] group-has-[[value='8']:checked]/zoom:w-[960px]",
						Alt:   t.Zoom(),
					},
				),
			),
			h.A{
				Href:   "/event/" + strconv.Itoa(id) + "/trace/" + strconv.Itoa(c.Index) + ".jpg",
				Target: "_blank",
				Title:  t.WholeImage(),
			}.With(
				h.Img{
					Src:   "/event/" + strconv.Itoa(id) + "/trace/" + strconv.Itoa(c.Index) + ".jpg",
					Class: "w-full rounded-xl border border-white/10",
					Alt:   t.WholeImage(),
				},
			),
		)
	}
	return h.Section{Class: "rounded-3xl border border-white/10 bg-pub-900/80 p-4"}.With(
		h.H2{Class: "mb-2 font-display text-2xl font-extrabold uppercase"}.With(
			h.Span{Style: &h.Style{Color: cameraColor(c.Index)}, Text: "●"},
			h.Text(" "),
			h.Text(c.Name),
		),
		h.Ul{Class: "mb-3 text-sm text-white/70"}.With(
			h.Li{Text: t.TraceChanged(c.Changed, c.Pieces)},
			seed,
			m.If(c.Retried, h.Li{Class: "text-amber-300", Text: t.TraceRetried()}),
			m.If(c.Err != "", h.Li{Class: "text-red-300", Text: t.TraceNoDart(c.Err)}),
		),
		frames,
	)
}

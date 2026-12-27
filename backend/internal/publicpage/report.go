package publicpage

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/cases"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

type Report struct {
	Host          string
	FileHost      string
	RetentionDays int
	Values        url.Values
	Invalid       []problem.Field
	Alert         *Alert
	Receipt       *cases.Receipt
}

type Alert struct {
	Tone        string
	Icon        string
	Text        string
	WaitSeconds int
	RequestID   string
}

func (a Alert) Wait() string {
	return In(a.WaitSeconds)
}

type reason struct {
	Value string
	Label string
}

func (Report) Reasons() []reason {
	return []reason{
		{"child_safety", "Sexual abuse or exploitation of a child"},
		{"malware", "Malware or a virus"},
		{"phishing", "Phishing or a scam"},
		{cases.CategoryCopyright, "Copyright infringement"},
		{"personal_data", "Personal data shared without consent"},
		{"illegal", "Other illegal content"},
		{"other", "Something else"},
	}
}

type control struct {
	Name         string
	Label        string
	Help         string
	Warning      string
	Fix          string
	Type         string
	Autocomplete string
	Most         int
	Needed       bool
	ForCopyright bool

	Value   string
	Problem string
	Focus   bool
}

func (c control) Required() bool {
	return c.Needed && !c.ForCopyright
}

func (r Report) controls() []control {
	return []control{
		{Name: "url", Type: "url", Needed: true, Most: 8192, Label: "Link to the file",
			Help: "The whole address of the file, copied from your browser.", Fix: "Enter the whole address of a file on " + r.FileHost + "."},
		{Name: "category", Needed: true, Label: "Reason", Fix: "Choose a reason."},
		{Name: "copyright_work", Needed: true, ForCopyright: true, Most: 2000, Label: "The work that was copied",
			Help: "Name the work and say where the original can be found.", Fix: "Name the work that was copied."},
		{Name: "copyright_authorized", Needed: true, ForCopyright: true, Label: "I state, under penalty of perjury, that I own this right or may act for its owner.",
			Fix: "Tick this box to send a copyright report."},
		{Name: "copyright_signature", Needed: true, Type: "text", ForCopyright: true, Most: 100, Label: "Signature",
			Help: "Type your full name. It counts as your signature.", Fix: "Type your full name as your signature."},
		{Name: "description", Needed: true, Most: 5000, Label: "What should the operator know?",
			Help: "Say what the file is and why it breaks the law or the rules.", Warning: "Do not attach or link copies of illegal material.",
			Fix: "Write at least 10 characters."},
		{Name: "reporter_name", Type: "text", Autocomplete: "name", ForCopyright: true, Most: 100, Label: "Name",
			Fix: "Enter your name. A copyright report needs it."},
		{Name: "reporter_email", Type: "email", Autocomplete: "email", ForCopyright: true, Label: "Email address",
			Help: "The operator may write to you about the decision.", Fix: "Enter an email address such as name@example.org."},
		{Name: "good_faith", Needed: true, Label: "I believe in good faith that this report is accurate and complete.",
			Fix: "Tick this box to send the report."},
	}
}

func (r Report) Control(name string) control {
	controls := r.controls()
	c := controls[slices.IndexFunc(controls, func(c control) bool { return c.Name == name })]
	c.Value = r.Values.Get(name)
	c.Focus = name == "url" && r.Alert == nil && len(r.Invalid) == 0
	if slices.ContainsFunc(r.Invalid, func(f problem.Field) bool { return f.Field == name }) {
		c.Problem = c.Fix
		if c.Most > 0 && utf8.RuneCountInString(c.Value) > c.Most {
			limit := strconv.Itoa(c.Most)
			if len(limit) == 4 {
				limit = limit[:1] + "," + limit[1:]
			}
			c.Problem = "Shorten this to " + limit + " characters."
		}
	}
	return c
}

type fault struct {
	Name  string
	Label string
	Text  string
	Known bool
}

func (r Report) Problems() []fault {
	var faults []fault
	for _, c := range r.controls() {
		if text := r.Control(c.Name).Problem; text != "" {
			faults = append(faults, fault{Name: c.Name, Label: strings.TrimRight(c.Label, "?."), Text: text, Known: true})
		}
	}
	for _, f := range r.Invalid {
		if !slices.ContainsFunc(faults, func(known fault) bool { return known.Name == f.Field }) {
			faults = append(faults, fault{Name: f.Field, Text: f.Detail})
		}
	}
	return faults
}

func (r Report) Received() string {
	return r.Receipt.ReceivedAt.UTC().Format("2 Jan 2006, 15:04 UTC")
}

func WriteReport(w http.ResponseWriter, status int, page Report) error {
	w.Header().Set("Content-Security-Policy", reportPolicy)
	w.Header().Set("Referrer-Policy", "same-origin")
	return write(w, status, "report.html", page)
}

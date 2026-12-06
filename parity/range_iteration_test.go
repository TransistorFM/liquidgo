package parity

import (
	"runtime"
	"testing"
	"time"

	"github.com/Notifuse/liquidgo/liquid"
	"github.com/Notifuse/liquidgo/liquid/tags"
)

// Ruby liquid 5.14 iterates integer ranges in for and tablerow lazily and adds
// one render score point per visited item. This built the whole range as a
// slice first and never charged for it, so `{% for a in (1..100000000) %}`
// allocated gigabytes before any limit was checked.
func TestRangeLoopsChargeRenderScorePerItem(t *testing.T) {
	for _, src := range []string{
		`{% for a in (1..10) %}{% endfor %}`,
		`{% tablerow a in (1..10) %}{% endtablerow %}`,
	} {
		// Ruby: score 11 (1 node + 10 items), so a limit of 10 is exceeded
		if got := renderWithScoreLimit(t, src, 10); got != "Liquid error: Memory limits exceeded" {
			t.Errorf("template %q with render_score_limit 10\n  got:  %q\n  want: memory limit error (Ruby liquid 5.14.0)", src, got)
		}
	}
}

func TestRangeLoopsDoNotBuildTheRange(t *testing.T) {
	cases := []struct{ src, want string }{
		{`{% for a in (1..1000000) %}{{ a }}{% break %}{% endfor %}`, "1"},
		{`{% for a in (1..1000000) reversed offset: 5 limit: 2 %}{{ a }},{% endfor %}`, "7,6,"},
		{`{% tablerow a in (1..1000000) %}{{ a }}{% break %}{% endtablerow %}`, "<tr class=\"row1\">\n<td class=\"col1\">1</td></tr>\n"},
	}
	for _, tc := range cases {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		done := make(chan string, 1)
		go func() { done <- renderWithScoreLimit(t, tc.src, 200000) }()
		select {
		case got := <-done:
			runtime.ReadMemStats(&after)
			if got != tc.want {
				t.Errorf("template %q\n  got:  %q\n  want: %q (Ruby liquid 5.14.0)", tc.src, got, tc.want)
			}
			if allocated := after.TotalAlloc - before.TotalAlloc; allocated > 1<<20 {
				t.Errorf("template %q allocated %d bytes", tc.src, allocated)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("template %q did not finish in 2s", tc.src)
		}
	}
}

func renderWithScoreLimit(t *testing.T, src string, limit int) string {
	env := liquid.NewEnvironment()
	tags.RegisterStandardTags(env)
	env.SetDefaultResourceLimits(map[string]interface{}{"render_score_limit": limit})
	tmpl, err := liquid.ParseTemplate(src, &liquid.TemplateOptions{Environment: env})
	if err != nil {
		t.Errorf("parse %q: %v", src, err)
		return ""
	}
	return tmpl.Render(nil, nil)
}

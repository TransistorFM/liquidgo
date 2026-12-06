package parity

import "testing"

// Block bodies render once per render, so side effects like increment run once.
// Ruby: Block#render calls @body.render(context) a single time.
func TestBlockBodyRendersOnce(t *testing.T) {
	assertRender(t, "{% tablerow i in (1..3) %}{% increment x %}{% endtablerow %}",
		"<tr class=\"row1\">\n<td class=\"col1\">0</td><td class=\"col2\">1</td><td class=\"col3\">2</td></tr>\n", nil)
	assertRender(t, "{% for i in (1..3) %}{% ifchanged %}{% increment x %}{% endifchanged %}{% endfor %}", "012", nil)
	assertRender(t, "{% ifchanged %}{% increment x %}{% endifchanged %}{{ x }}", "01", nil)
}

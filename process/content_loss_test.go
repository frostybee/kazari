package process

import (
	"context"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/frostybee/kazari"
)

// processBody runs the processor on one page and returns its
// body, plus the number of rewritten blocks.
func processBody(t *testing.T, body string) (string, int) {
	t.Helper()
	fs := newMemFS()
	root := "site"
	page := filepath.Join(root, "index.html")
	fs.put(page, []byte("<html><head></head><body>"+body+"</body></html>"))
	p, err := New(Config{Engine: kazari.New(), FS: fs})
	if err != nil {
		t.Fatal(err)
	}
	res, err := p.Run(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	out := string(fs.files[page])
	if _, err := p.Run(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if again := string(fs.files[page]); again != out {
		t.Errorf("a second run changed the page\nfirst:  %s\nsecond: %s", out, again)
	}
	out = out[strings.Index(out, "<body>"):]
	return out, res.Files[0].BlocksRewritten
}

var htmlTag = regexp.MustCompile(`(?s)<(script|button)[^>]*>.*?</(script|button)>|<[^>]*>`)

func TestNoTextIsLost(t *testing.T) {
	const pre = `<pre><code class="language-go">`
	tests := []struct {
		name, body string
		want       []string
		rewritten  int
	}{
		{"text around code", `<pre>Usage: <code>foo</code> [options] <code>bar</code></pre>`, []string{"Usage: foo [options] bar"}, 0},
		{"text after one code", `<pre>see <code>foo</code> now</pre>`, []string{"see foo now"}, 0},
		{"one code per line", "<pre><code>line one</code>\n<code>line two</code></pre>", []string{"line one", "line two"}, 1},
		{"one code per line, Prism classes", "<pre class=\"language-go\"><code class=\"language-go\">one</code>\n<code class=\"language-go\">two</code></pre>", []string{"one", "two"}, 1},
		{"figure caption", `<figure class="highlight"><figcaption>Listing 1</figcaption>` + pre + `a</code></pre></figure>`, []string{"Listing 1", "a"}, 1},
		{"two blocks in a wrapper", `<div class="highlight">` + pre + `first</code></pre><p>between</p>` + pre + `second</code></pre></div>`, []string{"first", "between", "second"}, 2},
		{"Rouge wrapper with a caption", `<div class="language-go highlighter-rouge"><p>Caption</p><div class="highlight"><pre class="highlight"><code>a</code></pre></div></div>`, []string{"Caption", "a"}, 1},
		{"copy button", `<div class="highlight">` + pre + `a</code><button>Copy</button></pre></div>`, []string{"a"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, rewritten := processBody(t, tt.body)
			text := htmlTag.ReplaceAllString(out, "")
			for _, want := range tt.want {
				if !strings.Contains(text, want) {
					t.Errorf("text %q is missing from:\n%s", want, out)
				}
			}
			if rewritten != tt.rewritten {
				t.Errorf("rewrote %d blocks, want %d:\n%s", rewritten, tt.rewritten, out)
			}
		})
	}
}

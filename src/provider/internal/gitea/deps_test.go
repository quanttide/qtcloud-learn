package gitea_test

import (
	"reflect"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/gitea"
)

func TestExtractDependenciesHTML(t *testing.T) {
	html := `<!doctype html><html><head>
<link rel="stylesheet" href="./style.css?v=2">
<link rel="icon" href="https://cdn.example.com/favicon.ico">
<script type="module" src="./engine.mjs#boot"></script>
<script src="https://cdn.example.com/lib.js"></script>
</head><body>
<img src="assets/logo.png?x=1">
<img src="data:image/png;base64,AAAA">
<img src="/assets/logo.png">
<a href="https://example.com">外链不解析</a>
</body></html>`
	got := gitea.ExtractDependencies("index.html", []byte(html))
	want := []string{"style.css", "engine.mjs", "assets/logo.png"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("deps = %v, want %v", got, want)
	}
}

func TestExtractDependenciesJSAndCSS(t *testing.T) {
	js := `import { a } from './feedback.mjs';
import './decor.mjs';
export { b } from "./util.js";
const m = await import('./lazy.mjs');
await fetch('data/texts.json');
await fetch("https://api.example.com/x");
const s = "import './not-a-real-dep.js'";
`
	got := gitea.ExtractDependencies("game/engine.mjs", []byte(js))
	want := []string{"game/feedback.mjs", "game/decor.mjs", "game/util.js", "game/lazy.mjs", "game/data/texts.json"}
	for _, dep := range want {
		found := false
		for _, g := range got {
			if g == dep {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("deps = %v, missing %q", got, dep)
		}
	}

	css := `@import "./reset.css";
body { background: url('../assets/bg.png'); }
.x { background-image: url(https://cdn.example.com/x.png); }
`
	got = gitea.ExtractDependencies("pages/style.css", []byte(css))
	wantCSS := []string{"pages/reset.css", "assets/bg.png"}
	if !reflect.DeepEqual(got, wantCSS) {
		t.Fatalf("css deps = %v, want %v", got, wantCSS)
	}
}

func TestResolveDependencyBoundaries(t *testing.T) {
	cases := map[string]string{
		"./a.mjs":                "pages/a.mjs",
		"../shared/x.css":        "shared/x.css",
		"sub/../b.js":            "pages/b.js",
		"https://x.com/a.js":     "",
		"//cdn.example.com/a.js": "",
		"#top":                   "",
		"mailto:a@b.com":         "",
		"data:text/plain,hi":     "",
		"/assets/x.svg":          "assets/x.svg",
		"../../escape.js":        "",
	}
	for raw, want := range cases {
		if got := gitea.ResolveDependency("pages/index.html", raw); got != want {
			t.Errorf("resolve(%q) = %q, want %q", raw, got, want)
		}
	}
}

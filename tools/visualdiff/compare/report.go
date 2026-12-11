package compare

import (
	"fmt"
	"html/template"
	"image/png"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Fact is a line of the report's header, e.g. "A" = "v2.1.3 (f302254)".
type Fact struct{ Key, Value string }

// WriteReport writes report.html into out, with the images of every shot
// that isn't identical next to it: img/a, img/b and img/diff (V.6). a and b
// are the directories the shots were compared from.
func WriteReport(out, a, b string, results []Result, facts []Fact) error {
	for _, r := range results {
		if r.Class == Identical || !r.HasPNG {
			continue
		}
		if err := copyFile(filepath.Join(a, filepath.FromSlash(r.ID)+PNGSuffix), filepath.Join(out, "img", "a", filepath.FromSlash(r.ID)+PNGSuffix)); err != nil {
			return err
		}
		if err := copyFile(filepath.Join(b, filepath.FromSlash(r.ID)+PNGSuffix), filepath.Join(out, "img", "b", filepath.FromSlash(r.ID)+PNGSuffix)); err != nil {
			return err
		}
		if r.Diff != nil {
			if err := writePNG(filepath.Join(out, "img", "diff", filepath.FromSlash(r.ID)+PNGSuffix), r); err != nil {
				return err
			}
		}
	}
	f, err := os.Create(filepath.Join(out, "report.html"))
	if err != nil {
		return err
	}
	defer f.Close()
	return reportTemplate.Execute(f, reportData{Facts: facts, Counts: countList(results), Groups: Groups(results), Identical: identicalIDs(results)})
}

// copyFile copies src to dst, creating dst's directory; a missing src
// (a shot only in the other build) copies nothing.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	o, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(o, in); err != nil {
		o.Close()
		return err
	}
	return o.Close()
}

func writePNG(dst string, r Result) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	if err := png.Encode(f, r.Diff); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

type countLine struct {
	Class Class
	N     int
}

func countList(results []Result) []countLine {
	c := Counts(results)
	var out []countLine
	for _, k := range []Class{Changed, Added, Removed, Unstable, Identical} {
		out = append(out, countLine{k, c[k]})
	}
	return out
}

func identicalIDs(results []Result) []string {
	var ids []string
	for _, r := range results {
		if r.Class == Identical {
			ids = append(ids, r.ID)
		}
	}
	return ids
}

type reportData struct {
	Facts     []Fact
	Counts    []countLine
	Groups    []Group
	Identical []string
}

var reportTemplate = template.Must(template.New("report").Funcs(template.FuncMap{
	"img": func(kind, id string) string { return path.Join("img", kind, id+PNGSuffix) },
	"summary": func(r Result) string {
		noise := ""
		if r.Noise > 0 {
			noise = fmt.Sprintf(" (%d pixels differed between the two runs of A and are masked, blue in the diff)", r.Noise)
		}
		switch {
		case r.SizeChanged:
			return fmt.Sprintf("size changed to %d × %d", r.Box.Dx(), r.Box.Dy())
		case r.Pixels > 0:
			return fmt.Sprintf("%d pixels changed in %d,%d – %d,%d", r.Pixels, r.Box.Min.X, r.Box.Min.Y, r.Box.Max.X, r.Box.Max.Y) + noise
		case r.StructDiff != "":
			return "structure changed" + noise
		}
		return string(r.Class)
	},
	"review": func(g Group) string {
		var ids []string
		for _, s := range g.Shots {
			ids = append(ids, strings.TrimPrefix(s.ID, g.Screen))
		}
		return fmt.Sprintf("[ ] %s: %s (%s)", g.Screen, g.Class, strings.Join(ids, ", "))
	},
	"diffImage": func(r Result) bool { return r.Diff != nil },
}).Parse(reportHTML))

const reportHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>Visual A/B report</title>
<style>
body{font:14px "Segoe UI",sans-serif;margin:24px;color:#1b1f24;background:#fff}
h1{font-size:22px;margin:0 0 12px}h2{font-size:17px;margin:28px 0 8px}
table.facts td{padding:2px 12px 2px 0;vertical-align:top}
.counts span{display:inline-block;margin-right:16px}
.changed{color:#b3261e}.added,.removed,.unstable{color:#8a5a00}.identical{color:#177a3c}
.controls{position:sticky;top:0;background:#fff;padding:8px 0;border-bottom:1px solid #d8dce2;z-index:1}
.group{border:1px solid #d8dce2;border-radius:8px;padding:12px 16px;margin:16px 0}
.shot{margin:12px 0 20px}.pair{display:flex;gap:12px;flex-wrap:wrap;align-items:flex-start}
.pair figure{margin:0}.pair figcaption{font-size:12px;color:#5a6572}
.pair img{image-rendering:pixelated;border:1px solid #d8dce2}
pre{background:#f0f2f5;padding:8px;overflow:auto;font:12px Consolas,monospace}
textarea{width:100%;height:160px;font:12px Consolas,monospace}
button,select,input{font:inherit}
</style></head><body>
<h1>Visual A/B report</h1>
<table class="facts">{{range .Facts}}<tr><td>{{.Key}}</td><td>{{.Value}}</td></tr>{{end}}</table>
<p class="counts">{{range .Counts}}<span class="{{.Class}}">{{.Class}}: {{.N}}</span>{{end}}</p>
<div class="controls">
Class: {{range .Counts}}{{if ne .Class "identical"}}<label><input type="checkbox" class="cls" value="{{.Class}}" checked> {{.Class}}</label> {{end}}{{end}}
&nbsp; Screen: <input id="screen" placeholder="filter">
&nbsp; Zoom: <select id="zoom"><option value="1">100 %</option><option value="2">200 %</option><option value="4">400 %</option></select>
</div>
{{if not .Groups}}<p class="identical">Every shot is identical: nothing to review.</p>{{end}}
{{range .Groups}}<div class="group" data-class="{{.Class}}" data-screen="{{.Screen}}">
<h2>{{.Screen}} <span class="{{.Class}}">{{.Class}}</span> ({{len .Shots}} shots)</h2>
{{range .Shots}}<div class="shot"><p><b>{{.ID}}</b>: {{summary .}}{{if .Tolerated}} (tolerated: {{.Tolerated}}){{end}}</p>
{{if .HasPNG}}<div class="pair">
<figure><img class="zoom" src="{{img "a" .ID}}" alt="A: {{.ID}}"><figcaption>A</figcaption></figure>
<figure><img class="zoom" src="{{img "b" .ID}}" alt="B: {{.ID}}"><figcaption>B</figcaption></figure>
{{if diffImage .}}<figure><img class="zoom" src="{{img "diff" .ID}}" alt="diff: {{.ID}}"><figcaption>diff (red: changed)</figcaption></figure>
<figure><img class="zoom toggle" src="{{img "a" .ID}}" data-a="{{img "a" .ID}}" data-b="{{img "b" .ID}}" alt="A and B alternating"><figcaption><button class="flip">A ⇄ B</button></figcaption></figure>{{end}}
</div>{{end}}
{{if .StructDiff}}<pre>{{.StructDiff}}</pre>{{end}}
</div>{{end}}</div>{{end}}
<h2>Review list</h2>
<p>One line per changed group, to copy into the pull request as the record of the review.</p>
<textarea readonly>{{range .Groups}}{{review .}}
{{end}}</textarea>
{{if .Identical}}<details><summary>{{len .Identical}} identical shots</summary><pre>{{range .Identical}}{{.}}
{{end}}</pre></details>{{end}}
<script>
function apply(){
  var cls=[].slice.call(document.querySelectorAll('.cls')).filter(function(c){return c.checked}).map(function(c){return c.value});
  var s=document.getElementById('screen').value.toLowerCase();
  document.querySelectorAll('.group').forEach(function(g){
    g.style.display=(cls.indexOf(g.dataset.class)>=0&&g.dataset.screen.toLowerCase().indexOf(s)>=0)?'':'none';});
}
document.querySelectorAll('.cls').forEach(function(c){c.onchange=apply});
document.getElementById('screen').oninput=apply;
document.getElementById('zoom').onchange=function(){
  var z=+this.value;document.querySelectorAll('img.zoom').forEach(function(i){
    if(!i.dataset.w){i.dataset.w=i.naturalWidth}i.style.width=(i.dataset.w*z)+'px';});
};
document.querySelectorAll('.flip').forEach(function(b){
  var img=b.closest('figure').querySelector('img');var showB=false;
  b.onclick=function(){showB=!showB;img.src=showB?img.dataset.b:img.dataset.a;b.textContent=showB?'B ⇄ A':'A ⇄ B';};
});
</script>
</body></html>
`

package main

import (
	"os"
	"strings"
	"testing"
)

func TestExpectedAncestors(t *testing.T) {
	for gen, want := range map[int]int{0: 1, 1: 2, 2: 4, 3: 8} {
		if ExpectedAncestors(gen) != want {
			t.Errorf("gen %d: %d != %d", gen, ExpectedAncestors(gen), want)
		}
	}
}
func TestRichnessScore(t *testing.T) {
	if RichnessScore(1, 8, 50, 12, 5) != 100 {
		t.Fatal("full data should score 100")
	}
	if RichnessScore(0, 0, 0, 0, 0) != 0 {
		t.Fatal("empty data should score 0")
	}
}
func TestAnalyzeDemo(t *testing.T) {
	s, err := Analyze(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if s.People != 8 || s.Generations != 4 || s.YearSpan != 83 || len(s.Places) != 4 {
		t.Fatalf("shape: %+v", s)
	}
	if s.Traditions != 6 || s.Artifacts != 8 || s.Stories != 48 || s.Richness != 78 {
		t.Fatalf("totals: traditions=%d artifacts=%d stories=%d richness=%d",
			s.Traditions, s.Artifacts, s.Stories, s.Richness)
	}
	if s.ByGen[2].Completeness != 0.75 || s.ByGen[3].Completeness != 0.25 {
		t.Fatalf("completeness: %+v", s.ByGen)
	}
	if s.Threads[0].Tradition != "bordado" || s.Threads[0].Carriers != 3 {
		t.Fatalf("top thread: %+v", s.Threads[0])
	}
	atRisk := 0
	for _, th := range s.Threads {
		if th.AtRisk {
			atRisk++
			if th.Tradition != "forro" {
				t.Fatalf("unexpected at-risk %s", th.Tradition)
			}
		}
	}
	if atRisk != 1 || len(s.Ideas) != 5 {
		t.Fatalf("atRisk=%d ideas=%d", atRisk, len(s.Ideas))
	}
	for i := 1; i < len(s.Ideas); i++ {
		if s.Ideas[i-1].Score < s.Ideas[i].Score {
			t.Fatal("ideas not sorted by score")
		}
	}
	kinds := map[string]bool{}
	for _, idea := range s.Ideas {
		kinds[idea.Kind] = true
	}
	for _, kind := range []string{"album", "map", "audio", "rescue", "exhibition"} {
		if !kinds[kind] {
			t.Errorf("missing idea kind %s", kind)
		}
	}
}
func TestAnalyzeErrors(t *testing.T) {
	if _, err := Analyze(Input{}); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := Analyze(Input{People: []Person{{Generation: 0}}}); err == nil {
		t.Fatal("nameless should fail")
	}
	if _, err := Analyze(Input{People: []Person{{Name: "x", Generation: 9}}}); err == nil {
		t.Fatal("generation out of range should fail")
	}
	if _, err := Analyze(Input{People: []Person{{Name: "x", BirthYear: 1200}}}); err == nil {
		t.Fatal("birth year out of range should fail")
	}
}
func TestChartDeterministic(t *testing.T) {
	s, _ := Analyze(DemoInput())
	a, b := ChartSVG(s), ChartSVG(s)
	if a != b || !strings.Contains(a, "bordado") || !strings.Contains(a, "at risk") {
		t.Fatal("chart")
	}
}
func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1384-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "table", "threads", "ideas", "gaps", "create", "limits", "album", "rescue"} {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}
func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}

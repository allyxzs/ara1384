package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Person is one ancestor (or the protagonist) in a cultural genealogy.
// Generation 0 is the protagonist, 1 the parents, 2 the grandparents, etc.
type Person struct {
	Name       string   `json:"name"`
	Generation int      `json:"generation"`
	BirthYear  int      `json:"birth_year"`
	Place      string   `json:"place"`
	Traditions []string `json:"traditions"`
	Artifacts  []string `json:"artifacts"`
	Stories    int      `json:"stories"`
}

type Input struct {
	Family string   `json:"family"`
	People []Person `json:"people"`
}

type GenerationReport struct {
	Generation   int     `json:"generation"`
	People       int     `json:"people"`
	Expected     int     `json:"expected"`
	Completeness float64 `json:"completeness"` // 0..1, capped
}

type Thread struct {
	Tradition   string   `json:"tradition"`
	Carriers    int      `json:"carriers"`
	Generations int      `json:"generations"`
	Places      []string `json:"places"`
	AtRisk      bool     `json:"at_risk"` // single living carrier in the data
}

type Idea struct {
	Kind  string `json:"kind"` // album|map|audio|rescue|exhibition
	Title string `json:"title"`
	Score int    `json:"score"` // 0..100, data-driven
	Basis string `json:"basis"`
}

type Summary struct {
	Agent       string             `json:"agent"`
	Date        string             `json:"date"`
	Family      string             `json:"family"`
	People      int                `json:"people"`
	Generations int                `json:"generations"`
	YearSpan    int                `json:"year_span"`
	Oldest      string             `json:"oldest"`
	Places      []string           `json:"places"`
	Traditions  int                `json:"traditions"`
	Artifacts   int                `json:"artifacts"`
	Stories     int                `json:"stories"`
	Richness    int                `json:"richness"` // 0..100
	ByGen       []GenerationReport `json:"by_generation"`
	Threads     []Thread           `json:"threads"`
	Gaps        []string           `json:"gaps"`
	Ideas       []Idea             `json:"ideas"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// ExpectedAncestors is 2^generation (1 protagonist, 2 parents, 4 grandparents…).
func ExpectedAncestors(generation int) int { return 1 << generation }

// RichnessScore blends tree completeness, traditions, stories, artifacts and places.
func RichnessScore(avgCompleteness float64, traditions, stories, artifacts, places int) int {
	cap1 := func(v float64) float64 {
		if v > 1 {
			return 1
		}
		return v
	}
	score := 30*avgCompleteness +
		25*cap1(float64(traditions)/8) +
		20*cap1(float64(stories)/50) +
		15*cap1(float64(artifacts)/12) +
		10*cap1(float64(places)/5)
	return int(math.Round(score))
}

func Analyze(in Input) (Summary, error) {
	if len(in.People) == 0 {
		return Summary{}, fmt.Errorf("no people")
	}
	s := Summary{Agent: "ara1384", Date: "2026-12-17", Family: in.Family,
		People: len(in.People), Places: []string{}, Gaps: []string{}, Ideas: []Idea{}}
	if s.Family == "" {
		s.Family = "Untitled family"
	}
	genCount := map[int]int{}
	placeSet := map[string]bool{}
	type threadAgg struct {
		carriers int
		gens     map[int]bool
		places   map[string]bool
	}
	threads := map[string]*threadAgg{}
	minYear, maxYear := 0, 0
	noArtifacts, noStories := 0, 0
	var storyteller Person
	for _, p := range in.People {
		if strings.TrimSpace(p.Name) == "" {
			return Summary{}, fmt.Errorf("person without name")
		}
		if p.Generation < 0 || p.Generation > 6 {
			return Summary{}, fmt.Errorf("generation out of range for %s", p.Name)
		}
		if p.BirthYear != 0 && (p.BirthYear < 1500 || p.BirthYear > 2026) {
			return Summary{}, fmt.Errorf("birth year out of range for %s", p.Name)
		}
		if p.Stories < 0 {
			return Summary{}, fmt.Errorf("negative stories for %s", p.Name)
		}
		genCount[p.Generation]++
		if p.Place != "" {
			placeSet[p.Place] = true
		}
		if p.BirthYear != 0 {
			if minYear == 0 || p.BirthYear < minYear {
				minYear, s.Oldest = p.BirthYear, p.Name
			}
			if p.BirthYear > maxYear {
				maxYear = p.BirthYear
			}
		}
		s.Artifacts += len(p.Artifacts)
		s.Stories += p.Stories
		if len(p.Artifacts) == 0 {
			noArtifacts++
		}
		if p.Stories == 0 {
			noStories++
		}
		if p.Stories > storyteller.Stories {
			storyteller = p
		}
		seen := map[string]bool{}
		for _, tr := range p.Traditions {
			tr = strings.TrimSpace(tr)
			if tr == "" || seen[tr] {
				continue
			}
			seen[tr] = true
			agg := threads[tr]
			if agg == nil {
				agg = &threadAgg{gens: map[int]bool{}, places: map[string]bool{}}
				threads[tr] = agg
			}
			agg.carriers++
			agg.gens[p.Generation] = true
			if p.Place != "" {
				agg.places[p.Place] = true
			}
		}
	}
	if minYear != 0 {
		s.YearSpan = maxYear - minYear
	}
	for place := range placeSet {
		s.Places = append(s.Places, place)
	}
	sort.Strings(s.Places)

	maxGen := 0
	for g := range genCount {
		if g > maxGen {
			maxGen = g
		}
	}
	s.Generations = maxGen + 1
	var completenessSum float64
	for g := 0; g <= maxGen; g++ {
		expected := ExpectedAncestors(g)
		comp := float64(genCount[g]) / float64(expected)
		if comp > 1 {
			comp = 1
		}
		completenessSum += comp
		s.ByGen = append(s.ByGen, GenerationReport{g, genCount[g], expected, round2(comp)})
		if genCount[g] == 0 {
			s.Gaps = append(s.Gaps, fmt.Sprintf("generation %d is entirely missing", g))
		} else if comp < 1 {
			s.Gaps = append(s.Gaps, fmt.Sprintf("generation %d has %d of %d ancestors", g, genCount[g], expected))
		}
	}
	if noArtifacts > 0 {
		s.Gaps = append(s.Gaps, fmt.Sprintf("%d people have no recorded artifact", noArtifacts))
	}
	if noStories > 0 {
		s.Gaps = append(s.Gaps, fmt.Sprintf("%d people have no recorded story", noStories))
	}

	for name, agg := range threads {
		places := []string{}
		for place := range agg.places {
			places = append(places, place)
		}
		sort.Strings(places)
		s.Threads = append(s.Threads, Thread{name, agg.carriers, len(agg.gens), places, agg.carriers == 1})
	}
	sort.SliceStable(s.Threads, func(i, j int) bool {
		a, b := s.Threads[i], s.Threads[j]
		if a.Carriers != b.Carriers {
			return a.Carriers > b.Carriers
		}
		if a.Generations != b.Generations {
			return a.Generations > b.Generations
		}
		return a.Tradition < b.Tradition
	})
	s.Traditions = len(s.Threads)
	for _, th := range s.Threads {
		if th.AtRisk {
			s.Gaps = append(s.Gaps, fmt.Sprintf("tradition %q has a single carrier", th.Tradition))
		}
	}
	s.Richness = RichnessScore(completenessSum/float64(s.Generations),
		s.Traditions, s.Stories, s.Artifacts, len(s.Places))
	s.Ideas = buildIdeas(s, storyteller)
	return s, nil
}

// buildIdeas turns the strongest signals in the data into concrete projects.
func buildIdeas(s Summary, storyteller Person) []Idea {
	ideas := []Idea{}
	if len(s.Threads) > 0 {
		top := s.Threads[0]
		ideas = append(ideas, Idea{"album",
			fmt.Sprintf("Album of threads: %s across %d generations", top.Tradition, top.Generations),
			min(100, 40+15*top.Carriers+10*top.Generations),
			fmt.Sprintf("%d carriers in %s", top.Carriers, strings.Join(top.Places, ", "))})
	}
	if len(s.Places) >= 2 {
		ideas = append(ideas, Idea{"map",
			fmt.Sprintf("Migration map: %s", strings.Join(s.Places, " → ")),
			min(100, 35+12*len(s.Places)+s.YearSpan/4),
			fmt.Sprintf("%d places over a %d-year span, oldest ancestor %s", len(s.Places), s.YearSpan, s.Oldest)})
	}
	if storyteller.Stories > 0 {
		ideas = append(ideas, Idea{"audio",
			fmt.Sprintf("Voices archive: record %s", storyteller.Name),
			min(100, 45+4*storyteller.Stories),
			fmt.Sprintf("%d stories already noted from %s", storyteller.Stories, storyteller.Place)})
	}
	for _, th := range s.Threads {
		if th.AtRisk {
			ideas = append(ideas, Idea{"rescue",
				fmt.Sprintf("Rescue workshop: teach %s to the next generation", th.Tradition),
				88, "single carrier — record and teach it before it fades"})
			break
		}
	}
	if s.Artifacts >= 3 {
		ideas = append(ideas, Idea{"exhibition",
			fmt.Sprintf("Memory-table exhibition: %d family artifacts", s.Artifacts),
			min(100, 40+5*s.Artifacts),
			fmt.Sprintf("%d artifacts and %d stories to caption them", s.Artifacts, s.Stories)})
	}
	sort.SliceStable(ideas, func(i, j int) bool {
		if ideas[i].Score != ideas[j].Score {
			return ideas[i].Score > ideas[j].Score
		}
		return ideas[i].Kind < ideas[j].Kind
	})
	return ideas
}

func DemoInput() Input {
	return Input{Family: "Almeida–Ribeiro (fictional)", People: []Person{
		{"Marina Almeida", 0, 1992, "Recife", []string{"bordado", "festa junina"}, []string{"caderno de receitas"}, 6},
		{"Lucia Almeida", 1, 1964, "Recife", []string{"bordado", "cantigas"}, []string{"toalha bordada", "fotos de familia"}, 9},
		{"Paulo Ribeiro", 1, 1961, "Olinda", []string{"maracatu", "festa junina"}, []string{"tambor"}, 5},
		{"Rosa Almeida", 2, 1938, "Caruaru", []string{"bordado", "receitas de milho", "cantigas"}, []string{"panela de barro", "caderno de receitas"}, 12},
		{"Jose Almeida", 2, 1935, "Caruaru", []string{"festa junina", "forro"}, nil, 3},
		{"Ana Ribeiro", 2, 1940, "Olinda", []string{"maracatu", "receitas de milho"}, []string{"fantasia de maracatu"}, 8},
		{"Maria do Carmo", 3, 1912, "Bezerros", []string{"cantigas", "receitas de milho"}, []string{"rosario de madeira"}, 4},
		{"Antonio Ribeiro", 3, 1909, "Olinda", []string{"maracatu"}, nil, 1},
	}}
}

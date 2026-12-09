package world

import (
	"fmt"
	"sync"
)

var darkZoneCoord = []struct {
	q, r int
}{
	{33, 32},
	{13, 37},
	{42, -17},
	{34, 73},
	{11, 25},
}

var Terrains = []string{
	"irradiated_zone",
	"aralsk_7",
	"laboratory_1_nkvd_special_laboratory",
	"laboratory_12",
	"special_facility_v",
	"central_design_bureau_29_tupolev_sharashka",
	"special_prison_4_marfinka_research_institute_8",
	"research_institute_885",
	"research_institute_48",
	"laboratory_2_ussr_academy_of_sciences",
	"laboratory_3_ussr_academy_of_sciences",
	"design_bureau_11_object_550_arzamas_16",
	"research_institute_1011_chelyabinsk_70",
	"stepnogorsk_scientific_experimental_production_base",
	"vozrozhdeniya_island_aralsk_7",
	"research_institute_of_microbiology_ministry_of_defense_obolensk",
	"state_research_center_of_virology_and_biotechnology_vector_koltsovo",
	"state_research_institute_of_organic_chemistry_and_technology",
	"research_institute_88",
	"experimental_design_bureau_1",
}

var DetectedObjects = []string{
	"vov_a6",
	"bea_d",
	"natasha",
	"lab_robot",
	"mutant_plant",
}

var Hazards = []string{
	"polymer_spill",
	"electro_field",
	"mine_field",
	"gas_leak",
}

type Sector struct {
	Q, R     int
	Terrain  string
	Explored bool
	Dark     bool
}

func (s Sector) ID() string { return fmt.Sprintf("hex_q%d_r%d", s.Q, s.R) }

type Drone struct {
	ID     int
	Team   string
	Status string
	Q, R   int
}

type World struct {
	mu      sync.RWMutex
	sectors map[string]*Sector
	drones  map[int]*Drone
}

func New() *World {
	return &World{
		sectors: map[string]*Sector{},
		drones:  map[int]*Drone{},
	}
}

func (w *World) AddSector(s *Sector) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.sectors[s.ID()] = s
}

func (w *World) Sector(q, r int) (*Sector, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	s, ok := w.sectors[fmt.Sprintf("hex_q%d_r%d", q, r)]
	return s, ok
}

func (w *World) IsDark(q, r int) bool {
	s, ok := w.Sector(q, r)
	return ok && s.Dark
}

func (w *World) MarkExplored(q, r int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if s, ok := w.sectors[fmt.Sprintf("hex_q%d_r%d", q, r)]; ok {
		s.Explored = true
	}
}

var newWorldCoord = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}

func Seeded() *World {
	w := New()
	for _, bandR := range newWorldCoord {
		for i, terr := range Terrains {
			w.AddSector(&Sector{Q: i, R: bandR, Terrain: terr})
		}
	}
	for _, dz := range darkZoneCoord {
		w.AddSector(&Sector{Q: dz.q, R: dz.r, Terrain: "irradiated_zone", Dark: true})
	}
	return w
}

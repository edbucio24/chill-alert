package main

import "fmt"

// Limits are the temperatures (F) at which the risk level changes.
type Limits struct {
	Warning    float64 `json:"-"`
	Critical   float64 `json:"-"`
	NoCritical bool    `json:"-"` // the source lists no heavy damage at this stage
	Label      string  `json:"-"` // like "Apples (Full bloom)", empty for general frost
}

var generalFrost = Limits{Warning: 32, Critical: 28}

func (l Limits) riskLevel(temp float64) string {
	switch {
	case temp <= l.Critical && !l.NoCritical:
		return "critical"
	case temp <= l.Warning:
		return "warning"
	case temp <= l.Warning+4:
		return "watch"
	default:
		return "none"
	}
}

type Stage struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Detail string `json:"detail"`
	Limits
}

type Crop struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	DefaultStage string  `json:"defaultStage"` // the most sensitive stage, to be cautious
	Note         string  `json:"note"`
	Stages       []Stage `json:"stages"`
}

// bud is a tree fruit stage: warning at 10% bud kill, critical at 90%.
func bud(id, name string, kill10, kill90 float64) Stage {
	return Stage{
		ID: id, Name: name,
		Detail: fmt.Sprintf("About 10%% of buds die at %.0f°F and 90%% at %.0f°F.", kill10, kill90),
		Limits: Limits{Warning: kill10, Critical: kill90},
	}
}

// wheat stages have one injury temperature. It counts as critical when the
// listed yield effect reaches "severe", and as a warning otherwise.
func wheat(id, name string, injury float64, effect string, severe bool) Stage {
	return Stage{
		ID: id, Name: name,
		Detail: fmt.Sprintf("Injury is likely after 2 hours at %.0f°F. Yield effect: %s.", injury, effect),
		Limits: Limits{Warning: injury, Critical: injury, NoCritical: !severe},
	}
}

const treeNote = "These numbers start at spring bud growth and don't cover dormant trees."

// Tree fruit: MSU Extension, "Critical Spring Temperatures for Tree Fruit Bud
// Stages", compiled from WSU bulletins EB0913, EB0978 and EB1128.
// https://www.canr.msu.edu/uploads/396/36740/TreeFruitCriticalTemperatures.pdf
// Wheat: Virginia Cooperative Extension SPES-840, Table 1.
// https://www.pubs.ext.vt.edu/SPES/spes-840-spring-freeze-in-virginia-wheat.html
var crops = []Crop{
	{ID: "apples", Name: "Apples", DefaultStage: "full-bloom", Note: treeNote, Stages: []Stage{
		bud("silver-tip", "Silver tip", 15, 2),
		bud("green-tip", "Green tip", 18, 10),
		bud("half-inch-green", "Half-inch green", 23, 15),
		bud("tight-cluster", "Tight cluster", 27, 21),
		bud("first-pink", "First pink", 28, 24),
		bud("full-pink", "Full pink", 28, 25),
		bud("first-bloom", "First bloom", 28, 25),
		bud("full-bloom", "Full bloom", 28, 25),
		bud("post-bloom", "Post bloom", 28, 25),
	}},
	{ID: "cherries", Name: "Sweet cherries", DefaultStage: "full-bloom", Note: treeNote, Stages: []Stage{
		bud("bud-swell", "Bud swell", 17, 5),
		bud("side-green", "Side green", 22, 9),
		bud("green-tip", "Green tip", 25, 14),
		bud("tight-cluster", "Tight cluster", 26, 17),
		bud("open-cluster", "Open cluster", 27, 21),
		bud("first-white", "First white", 27, 24),
		bud("first-bloom", "First bloom", 28, 25),
		bud("full-bloom", "Full bloom", 28, 25),
		bud("post-bloom", "Post bloom", 28, 25),
	}},
	{ID: "pears", Name: "Pears", DefaultStage: "full-bloom", Note: treeNote, Stages: []Stage{
		bud("bud-swell", "Bud swell", 15, 0),
		bud("bud-burst", "Bud burst", 20, 6),
		bud("tight-cluster", "Tight cluster", 24, 15),
		bud("first-white", "First white", 25, 19),
		bud("full-white", "Full white", 26, 22),
		bud("first-bloom", "First bloom", 27, 23),
		bud("full-bloom", "Full bloom", 28, 24),
		bud("post-bloom", "Post bloom", 28, 24),
	}},
	{ID: "wheat", Name: "Wheat", DefaultStage: "flowering",
		Note: "These numbers are for spring growth and don't cover winter survival.", Stages: []Stage{
			wheat("tillering", "Tillering", 12, "slight to moderate", false),
			wheat("jointing", "Jointing", 24, "moderate to severe", true),
			wheat("boot", "Boot", 28, "moderate to severe", true),
			wheat("heading", "Heading", 30, "severe", true),
			wheat("flowering", "Flowering", 30, "severe", true),
			wheat("milk", "Milk", 28, "moderate to severe", true),
			wheat("dough", "Dough", 28, "slight to moderate", false),
		}},
}

// findLimits returns general frost limits when no crop is given, and false
// when the crop or stage doesn't exist.
func findLimits(cropID, stageID string) (Limits, bool) {
	if cropID == "" {
		return generalFrost, true
	}
	for _, crop := range crops {
		if crop.ID != cropID {
			continue
		}
		for _, stage := range crop.Stages {
			if stage.ID == stageID {
				limits := stage.Limits
				limits.Label = fmt.Sprintf("%s (%s)", crop.Name, stage.Name)
				return limits, true
			}
		}
	}
	return Limits{}, false
}

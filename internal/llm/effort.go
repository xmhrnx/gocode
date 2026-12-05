package llm

import "slices"

// Efforts are the reasoning effort levels, from least to most thinking.
// Providers support different subsets; adapters map a level they lack to
// the nearest one they have.
var Efforts = []string{"minimal", "low", "medium", "high", "xhigh", "max"}

// EffortOff turns thinking off, where the model lets it be turned off;
// adapters whose models can't stop thinking send their lowest level.
const EffortOff = "off"

// EffortLabel names an effort level for people.
func EffortLabel(effort string) string {
	switch effort {
	case "":
		return "Default"
	case EffortOff:
		return "Off"
	case "minimal":
		return "Minimal"
	case "low":
		return "Low"
	case "medium":
		return "Medium"
	case "high":
		return "High"
	case "xhigh":
		return "Extra high"
	case "max":
		return "Max"
	}
	return effort
}

// FitEffort returns the level of supported closest to effort, preferring
// less thinking on a tie. "" stays "", and so does everything when
// supported is empty: the model takes no effort setting. EffortOff stays
// as it is for a model that thinks.
func FitEffort(effort string, supported []string) string {
	if effort == "" || slices.Contains(supported, effort) {
		return effort
	}
	if effort == EffortOff {
		if len(supported) == 0 {
			return ""
		}
		return effort
	}
	want := slices.Index(Efforts, effort)
	best, bestDistance := "", len(Efforts)+1
	for _, level := range supported {
		i := slices.Index(Efforts, level)
		if i < 0 {
			continue
		}
		distance := 2 * (i - want)
		if distance < 0 {
			distance = -distance - 1 // a lower level wins a tie
		}
		if distance < bestDistance {
			best, bestDistance = level, distance
		}
	}
	return best
}

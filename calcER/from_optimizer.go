package calcer

import (
	"context"
	"math"
	"time"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/optimization/optstats"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

// ComputeERFromOptimizer runs the ER calculator using the same custom-stat
// pipeline as the substat optimizer.
func ComputeERFromOptimizer(cfgStr string, iterations int, percentile float64) ([]CharERResult, error) {
	if iterations <= 0 {
		iterations = 350
	}
	if percentile <= 0 || percentile > 1 {
		percentile = 0.8
	}

	file := ast.NewFile()
	simcfg, gcsl, err := simulator.Parse(file, cfgStr)
	if err != nil {
		return nil, err
	}

	simcfg.Settings.Iterations = iterations
	simcfg.Settings.IgnoreBurstEnergy = true

	charCount := len(simcfg.Characters)
	charSubstatRarityMod := make([]float64, charCount)
	charSubstatFinal := make([]int, charCount)
	charProfilesERBaseline := make([]info.CharacterProfile, charCount)

	for i := 0; i < charCount; i++ {
		charProfilesERBaseline[i] = simcfg.Characters[i].Clone()
		charSubstatRarityMod[i] = 1.0 - 0.04*float64(countFourStarSets(simcfg.Characters[i].Sets))
		if charSubstatRarityMod[i] < 0 {
			charSubstatRarityMod[i] = 0
		}

		erSubs := 0
		if charProfilesERBaseline[i].Base.Key == keys.Raiden {
			erSubs = 4
		}
		charSubstatFinal[i] = erSubs
		charProfilesERBaseline[i].Stats[attributes.ER] += float64(erSubs) * 0.0551 * charSubstatRarityMod[i]
	}

	for i := 0; i < charCount; i++ {
		simcfg.Characters[i] = charProfilesERBaseline[i]
	}

	seed := time.Now().UnixNano()
	agg := optstats.NewEnergyAggBuffer(simcfg)
	_, err = optstats.RunWithConfigCustomStats(
		context.TODO(),
		cfgStr,
		file,
		simcfg,
		gcsl,
		simulator.Options{},
		seed,
		optstats.OptimizerERStat,
		agg.Add,
	)
	if err != nil {
		return nil, err
	}

	agg.Flush()

	results := make([]CharERResult, charCount)
	for i := 0; i < charCount; i++ {
		erNeededList := agg.AdditionalErNeeded[i]
		if len(erNeededList) == 0 {
			results[i] = CharERResult{
				CharIndex:         i,
				Name:              simcfg.Characters[i].Base.Key.String(),
				AdditionalER:      0,
				RecommendedERSubs: 0,
				MaxExtraERSubs:    0,
			}
			continue
		}

		erDiff := percentileFromList(erNeededList, percentile)
		erSubVal := 0.0551 * charSubstatRarityMod[i]
		erSubs := int(math.Round(erDiff / erSubVal))
		maxAvailable := 10 - charSubstatFinal[i]
		if erSubs > maxAvailable {
			erSubs = maxAvailable
		}
		if erSubs < 0 {
			erSubs = 0
		}

		maxExtraERSubs := 0.0
		if len(erNeededList) > 0 {
			maxExtraERSubs = math.Ceil(erNeededList[len(erNeededList)-1]/erSubVal) - float64(charSubstatFinal[i])
		}

		results[i] = CharERResult{
			CharIndex:         i,
			Name:              simcfg.Characters[i].Base.Key.String(),
			AdditionalER:      erDiff,
			RecommendedERSubs: erSubs,
			MaxExtraERSubs:    maxExtraERSubs,
		}
	}

	return results, nil
}

func countFourStarSets(sets info.Sets) int {
	fourStarSetNames := map[string]struct{}{
		"gambler":                  {},
		"scholar":                  {},
		"prayers_for_wisdom":       {},
		"prayers_for_destiny":      {},
		"prayers_for_illumination": {},
		"prayers_to_springtime":    {},
	}

	count := 0
	for setKey, setCount := range sets {
		if _, ok := fourStarSetNames[setKey.String()]; ok {
			count += setCount
		}
	}

	return count
}

func percentileFromList(data []float64, percentile float64) float64 {
	if len(data) == 0 {
		return 0
	}
	index := int(math.Floor(float64(len(data)) * percentile))
	if index >= len(data) {
		index = len(data) - 1
	}
	if index < 0 {
		index = 0
	}
	return data[index]
}

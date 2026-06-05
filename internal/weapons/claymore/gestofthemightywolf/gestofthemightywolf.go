package gestofthemightywolf

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

func init() {
	core.RegisterWeaponFunc(keys.GestOfTheMightyWolf, NewWeapon)
}

type Weapon struct {
	Index int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error       { return nil }

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{
		Index: char.Index(),
	}
	r := float64(p.Refine)

	dmgBonusPerStack := 0.055 + r*0.02
	duration := 4 * 60
	stacks := 0

	// atk buff
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("gest-wolf-atkspd", -1),
		AffectedStat: attributes.AtkSpd,
		Amount: func() []float64 {
			val := make([]float64, attributes.EndStatType)
			val[attributes.AtkSpd] = 0.10
			return val
		},
	})

	addStacks := func(count int) {
		if !char.StatusIsActive("four-winds-hymn-period") {
			stacks = 0
		}
		stacks += count
		if stacks > 4 {
			stacks = 4
		}
		char.AddStatus("four-winds-hymn-period", duration, true)
	}

	// ways to gain stacks
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != char.Index() {
			return
		}
		if atk.Info.AttackTag != attacks.AttackTagNormal {
			return
		}
		addStacks(1)
	}, fmt.Sprintf("gest-wolf-na-%v", char.Base.Key.String()))

	c.Events.Subscribe(event.OnActionExec, func(args ...any) {
		if args[0].(int) != char.Index() {
			return
		}
		if args[1].(action.Action) != action.ActionSkill {
			return
		}
		addStacks(2)
	}, fmt.Sprintf("gest-wolf-skill-%v", char.Base.Key.String()))

	c.Events.Subscribe(event.OnActionExec, func(args ...any) {
		if args[0].(int) != char.Index() {
			return
		}
		if args[1].(action.Action) != action.ActionCharge {
			return
		}
		addStacks(2)
	}, fmt.Sprintf("gest-wolf-ca-%v", char.Base.Key.String()))

	// dmg stat mod
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag("four-winds-hymn-buff", -1),
		AffectedStat: attributes.NoStat,
		Amount: func() []float64 {
			if !char.StatusIsActive("four-winds-hymn-period") {
				stacks = 0
				return nil
			}
			val := make([]float64, attributes.EndStatType)
			val[attributes.DmgP] = dmgBonusPerStack * float64(stacks)
			return val
		},
	})

	return w, nil
}
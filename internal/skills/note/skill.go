package note

import (
	"strconv"

	"skill_executor/internal/helper"
	"skill_executor/internal/skillkit"

	"github.com/google/uuid"
)

type NoteStore interface {
	Saver
	Querier
	Getter
	Remover
}

var (
	titleArgType = skillkit.NewStringType(32)
	descArgType  = skillkit.NewStringType(256)
)

// Defaults
const (
	skillName         = "note"
	addCommandName    = "add"
	editCommandName   = "edit"
	listCommandName   = "list"
	removeCommandName = "remove"
)

func DefaultSkill(store NoteStore) *skillkit.Skill {
	addCommand := setupAddCommand(store)
	listCommand := setupListCommand(store)
	editCommand := setupEditCommand(store, store)
	removeCommand := setupRemoveCommand(store, store)

	skill := helper.Must(skillkit.NewSkill("note", "", addCommand, listCommand, editCommand, removeCommand))
	return &skill
}

func setupAddCommand(saver Saver) skillkit.Command {
	actions := noteActionsFabric
	addHandler := NewAddHandler(saver, actions)

	titleArg := helper.Must(skillkit.NewArgument("title", "", true, titleArgType))
	descArg := helper.Must(skillkit.NewArgument("description", "", false, descArgType))

	return helper.Must(skillkit.NewCommand(addCommandName, "", []skillkit.Argument{
		titleArg,
		descArg,
	}, addHandler))
}

func setupListCommand(querier Querier) skillkit.Command {
	listHandler := NewListHandler(querier, listActionsFabric, noteActionsFabric)
	nonNeg := skillkit.NewIntType(helper.Ptr(0), nil)
	limitArg := helper.Must(skillkit.NewArgument("limit", "", false, nonNeg))
	offsetArg := helper.Must(skillkit.NewArgument("offset", "", false, nonNeg))
	return helper.Must(skillkit.NewCommand(listCommandName, "", []skillkit.Argument{limitArg, offsetArg}, listHandler))
}

func setupEditCommand(saver Saver, getter Getter) skillkit.Command {
	editHandler := NewEditHandler(saver, getter, noteActionsFabric)
	idArg := helper.Must(skillkit.NewArgument("id", "", true, skillkit.NewUUIDType()))
	titleOptionalArg := helper.Must(skillkit.NewArgument("title", "", false, titleArgType))
	descOptionalArg := helper.Must(skillkit.NewArgument("description", "", false, descArgType))
	return helper.Must(skillkit.NewCommand(editCommandName, "", []skillkit.Argument{
		idArg, titleOptionalArg, descOptionalArg,
	}, editHandler))
}

func setupRemoveCommand(remover Remover, querier Querier) skillkit.Command {
	removeHandler := NewRemoveHandler(remover, querier, listActionsFabric, noteActionsFabric)

	idArg := helper.Must(skillkit.NewArgument("id", "", true, skillkit.NewUUIDType()))

	return helper.Must(skillkit.NewCommand(removeCommandName, "", []skillkit.Argument{idArg}, removeHandler))
}

func noteActionsFabric(id uuid.UUID) []skillkit.Action {
	return []skillkit.Action{
		{
			Label: "Edit",
			CommandCall: skillkit.CommandCall{
				SkillName:   skillName,
				CommandName: editCommandName,
				Arguments: map[string]string{
					"id": id.String(),
				},
			},
		},
		{
			Label: "Remove",
			CommandCall: skillkit.CommandCall{
				SkillName:   skillName,
				CommandName: removeCommandName,
				Arguments: map[string]string{
					"id": id.String(),
				},
			},
		},
	}
}

func listActionsFabric(offset int, limit int, total int) []skillkit.Action {
	list := make([]skillkit.Action, 0, 2)

	// prev exists
	if offset > 0 {
		list = append(list, skillkit.Action{
			Label: "Prev",
			CommandCall: skillkit.CommandCall{
				SkillName:   skillName,
				CommandName: listCommandName,
				Arguments: map[string]string{
					"limit":  strconv.Itoa(limit),
					"offset": strconv.Itoa(max(offset-limit, 0)),
				},
			},
		})
	}

	// next exists
	if offset+limit < total {
		list = append(list, skillkit.Action{
			Label: "Next",
			CommandCall: skillkit.CommandCall{
				SkillName:   skillName,
				CommandName: listCommandName,
				Arguments: map[string]string{
					"limit":  strconv.Itoa(limit),
					"offset": strconv.Itoa(offset + limit),
				},
			},
		})
	}

	return list
}

package ui

import (
	roomlayout "github.com/cerover/room_layout"
	"webtyp.com/crud"
	"webtyp.com/dom"
	"webtyp.com/events"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/view"
)

const entityBusinessHours = "business_hours"

const (
	descOccupancy lang.Text = "Who uses each room and when: place people in their rooms on the floor plans and see how full each one is. «Configure map» draws the floors, rooms and equipment."

	labelOccupancy lang.Text = "Occupancy"
)

// OccupancyID es la identidad de la única pantalla de este módulo en el menú de la app.
// Configurar mapa vive dentro del mismo módulo (acceso desde el FooterButton estándar) para que el usuario nunca tenga
// que salir de su dominio al menú de navegación.
//
// Ejemplo: Screens: []string{roomsui.OccupancyID}
const OccupancyID = ID + ".occupancy"

// IconMap es el ícono de la pantalla de ocupación (geometría en buildassets/svg.go).
const IconMap = ID + "_map"

// Steps son las piezas de otros módulos que usa el mapa. OccupantModule es el módulo dueño de los ocupantes
// (staff_manager): «+ Agregar profesional» abre su formulario oficial de alta (BrowserDeps.OpenForm), el mismo de su
// pantalla, sin que este módulo lo importe. Vacío, o sin OpenForm, no se ofrece agregar ocupantes desde el mapa.
//
// Ejemplo: roomsui.Steps{OccupantModule: staffmanager.Definition.Name}
type Steps struct {
	OccupantModule string
}

// Screens declara la única pantalla «Ocupación» del módulo; el modo «Configurar mapa» se abre dentro del mismo módulo
// desde su FooterButton estándar.
//
// Ejemplo: roomsui.Screens(d, roomsui.Steps{OccupantModule: staffmanager.Definition.Name})
func Screens(d view.BrowserDeps, steps Steps) []view.Screen {
	occupancy := NewMap(d.Caller)
	if module, open := steps.OccupantModule, d.OpenForm; module != "" && open != nil {
		occupancy.newOccupant = func(saved func(view.RecordResult), cancel func()) dom.Component {
			return open(module, nil, saved, cancel)
		}
	}
	focus := view.NewCardFocus()
	focus.ShowPrimary()
	occupancy.focus = focus
	if d.Notices != nil {
		reloadIfMounted := func(events.Event) {
			if occupancy.VerSig != nil {
				occupancy.reload()
			}
		}
		if topic := crud.EntityChangedTopic(entityBusinessHours); topic != "" {
			d.Notices.Subscribe(topic, reloadIfMounted)
		}
		if topic := crud.EntityChangedTopic((&roomlayout.RoomShift{}).ModelName()); topic != "" {
			d.Notices.Subscribe(topic, reloadIfMounted)
		}
	}
	return []view.Screen{{
		ID:            OccupancyID,
		Label:         labelOccupancy,
		Icon:          IconMap,
		Help:          descOccupancy,
		Permission:    model.ResourceOf(&roomlayout.FloorModel),
		PrimaryCard:   occupancy,
		SecondaryCard: occupancy.SecondaryCard(),
		Focus:         focus,
	}}
}

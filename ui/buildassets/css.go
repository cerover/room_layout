package buildassets

import (
	"github.com/veltylabs/room_layout/ui"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS es la hoja de estilos de las cuatro etapas del mapa (ver docs/ui-reference).
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.RootView{}).
		Root(widgetstyle.Stack(widgetstyle.Space2), widgetstyle.Pad(widgetstyle.Space2)).
		Part(ui.PartStage, widgetstyle.Stack(widgetstyle.Space2)).
		Part(ui.PartHeader, widgetstyle.Row(widgetstyle.Space4), widgetstyle.DividerBelow(), widgetstyle.Pad(widgetstyle.Space2)).
		On(css.Mobile, ui.PartHeader, widgetstyle.Row(widgetstyle.Space1), widgetstyle.Pad(widgetstyle.Space1)).
		Part(ui.PartActions, widgetstyle.Row(widgetstyle.Space2), widgetstyle.PushEnd()).
		Part(ui.PartFooter, widgetstyle.Row(widgetstyle.Space3), widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space2)).
		Part(ui.PartButton, widgetstyle.Button(widgetstyle.Panel)).
		Part(ui.PartPrimary, widgetstyle.Button(widgetstyle.Primary)).
		Part(ui.PartDanger, widgetstyle.Button(widgetstyle.Subtle)).
		Part(ui.PartDelete, widgetstyle.Button(widgetstyle.Danger)).
		Part(ui.PartFloor, widgetstyle.Stack(widgetstyle.Space2), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusLg)).
		Part(ui.PartFloorHeader, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartFloorBadge, widgetstyle.IconBox(widgetstyle.IconMd), widgetstyle.CenterContent(), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.As(widgetstyle.Primary)).
		Part(ui.PartFloorName, widgetstyle.Grow(), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartFloorCount, widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartPanel, widgetstyle.Stack(widgetstyle.Space3), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space3), widgetstyle.Round(widgetstyle.RadiusLg)).
		Part(ui.PartPanelTitle, widgetstyle.Heading()).
		Part(ui.PartField, widgetstyle.Stack(widgetstyle.Space1), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartInput, widgetstyle.As(widgetstyle.Field), widgetstyle.ControlBox(), widgetstyle.PadInline(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd)).
		Part(ui.PartSeg, widgetstyle.Row(widgetstyle.Space1)).
		Part(ui.PartSegItem, widgetstyle.Button(widgetstyle.Subtle)).
		When(widget.Selected, ui.PartSegItem, widgetstyle.As(widgetstyle.AccentInverse)).
		Part(ui.PartContent, widgetstyle.Stack(widgetstyle.Space2)).
		Part(ui.PartAside, widgetstyle.Stack(widgetstyle.Space2)).
		// «Operación»: todos los pisos lado a lado, dos a la vista si la pantalla lo permite y uno en el teléfono; el
		// tercero queda a un desliz (D2 de ROOM_MAP_MASTER_PLAN, como la referencia de diseño).
		Part(ui.PartHelpLine, widgetstyle.Row(widgetstyle.Space3), widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.Glyph(widgetstyle.Subtle)).
		Part(ui.PartSmallButton, widgetstyle.Button(widgetstyle.Panel), widgetstyle.ControlBoxCompact()).
		Part(ui.PartToolbar, widgetstyle.Row(widgetstyle.Space2), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartFloorStrip, widgetstyle.ScrollRow(widgetstyle.Space2), widgetstyle.PagesInView(2), widgetstyle.KeepSize()). // entera: nunca se encoge a la altura de la pantalla
		On(css.Mobile, ui.PartFloorStrip, widgetstyle.ScrollRow(widgetstyle.Space2), widgetstyle.PagesInView(1)).
		Part(ui.PartLegend, widgetstyle.Row(widgetstyle.Space3), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartLegendItem, widgetstyle.Row(widgetstyle.Space1)).
		Part(ui.PartSwatchBox, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.As(widgetstyle.Highlight)).
		Part(ui.PartSwatchShared, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.As(widgetstyle.Inset)).
		Part(ui.PartSwatchStore, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.As(widgetstyle.AccentWash)).
		Part(ui.PartSwatchLeased, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.As(widgetstyle.AccentOutline)).
		Part(ui.PartSwatchFree, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.As(widgetstyle.Field)).
		Part(ui.PartItem, widgetstyle.Row(widgetstyle.Space2), widgetstyle.Pad(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.As(widgetstyle.Panel), widgetstyle.Interactive(widgetstyle.Panel), widgetstyle.SkipOffscreen()).
		When(widget.Selected, ui.PartItem, widgetstyle.As(widgetstyle.AccentWash)).
		Part(ui.PartItemInfo, widgetstyle.Stack(widgetstyle.SpaceNone), widgetstyle.Grow()).
		Part(ui.PartItemName, widgetstyle.Grow(), widgetstyle.FontWeight(widgetstyle.WeightMedium)).
		Part(ui.PartRoomName, widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartMiniWeek, widgetstyle.FixedGrid(6, widgetstyle.SpaceNone)).
		Part(ui.PartMiniCell, widgetstyle.As(widgetstyle.Inset), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space1)).
		When(widget.Selected, ui.PartMiniCell, widgetstyle.As(widgetstyle.Primary)).
		Part(ui.PartAssignRow, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartAlertsList, widgetstyle.Stack(widgetstyle.Space2), widgetstyle.Capped(widgetstyle.ExtentMost), widgetstyle.Scroll()).
		Part(ui.PartAlertDot, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.Round(widgetstyle.RadiusFull), widgetstyle.As(widgetstyle.Danger)).
		Part(ui.PartGuide, widgetstyle.Row(widgetstyle.Space2), widgetstyle.Pad(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.As(widgetstyle.Highlight), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartBoxIcon, widgetstyle.IconBox(widgetstyle.IconSm)).
		Part(ui.PartRoomLayer, widgetstyle.Animate(widgetstyle.MotionFast)).
		When(widget.Receded, ui.PartRoomLayer, widgetstyle.Recede(widgetstyle.Dim), widgetstyle.PassThrough()).
		Part(ui.PartRoomBtn, widgetstyle.Animate(widgetstyle.MotionFast)).
		When(widget.Receded, ui.PartRoomBtn, widgetstyle.Recede(widgetstyle.DimBlur)).
		Part(ui.PartRoomDim, widgetstyle.Animate(widgetstyle.MotionFast)).
		When(widget.Receded, ui.PartRoomDim, widgetstyle.Recede(widgetstyle.Dim)).
		Part(ui.PartInfoBtn, widgetstyle.As(widgetstyle.Bare), widgetstyle.KeepSize(), widgetstyle.CenterContent(), widgetstyle.Pad(widgetstyle.Space1), widgetstyle.Glyph(widgetstyle.Subtle)).
		Cue(widget.Hover, ui.PartInfoBtn, widgetstyle.Glyph(widgetstyle.Accent)).
		When(widget.Selected, ui.PartInfoBtn, widgetstyle.Glyph(widgetstyle.Accent)).
		Stylesheet()
}

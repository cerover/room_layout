package tests

import (
	"testing"

	"github.com/veltylabs/room_layout/ui/buildassets"
)

// La hoja del mapa es válida: Stylesheet() entra en pánico ante una composición inválida.
func TestUICSS(t *testing.T) {
	if buildassets.RenderCSS() == nil {
		t.Fatal("RenderCSS returned nil")
	}
}

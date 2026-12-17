---
PLAN: "refactor(sides): eliminar etiquetas wasm/!wasm de room_layout"
EXECUTOR: local
REVIEWER: none
---

> Leer `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> **Terminar por cuenta propia:** cuando pase la verificación final, marcar el paso en `webtyp/docs/EXECUTION_ORDER_MASTER_PLAN.md`. Nunca `git stash`, `git reset`, `git restore`, `git checkout -- <archivo>` ni publicar (`gopush`/`git commit`/`git push`).

# Eliminar etiquetas `wasm`/`!wasm` en `room_layout`

Master: `webtyp/docs/EXECUTION_ORDER_MASTER_PLAN.md` (Paso 7).
Regla: skill `project-layout` («Sides: by folder and imports, never by tags»).

## Archivos con etiqueta `wasm`/`!wasm` (`grep '^//go:build.*wasm'`)

| Archivo | Etiqueta actual | Destino | Motivo |
|---|---|---|---|
| `seed/demo.go` | `//go:build wasm` | Borrar etiqueta | Imports isomórficos; compila en ambos lados. |
| `ui/svg.go` | `//go:build !wasm` | Mover a `ui/buildassets/svg.go` y borrar `ui/svg.go` | Importa `webtyp.com/icons/cog/buildassets` y `webtyp.com/svg/sprite`; solo corre mientras `sitec` construye. |
| `ui/css.go` | `//go:build !wasm` | Mover a `ui/buildassets/css.go` y borrar `ui/css.go` | Importa `webtyp.com/css` y `webtyp.com/widgetstyle`; solo corre mientras `sitec` construye. |
| `tests/ui_css_test.go` | `//go:build !wasm` | Borrar etiqueta y llamar `buildassets.RenderCSS()` | Compila en ambos lados; prueba la hoja movida a `ui/buildassets`. |
| `stories/given.go` | `//go:build !wasm` | Borrar etiqueta | Módulo independiente `stories/`. |
| `stories/h_room_01_overlap_alert.go` | `//go:build !wasm` | Borrar etiqueta | Módulo independiente `stories/`. |
| `stories/h_room_02_self_service.go` | `//go:build !wasm` | Borrar etiqueta | Módulo independiente `stories/`. |
| `stories/h_room_03_cannot_touch_others.go` | `//go:build !wasm` | Borrar etiqueta | Módulo independiente `stories/`. |
| `stories/h_room_04_resolve_overlap_in_dashboard.go` | `//go:build !wasm` | Borrar etiqueta | Módulo independiente `stories/`. |
| `stories/h_room_05_support_room_shift.go` | `//go:build !wasm` | Borrar etiqueta | Módulo independiente `stories/`. |
| `tests/demo_test.go` | `//go:build wasm` | Mantener `//go:build wasm` | Llama a `demotest.EveryCase` (`webtyp.com/layout/app/demotest` importa `syscall/js`); `gotest` lo ejecuta en la pasada `wasm`. |

## Etapas

### Etapa 1 — Quitar etiquetas en `seed/` y `stories/`
1. Quitar `//go:build wasm` de `seed/demo.go`.
2. Quitar `//go:build !wasm` de `stories/given.go` y `stories/h_room_01_*.go`..`h_room_05_*.go`.

### Etapa 2 — Mover `ui/svg.go` y `ui/css.go` a `ui/buildassets/`
1. En `ui/`: exportar `IconMap` (`browser.go`), `IconMove`, `IconEdit`, `IconMulti`, `IconTrash` (`parts.go`, `stage2_espacios.go`, `stage4_operacion.go`).
2. Crear `ui/buildassets/svg.go` (`package buildassets`) con `func IconSvg() *sprite.Sprite` usando `ui.ID`, `ui.IconMap`, `ui.IconMove`, `ui.IconEdit`, `ui.IconMulti`, `ui.IconTrash` y `cog.Def()`.
3. Crear `ui/buildassets/css.go` (`package buildassets`) con `func RenderCSS() *css.Stylesheet` llamando a `widgetstyle.For(&ui.RootView{})` y `ui.Part*`.
4. Borrar `ui/svg.go` y `ui/css.go`.
5. En `tests/ui_css_test.go`: quitar `//go:build !wasm`, importar `"github.com/veltylabs/room_layout/ui/buildassets"` en lugar de `ui`, y verificar `buildassets.RenderCSS() == nil`.

## Verificación

```bash
gotest
```

Debe terminar en verde sin `sides ❌` (`vet ✅, style ✅, race ✅, tests ✅, wasm ✅, tests index ✅`).

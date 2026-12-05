package client

import "github.com/opennox/libs/object"

// staticDrawableBehindWalls follows the shared class and flag tests at GAME.EXE
// 00475711 and 00475776.
func staticDrawableBehindWalls(drawable *Drawable, staticDraw bool) bool {
	flags, class := drawable.Flags(), drawable.Class()
	return staticDraw &&
		!class.HasAny(object.ClassVisibleEnable|object.ClassPickup) &&
		!flags.Has(object.FlagOwnerVisible) &&
		(flags.HasAny(object.FlagAllowOverlap|object.FlagNoCollide) || class.Has(object.ClassImmobile))
}

func DrawableBackWallQueue(drawable *Drawable, staticDraw bool) bool {
	if drawable == nil || drawable.DrawFuncPtr == nil {
		return false
	}
	flags := drawable.Flags()
	return !flags.Has(object.FlagEditVisible) && flags.Has(object.FlagBelow) &&
		staticDrawableBehindWalls(drawable, staticDraw)
}

func DrawableFrontQueue(drawable *Drawable, staticDraw bool) bool {
	if drawable == nil || drawable.DrawFuncPtr == nil {
		return false
	}
	flags := drawable.Flags()
	return !flags.Has(object.FlagEditVisible) && flags.Has(object.FlagBelow) &&
		!staticDrawableBehindWalls(drawable, staticDraw)
}

func DrawableOverlayQueue(drawable *Drawable) bool {
	if drawable == nil || drawable.DrawFuncPtr == nil {
		return false
	}
	flags := drawable.Flags()
	return !flags.Has(object.FlagEditVisible) && flags.Has(object.FlagAirborne) && flags.Has(object.FlagNoCollide)
}

func DrawableWorldQueue(drawable *Drawable) bool {
	if drawable == nil || drawable.DrawFuncPtr == nil {
		return false
	}
	flags := drawable.Flags()
	return !flags.HasAny(object.FlagBelow|object.FlagEditVisible) &&
		(!drawable.Class().Has(object.ClassFire) || flags.Has(object.FlagEnabled))
}

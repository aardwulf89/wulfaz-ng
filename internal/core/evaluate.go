// Package core provides fundamental types and pure evaluation functions for the game engine.
// All functions in this package are pure: same input → same output, no side effects.
package core

import "slices"

// HasTag checks if a tag slice contains a specific tag. Exported for reuse.
func HasTag(tags []Tag, target Tag) bool {
	return slices.Contains(tags, target)
}

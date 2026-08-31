package models

import (
	"collabDocs/ent"
)

// EntClient is the shared Ent client used by repository functions in this package.
var EntClient *ent.Client

// SetClient initializes the package-level Ent client. Call once during startup.
func SetClient(c *ent.Client) {
	EntClient = c
}

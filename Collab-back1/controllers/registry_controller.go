package controllers

var globalHub *Hub

// SetGlobalHub registers the hub instance used by handlers like CreateRoomHandler.
func SetGlobalHub(h *Hub) {
	globalHub = h
}

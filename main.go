package main

import (
	"fmt"
	"log"

	"github.com/sandertv/gophertunnel/minecraft"
)

func main() {
	listener, err := minecraft.Listen("raknet", ":19132")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Server running on 19132")

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go func(c *minecraft.Conn) {
			defer c.Close()

			id := c.IdentityData()

			fmt.Printf(
				"player %s with xuid %s connected from %s (PlayFab Title ID: %s, PlayFab ID: %s)\n",
				id.DisplayName, id.XUID, c.RemoteAddr(), id.PlayFabTitleID, id.PlayFabID,
			)
		}(conn.(*minecraft.Conn))
	}
}

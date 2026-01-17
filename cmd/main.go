package main

import (
	"fmt"
	"strings"

	"github.com/Bbanks14/Quorix/internal/hash"
	"github.com/Bbanks14/Quorix/internal/network"
	store "github.com/Bbanks14/Quorix/internal/storage"
	utils "github.com/Bbanks14/Quorix/internal/util"
)

func main() {
	// Configuration
	port := "8085"
	replicas := 150
	algorithm := hash.MurmurHash
	initialNodes := "node-1,node-2,node-3"

	// Create distributed store
	store := store.NewDistributedKVStore(replicas, algorithm)

	// Add initial nodes
	fmt.Printf("%s=== Initializing Nodes ===%s\n", utils.ColorTeal, utils.ColorReset)
	for _, nodeName := range strings.Split(initialNodes, ",") {
		nodeName = strings.TrimSpace(nodeName)
		if nodeName != "" {
			store.AddNode(nodeName)
			fmt.Printf("%sAdded node: %s%s\n", utils.ColorMint, nodeName, utils.ColorReset)
		}
	}

	// Test the hash ring
	fmt.Printf("\n%s=== Testing Hash Ring ===%s\n", utils.ColorTeal, utils.ColorReset)
	hashRing := store.GetHashRing()
	testKeys := []string{"first_key", "user1", "document_123", "session_abc"}
	for _, key := range testKeys {
		node := hashRing.GetNode(key)
		fmt.Printf("Key '%s%s%s' -> Node: %s%s%s\n",
			utils.ColorAmber, key, utils.ColorReset,
			utils.ColorLavender, node, utils.ColorReset)
	}

	// Server info
	fmt.Printf("\n%s=== Distributed KV Store Server ===%s\n", utils.ColorSlate, utils.ColorReset)
	fmt.Printf("Server URL:      http://localhost:%s\n", port)
	fmt.Printf("Hash Algorithm:  %s\n", algorithm.String())
	fmt.Printf("Virtual Nodes:   %d\n", replicas)
	fmt.Printf("Initial Nodes:   %s\n", initialNodes)

	// Endpoints
	fmt.Printf("\n%sAvailable Endpoints:%s\n", utils.ColorSage, utils.ColorReset)
	endpoints := []struct {
		method string
		path   string
		body   string
	}{
		{"GET", "/get?key=<key>", ""},
		{"POST", "/set", `{"key": "...", "value": "..."}`},
		{"DELETE", "/delete?key=<key>", ""},
		{"POST", "/nodes/add", `{"node": "..."}`},
		{"DELETE", "/nodes/remove?node=<node>", ""},
		{"GET", "/stats", ""},
		{"GET", "/health", ""},
	}

	for _, ep := range endpoints {
		methodColor := utils.GetMethodColor(ep.method)
		fmt.Printf("  %s %-7s %s %-30s", methodColor, ep.method, utils.ColorReset, ep.path)
		if ep.body != "" {
			fmt.Printf(" %s", ep.body)
		}
		fmt.Println()
	}

	// Example commands
	fmt.Printf("\n%sExample Commands:%s\n", utils.ColorApricot, utils.ColorReset)
	fmt.Printf("  curl http://localhost:%s/stats\n", port)
	fmt.Printf("  curl -X POST http://localhost:%s/set -H \"Content-Type: application/json\" -d '{\"key\":\"user1\",\"value\":\"Alice\"}'\n", port)
	fmt.Printf("  curl http://localhost:%s/get?key=user1\n", port)
	fmt.Printf("  curl -X POST http://localhost:%s/nodes/add -H \"Content-Type: application/json\" -d '{\"node\":\"node-4\"}'\n", port)

	fmt.Printf("\n%sStarting server...%s\n\n", utils.ColorMint, utils.ColorReset)

	// Start the server
	server := network.NewHTTPServer(store, port)
	server.Start()
}

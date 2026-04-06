package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Command struct {
	Name string `json:"name"`
}

type Manifest struct {
	Commands []Command `json:"commands"`
}

func main() {
	data, err := os.ReadFile("gowa.tools.json")
	if err != nil {
		fmt.Printf("Error reading manifest: %v\n", err)
		os.Exit(1)
	}

	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		fmt.Printf("Error unmarshaling manifest: %v\n", err)
		os.Exit(1)
	}

	failed := false
	for _, cmd := range manifest.Commands {
		// Split name to handle subcommands like "send text"
		parts := strings.Split(cmd.Name, " ")
		
		// Run gowa help [parts...]
		args := append([]string{"help"}, parts...)
		out, err := exec.Command("./bin/gowa", args...).CombinedOutput()
		
		if err != nil {
			fmt.Printf("❌ Command '%s' in manifest but failed execution: %v\n", cmd.Name, string(out))
			failed = true
		} else {
			fmt.Printf("✅ Command '%s' validated against CLI\n", cmd.Name)
		}
	}

	if failed {
		fmt.Println("\nManifest validation FAILED")
		os.Exit(1)
	}
	fmt.Println("\nManifest validation PASSED")
}

package main

import (
	"encoding/json"
	"fmt"
	"os"

	"mobagpdm/internal/config"
	"mobagpdm/internal/sshclient"
)

func main() {
	path := `c:\Users\gerardo\Documents\cursor\mobagpdm\build\bin\data\servers.json`
	raw, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("read config:", err)
		os.Exit(1)
	}
	var data config.StoreData
	if err := json.Unmarshal(raw, &data); err != nil {
		fmt.Println("json:", err)
		os.Exit(1)
	}
	if len(data.Servers) == 0 {
		fmt.Println("no servers")
		os.Exit(1)
	}
	p := data.Servers[0]
	if p.Port == 0 {
		p.Port = 22
	}
	fmt.Printf("server: %s@%s:%d auth=%s\n", p.Username, p.Host, p.Port, p.AuthType)
	fmt.Printf("key: %s\n", p.PrivateKeyPath)

	if _, err := os.Stat(p.PrivateKeyPath); err != nil {
		fmt.Println("key file:", err)
		os.Exit(1)
	}
	fmt.Println("key file: OK")

	khPath := `c:\Users\gerardo\Documents\cursor\mobagpdm\build\bin\data\known_hosts`
	if err := sshclient.Diagnose(p, khPath); err != nil {
		fmt.Println("DIAGNOSE:", err)
		os.Exit(1)
	}
	fmt.Println("DIAGNOSE: OK")
}
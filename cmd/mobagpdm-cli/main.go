//go:generate go-winres make --arch amd64

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"mobagpdm/internal/agent"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := os.Args[2:]

	api, apiErr := agent.ClientFromManifest()
	if api != nil {
		api.Source = agent.SourceCLI
	}
	local, localErr := agent.NewLocalBridge()

	switch cmd {
	case "servers", "list-servers":
		var raw []byte
		var err error
		if apiErr == nil {
			list, e := api.ListServers()
			err = e
			raw, _ = json.MarshalIndent(list, "", "  ")
		} else if localErr == nil {
			list := local.ListServers()
			raw, _ = json.MarshalIndent(list, "", "  ")
		} else {
			die(apiErr)
		}
		if err != nil {
			die(err)
		}
		fmt.Println(string(raw))
	case "exec", "run":
		if len(args) < 2 {
			dieStr("uso: mobagpdm-cli exec <serverId> \"comando\"")
		}
		serverID := args[0]
		command := strings.Join(args[1:], " ")
		var res agent.ExecResult
		var err error
		if apiErr == nil {
			res, err = api.Exec(serverID, "", command, 0)
		} else if localErr == nil {
			res, err = local.Exec(agent.SourceCLI, serverID, "", command, 0)
		} else {
			die(apiErr)
		}
		if err != nil {
			die(err)
		}
		if res.Stdout != "" {
			fmt.Print(res.Stdout)
		}
		if res.Stderr != "" {
			fmt.Fprint(os.Stderr, res.Stderr)
		}
		os.Exit(res.ExitCode)
	case "agent-status":
		if apiErr != nil {
			fmt.Println("MobagPDM GUI: no detectada")
			if localErr != nil {
				die(localErr)
			}
			fmt.Println("Modo local: servers.json cargado")
			os.Exit(0)
		}
		fmt.Println("MobagPDM GUI: activa", api.BaseURL)
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `MobagPDM CLI — usa la API local si la app está abierta, o servers.json en modo portable.

Comandos:
  servers              Lista servidores (id, nombre, host)
  exec <id> "cmd"      Ejecuta comando SSH (exit code del remoto)
  agent-status         Indica si la ventana de MobagPDM está en ejecución`)
}

func die(err error) {
	dieStr(err.Error())
}

func dieStr(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}
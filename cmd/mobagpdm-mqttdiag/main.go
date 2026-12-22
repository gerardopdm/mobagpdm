package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"mobagpdm/internal/agent"
	"mobagpdm/internal/config"
	"mobagpdm/internal/mqttclient"
	"mobagpdm/internal/mqttproto"
)

func main() {
	serverID := flag.String("server", "", "id del servidor MQTT en MobagPDM")
	watchSec := flag.Int("watch", 30, "segundos escuchando pty/out")
	flag.Parse()
	if *serverID == "" {
		fatal(fmt.Errorf("usa -server <id>"))
	}

	if api, err := agent.ClientFromManifest(); err == nil {
		fmt.Println("Usando API local de MobagPDM (vault desbloqueado en la app)…")
		out, err := api.MqttDiag(*serverID, *watchSec)
		if err != nil {
			fatal(err)
		}
		raw, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(raw))
		return
	}

	store, err := config.NewStore()
	if err != nil {
		fatal(err)
	}
	if store.IsLocked() {
		if err := config.TryUnlockFromEnv(store); err != nil {
			fatal(fmt.Errorf("almacén bloqueado: abre MobagPDM, define MOBAGPDM_MASTER_PASS, o usa la API (app en ejecución)"))
		}
	}
	profile, ok := store.ServerByID(*serverID)
	if !ok {
		fatal(fmt.Errorf("servidor no encontrado"))
	}
	if !profile.IsMQTT() {
		fatal(fmt.Errorf("el servidor no es MQTT"))
	}
	broker, ok := store.MqttBrokerByID(profile.MqttBrokerID)
	if !ok {
		fatal(fmt.Errorf("broker no encontrado"))
	}

	fmt.Printf("Broker: %s (%s:%d)\n", broker.Name, broker.Host, broker.Port)
	fmt.Printf("Device: %s\n", profile.DeviceID)

	counts := map[string]int{}
	hub := mqttclient.NewHub(func(event string, _ interface{}) {
		if event == "terminal-output" {
			counts["pty_out"]++
		}
	})
	defer hub.CloseAll()

	fmt.Println("Ping al agente…")
	if err := hub.Ping(broker, profile.DeviceID, profile.DeviceSecret); err != nil {
		fatal(fmt.Errorf("ping: %w", err))
	}
	fmt.Println("Ping OK")
	fmt.Printf("Temas: %s / %s\n",
		mqttproto.RPCResTopic(broker.TopicPrefix, profile.DeviceID),
		mqttproto.WildcardPtyOut(broker.TopicPrefix),
	)
	fmt.Printf("Escuchando %ds… conecta desde la app y escribe en la terminal.\n", *watchSec)
	time.Sleep(time.Duration(*watchSec) * time.Second)
	raw, _ := json.MarshalIndent(map[string]interface{}{"ping": "ok", "counts": counts}, "", "  ")
	fmt.Println(string(raw))
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err.Error())
	os.Exit(1)
}
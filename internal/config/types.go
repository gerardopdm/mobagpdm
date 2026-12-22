package config

// LocalTunnel reenvío local (estilo PuTTY «L»): escucha en esta PC y sale por SSH hacia host:puerto remoto.
type LocalTunnel struct {
	LocalPort  int    `json:"localPort"`
	RemoteHost string `json:"remoteHost"`
	RemotePort int    `json:"remotePort"`
	BindAll    bool   `json:"bindAll,omitempty"` // escuchar en 0.0.0.0 (otras máquinas en la LAN)
}

// MqttBroker perfil de conexión al broker (compartido por varios dispositivos).
type MqttBroker struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Host         string `json:"host"`
	Port         int    `json:"port"`
	TLS          bool   `json:"tls"`
	Username     string `json:"username,omitempty"`
	Password     string `json:"password,omitempty"`
	CACertPath   string `json:"caCertPath,omitempty"`
	ClientCert   string `json:"clientCertPath,omitempty"`
	ClientKey    string `json:"clientKeyPath,omitempty"`
	ClientID     string `json:"clientId,omitempty"`     // prefijo; se añade sufijo único al conectar
	TopicPrefix  string `json:"topicPrefix,omitempty"` // p. ej. mobagpdm/v1
}

type ServerProfile struct {
	ID             string        `json:"id"`
	Name           string        `json:"name"`
	FolderID       string        `json:"folderId"`
	Kind           string        `json:"kind,omitempty"` // "" o "ssh", "mqtt"
	Host           string        `json:"host"`
	Port           int           `json:"port"`
	Username       string        `json:"username"`
	AuthType       string        `json:"authType"` // password, privateKey, privateKeyWithPass
	Password       string        `json:"password,omitempty"`
	PrivateKeyPath string        `json:"privateKeyPath,omitempty"`
	Passphrase         string `json:"passphrase,omitempty"`
	StoreKeyPassphrase bool   `json:"storeKeyPassphrase,omitempty"` // guardar passphrase de la llave en el vault
	CertPath           string `json:"certPath,omitempty"`
	Tunnels        []LocalTunnel `json:"tunnels,omitempty"`
	// Campos solo para kind == "mqtt"
	MqttBrokerID string `json:"mqttBrokerId,omitempty"`
	DeviceID     string `json:"deviceId,omitempty"`
	DeviceSecret string `json:"deviceSecret,omitempty"`
}

type Folder struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ParentID string `json:"parentId"`
}

type StoreData struct {
	Folders    []Folder        `json:"folders"`
	Servers    []ServerProfile `json:"servers"`
	MqttBrokers []MqttBroker   `json:"mqttBrokers,omitempty"`
}

func (p ServerProfile) IsMQTT() bool {
	return p.Kind == "mqtt"
}
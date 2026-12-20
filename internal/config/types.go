package config

// LocalTunnel reenvío local (estilo PuTTY «L»): escucha en esta PC y sale por SSH hacia host:puerto remoto.
type LocalTunnel struct {
	LocalPort  int    `json:"localPort"`
	RemoteHost string `json:"remoteHost"`
	RemotePort int    `json:"remotePort"`
	BindAll    bool   `json:"bindAll,omitempty"` // escuchar en 0.0.0.0 (otras máquinas en la LAN)
}

type ServerProfile struct {
	ID             string        `json:"id"`
	Name           string        `json:"name"`
	FolderID       string        `json:"folderId"`
	Host           string        `json:"host"`
	Port           int           `json:"port"`
	Username       string        `json:"username"`
	AuthType       string        `json:"authType"` // password, privateKey, privateKeyWithPass
	Password       string        `json:"password,omitempty"`
	PrivateKeyPath string        `json:"privateKeyPath,omitempty"`
	Passphrase     string        `json:"passphrase,omitempty"`
	CertPath       string        `json:"certPath,omitempty"`
	Tunnels        []LocalTunnel `json:"tunnels,omitempty"`
}

type Folder struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ParentID string `json:"parentId"`
}

type StoreData struct {
	Folders []Folder        `json:"folders"`
	Servers []ServerProfile `json:"servers"`
}
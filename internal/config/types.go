package config

type ServerProfile struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	FolderID       string `json:"folderId"`
	Host           string `json:"host"`
	Port           int    `json:"port"`
	Username       string `json:"username"`
	AuthType       string `json:"authType"` // password, privateKey, privateKeyWithPass
	Password       string `json:"password,omitempty"`
	PrivateKeyPath string `json:"privateKeyPath,omitempty"`
	Passphrase     string `json:"passphrase,omitempty"`
	CertPath       string `json:"certPath,omitempty"`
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
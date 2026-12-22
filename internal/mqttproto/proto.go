package mqttproto

import (
	"encoding/json"
	"strings"
)

const Version = "mobagpdm-mqtt-v1"

const DefaultTopicPrefix = "mobagpdm/v1"

func NormalizePrefix(p string) string {
	p = strings.Trim(p, "/")
	if p == "" {
		return DefaultTopicPrefix
	}
	return p
}

func TopicPrefix(brokerPrefix string) string {
	return NormalizePrefix(brokerPrefix)
}

func PresenceTopic(prefix, deviceID string) string {
	return TopicPrefix(prefix) + "/" + deviceID + "/presence"
}

func RPCReqTopic(prefix, deviceID string) string {
	return TopicPrefix(prefix) + "/" + deviceID + "/rpc/req"
}

func RPCResTopic(prefix, deviceID string) string {
	return TopicPrefix(prefix) + "/" + deviceID + "/rpc/res"
}

func PtyInTopic(prefix, deviceID, ptyID string) string {
	return TopicPrefix(prefix) + "/" + deviceID + "/pty/" + ptyID + "/in"
}

func PtyOutTopic(prefix, deviceID, ptyID string) string {
	return TopicPrefix(prefix) + "/" + deviceID + "/pty/" + ptyID + "/out"
}

func WildcardRPCRes(prefix string) string {
	return TopicPrefix(prefix) + "/+/rpc/res"
}

func WildcardPtyOut(prefix string) string {
	return TopicPrefix(prefix) + "/+/pty/+/out"
}

type RPCRequest struct {
	RID   string `json:"rid"`
	Op    string `json:"op"`
	PtyID string `json:"ptyId,omitempty"`
	Cols  int    `json:"cols,omitempty"`
	Rows  int    `json:"rows,omitempty"`
	Path  string `json:"path,omitempty"`
	Data  string `json:"data,omitempty"` // base64
	Off   int64  `json:"off,omitempty"`
	User  string `json:"user,omitempty"`
}

type FileEntryJSON struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"`
}

type RPCResponse struct {
	RID     string          `json:"rid"`
	OK      bool            `json:"ok"`
	Error   string          `json:"error,omitempty"`
	Entries []FileEntryJSON `json:"entries,omitempty"`
	Size    int64           `json:"size,omitempty"`
	ModTime int64           `json:"modTime,omitempty"`
	Mode    string          `json:"mode,omitempty"`
	IsDir   bool            `json:"isDir,omitempty"`
	Data    string          `json:"data,omitempty"` // base64 chunk or file body
	More    bool            `json:"more,omitempty"`
}

func EncodeRPC(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

func DecodeRPCRequest(data []byte) (RPCRequest, error) {
	var r RPCRequest
	err := json.Unmarshal(data, &r)
	return r, err
}

func DecodeRPCResponse(data []byte) (RPCResponse, error) {
	var r RPCResponse
	err := json.Unmarshal(data, &r)
	return r, err
}